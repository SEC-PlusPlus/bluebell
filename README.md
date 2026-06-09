# Bluebell 社区论坛

基于 **Go + Gin** 构建的社区论坛后端服务，支持用户注册登录、社区管理、帖子发布/浏览/投票，带 Swagger 接口文档。

## 技术栈

| 类别 | 技术 |
|------|------|
| 语言 | Go 1.21+ |
| Web 框架 | Gin |
| 数据库 | MySQL (sqlx) |
| 缓存 | Redis (go-redis) |
| 认证 | JWT |
| ID 生成 | 雪花算法 (Snowflake) |
| 日志 | Zap + Lumberjack |
| 配置 | Viper (支持热加载) |
| 文档 | Swagger (gin-swagger) |

## 功能

- **用户系统**：注册 / 登录 / JWT 认证
- **社区管理**：社区列表 / 社区详情
- **帖子管理**：创建帖子 / 帖子详情 / 分页列表
- **双维度排序**：按发布时间 / 热度分数排序
- **投票系统**：赞成票 / 反对票 / 取消投票，一周投票窗口
- **热度算法**：投票实时影响帖子分数，分数驱动内容排名

## 架构分层

```
┌─────────────────────────────┐
│    router   路由层           │
├─────────────────────────────┤
│    middleware  中间件(JWT)   │
├─────────────────────────────┤
│    controller  控制器        │  ← 参数校验、返回响应
├─────────────────────────────┤
│    logic      业务逻辑       │  ← 组装数据、流程编排
├─────────────────────────────┤
│    dao/       数据访问       │  ← MySQL(sqlx) + Redis
└─────────────────────────────┘
```

## 快速开始

### 1. 克隆项目

```bash
git clone https://github.com/SEC-PlusPlus/bluebell.git
cd bluebell
```

### 2. 配置

```bash
cp settings/config.yaml.example settings/config.yaml
```

修改 `settings/config.yaml` 中的数据库连接信息为你本地的 MySQL 和 Redis 地址。

### 3. 初始化数据库

执行 `modles/create_table.sql` 创建表结构。

### 4. 运行

```bash
go run main.go
```

服务启动在 `http://localhost:8084`。

### 5. 访问接口文档

浏览器打开 `http://localhost:8084/swagger/index.html`，可在线调试所有接口。

## API 一览

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| POST | `/api/v1/signup` | 用户注册 | ✗ |
| POST | `/api/v1/login` | 用户登录 | ✗ |
| GET | `/api/v1/community` | 社区列表 | ✓ |
| GET | `/api/v1/community/:id` | 社区详情 | ✓ |
| POST | `/api/v1/post` | 创建帖子 | ✓ |
| GET | `/api/v1/post/:id` | 帖子详情 | ✓ |
| GET | `/api/v1/posts` | 帖子列表(时间排序) | ✓ |
| GET | `/api/v1/posts2` | 帖子列表(按时间/分数) | ✓ |
| POST | `/api/v1/vote` | 帖子投票 | ✓ |

## 项目结构

```
bluebell
├── controller/       # 控制器 — 参数校验、返回响应
├── dao/
│   ├── mysql/        # MySQL 数据访问层
│   └── redis/        # Redis 数据访问层
├── docs/             # Swagger 自动生成文档
├── logic/            # 业务逻辑层
├── logger/           # 日志组件
├── middleware/        # 中间件 (JWT认证)
├── modles/           # 数据模型
├── pkg/
│   ├── jwt/          # JWT 签发与解析
│   └── snowflake/    # 雪花 ID 生成
├── router/           # 路由注册
├── settings/         # 配置读取
├── utils/            # 工具 (validator翻译器)
└── main.go           # 程序入口
```

## 投票热度算法

- 每投一票影响分数：`scorePerVote = 432`
- 200 张赞成票 = 86400 分 → 延续一天热度
- 投票窗口：帖子发布后 **7 天**
- 热度分数实时维护在 Redis ZSet 中，`ZRevRange` 实现 O(log N) 分页查询
