package middleware

import (
	"bluebell/controller"
	"bluebell/pkg/jwt"
	"strings"

	"github.com/gin-gonic/gin"
)

// JWTAuthMiddleware JWT认证中间件
// 功能：拦截请求，从Authorization请求头中提取并校验JWT Token
// 验证通过 → 放行到下一个Handler；验证失败 → 返回错误响应并中断请求
func JWTAuthMiddleware() func(c *gin.Context) {
	return func(c *gin.Context) {
		// 1. 从请求头获取 Authorization 字段
		// 格式：Authorization: Bearer <token>
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			// 未携带Token，返回需要登录
			controller.ResponseError(c, controller.CodeNeedLogin)
			c.Abort() // 中断请求链，不再执行后续Handler
			return
		}

		// 2. 按空格分割为两部分，校验格式：Bearer xxxxx.xxx.xxx
		// SplitN(s,sep,2) 只切第一处空格，防止Token本身含空格被打散
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			// 格式不正确，返回无效Token
			controller.ResponseError(c, controller.CodeInvalidToken)
			c.Abort()
			return
		}

		// 3. 调用jwt.ParseToken校验Token有效性（签名+过期时间）
		mc, err := jwt.ParseToken(parts[1])
		if err != nil {
			// 签名错误、过期等均返回无效Token
			controller.ResponseError(c, controller.CodeInvalidToken)
			c.Abort()
			return
		}

		// 4. 校验通过，将用户ID存入上下文，供后续Handler通过c.Get()获取
		c.Set(controller.CtxUserIDKey, mc.UserID)

		// 5. 放行到下一个Handler
		c.Next()
	}
}