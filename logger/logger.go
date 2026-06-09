package logger

import (
	"bluebell/settings"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// lg 是全局 logger 实例，通过 Init 初始化后被整个项目共享
var lg *zap.Logger

// Init 初始化全局 Zap 日志记录器。
// cfg: 从配置文件读取的日志配置（级别、文件名、切割参数等）
// mode: "dev" 开发模式（同时输出到终端），其他值走生产模式（仅写文件）
func Init(cfg *settings.LogConfig, mode string) (err error) {
	// 创建日志写入器（lumberjack 按大小切割）
	writeSyncer := getLogWriter(cfg.Filename, cfg.MaxSize, cfg.MaxBackups, cfg.MaxAge)
	// 创建 JSON 格式编码器
	encoder := getEncoder()

	// 将字符串级别（如 "info"）解析为 zapcore.Level 类型
	var l = new(zapcore.Level)
	err = l.UnmarshalText([]byte(cfg.Level))
	if err != nil {
		return
	}

	var core zapcore.Core
	if mode == "dev" {
		// 开发模式：同时输出到文件和终端，终端使用 ConsoleEncoder 方便阅读
		consoleEncoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
		core = zapcore.NewTee( // NewTee 将多个 Core 组合，日志同时写入所有输出
			zapcore.NewCore(encoder, writeSyncer, l),                              // 文件输出（按配置级别）
			zapcore.NewCore(consoleEncoder, zapcore.Lock(os.Stdout), zapcore.DebugLevel), // 终端输出（Debug 级别）
		)
	} else {
		// 非开发模式：只写文件
		core = zapcore.NewCore(encoder, writeSyncer, l)
	}

	// 创建 logger 并启用调用方信息（记录文件名和行号）
	lg = zap.New(core, zap.AddCaller())

	// ReplaceGlobals 替换全局 logger，之后任何地方 zap.L() 拿到的就是这个 logger
	zap.ReplaceGlobals(lg)
	zap.L().Info("init logger success")
	return
}

// getEncoder 返回 JSON 格式的编码器。
// 定制了时间、级别、调用者等字段的展示格式。
func getEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder      // 时间格式化为 ISO8601（如 2024-01-15T10:30:00.000+0800）
	encoderConfig.TimeKey = "time"                             // 时间字段在 JSON 中的 key
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder    // 级别大写（如 INFO、ERROR）
	encoderConfig.EncodeDuration = zapcore.SecondsDurationEncoder // 耗时时长以秒为单位
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder    // 调用者信息简写为 包名/文件名:行号
	return zapcore.NewJSONEncoder(encoderConfig)
}

// getLogWriter 返回基于 lumberjack 的日志切割写入器。
//
// lumberjack 按文件大小触发轮转：
//   - filename: 日志文件路径
//   - maxSize: 单文件最大大小（MB），超过后切割
//   - maxBackup: 保留的旧日志文件数
//   - maxAge: 旧日志文件最长保留天数
//
// AddSync 将 lumberjack.Logger 包装为 zap 认可的 io.Writer。
func getLogWriter(filename string, maxSize, maxBackup, maxAge int) zapcore.WriteSyncer {
	lumberJacklogger := &lumberjack.Logger{
		Filename:   filename,
		MaxSize:    maxSize,
		MaxBackups: maxBackup,
		MaxAge:     maxAge,
	}
	return zapcore.AddSync(lumberJacklogger)
}

// GinLogger 替代 Gin 框架默认日志的中间件，将 HTTP 请求信息写入 Zap。
//
// 记录内容：状态码、方法、路径、查询参数、客户端 IP、User-Agent、请求耗时。
// 使用方式：r.Use(logger.GinLogger())
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()               // 记录请求开始时间
		path := c.Request.URL.Path         // 请求路径（不含参数）
		query := c.Request.URL.RawQuery    // 原始查询字符串（?key=val 部分）

		c.Next() // 执行后续中间件和 handler，执行完毕后回到这里

		cost := time.Since(start) // 计算请求总耗时
		lg.Info(path,
			zap.Int("status", c.Writer.Status()),                                     // HTTP 状态码
			zap.String("method", c.Request.Method),                                  // 请求方法（GET/POST/...）
			zap.String("path", path),                                                // 请求路径
			zap.String("query", query),                                              // 查询参数
			zap.String("ip", c.ClientIP()),                                          // 客户端 IP
			zap.String("user-agent", c.Request.UserAgent()),                         // User-Agent
			zap.String("errors", c.Errors.ByType(gin.ErrorTypePrivate).String()),    // gin 上下文中的错误
			zap.Duration("cost", cost),                                              // 请求耗时
		)
	}
}

// GinRecovery 替代 Gin 框架默认 Recovery 中间件，捕获 panic 并用 Zap 记录日志。
//
// stack: true 时额外记录调用栈，方便排查 panic 根因。
// 使用方式：r.Use(logger.GinRecovery(true))
func GinRecovery(stack bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 检查是否为断连接错误（客户端主动断开），这类错误无需恢复
				var brokenPipe bool
				if ne, ok := err.(*net.OpError); ok {           // 判断是否为网络操作错误
					if se, ok := ne.Err.(*os.SyscallError); ok { // 进一步判断是否为系统调用错误
						errStr := strings.ToLower(se.Error())
						// "broken pipe" 或 "connection reset by peer" 说明客户端已断开
						if strings.Contains(errStr, "broken pipe") || strings.Contains(errStr, "connection reset by peer") {
							brokenPipe = true
						}
					}
				}

				// httputil.DumpRequest 将 HTTP 请求序列化为可读文本（不包含请求体，防止内存溢出）
				httpRequest, _ := httputil.DumpRequest(c.Request, false)

				if brokenPipe {
					// 断连接：仅记录日志，不返回任何响应（连接已死）
					lg.Error(c.Request.URL.Path,
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
					)
					c.Error(err.(error)) // 将 panic error 写入 gin 错误列表
					c.Abort()            // 终止后续中间件，不写状态码
					return
				}

				// 非断连接的真正 panic，记录日志后返回 500
				if stack {
					lg.Error("[Recovery from panic]",
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
						zap.String("stack", string(debug.Stack())), // 输出完整调用栈
					)
				} else {
					lg.Error("[Recovery from panic]",
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
					)
				}
				c.AbortWithStatus(http.StatusInternalServerError) // 返回 500 Internal Server Error
			}
		}()
		c.Next() // 执行后续中间件和 handler
	}
}
