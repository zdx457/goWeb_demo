# Golang 极简用户中心 (User Center)

本项目为一个满足零配置、开箱即用的轻量级用户服务，集成了 MySQL 数据库、Redis 缓存和现代化的前端界面。

## 🌟 核心设计亮点

1. **企业级架构设计**：采用 MySQL + Redis 双存储架构，实现数据持久化与高性能缓存的完美结合
2. **高强度安全脱敏**：数据库内部使用整型自增 ID (`InternalID`) 保证检索性能，但与前端交互时，严格采用基于 `crypto/rand` 生成的哈希字符串 (`SecureID`)。彻底避免了连续数字 ID 带来的被恶意遍历拉取用户数据的风险
3. **缓存旁路模式**：实现了经典的高并发缓存策略，先查 Redis，未命中再查 MySQL 并回写缓存
4. **完整验证码系统**：采用手机号验证码登录，支持防刷机制、验证码过期、阅后即焚等安全特性。开发环境支持测试后门 `000000`
5. **Docker 容器化部署**：一键启动完整的技术栈，包括 Go 服务、MySQL、Redis 和 phpMyAdmin

## 🛠 技术栈

- **后端框架**：Go 1.22 + 标准库 net/http
- **数据库 ORM**：GORM
- **缓存**：Redis (go-redis/v9)
- **容器化**：Docker + Docker Compose
- **数据库管理**：phpMyAdmin
- **前端**：原生 HTML + JavaScript + Fetch API

## 📋 功能特性

- ✅ 用户注册/登录一体化
- ✅ 手机号验证码登录系统
- ✅ 60秒防刷机制，防止恶意发送
- ✅ 5分钟验证码有效期
- ✅ 验证成功后自动删除验证码（防重放攻击）
- ✅ 用户信息查询与更新
- ✅ 安全的用户身份标识系统
- ✅ Redis 缓存加速
- ✅ CORS 跨域支持
- ✅ 数据库自动迁移
- ✅ 完整的 Docker 部署方案
- ✅ 前端倒计时功能和友好的交互体验

## 🚀 快速开始

### 环境要求

- Docker
- Docker Compose

### 一键启动

```bash
docker compose up -d
```

### 服务访问

- **前端页面**：http://localhost:8080
- **phpMyAdmin**：http://localhost:8081
  - 用户名：root
  - 密码：root1234
- **Go API 服务**：http://localhost:8080/api

### Docker 容器管理

```bash
# 进入 Go 服务容器
docker exec -it user-center-container sh

# 查看服务日志
docker compose logs -f golang-env

# 查看所有容器状态
docker compose ps

# 停止所有服务
docker compose down

# 停止并删除数据卷
docker compose down -v
```

## 📡 API 文档

### 发送验证码接口

**接口地址**：`POST /api/sms/send`

**请求参数**：
```json
{
  "phone": "13800138000"
}
```

**响应数据**：
```json
{
  "message": "验证码发送成功"
}
```

**错误响应**：
```json
{
  "error": "发送太频繁，请 60 秒后再试"
}
```

**功能说明**：
- 生成6位随机数字验证码
- 60秒内同一手机号只能发送一次
- 验证码5分钟内有效
- 开发环境在后端控制台打印验证码

### 登录/注册接口

**接口地址**：`POST /api/login`

**请求参数**：
```json
{
  "phone": "13800138000",
  "code": "123456"
}
```

**功能说明**：
- 支持使用真实验证码登录
- 开发环境支持测试后门：输入 `000000` 可直接登录
- 验证成功后自动删除验证码，防止重复使用
- 新用户自动注册，老用户直接登录

**响应数据**：
```json
{
  "user_id": "a1b2c3d4e5f6...",
  "phone": "13800138000",
  "nickname": "新用户_8000"
}
```

### 用户资料接口

**查询资料**：`GET /api/profile`

**请求头**：
```
X-User-ID: a1b2c3d4e5f6...
```

**响应数据**：
```json
{
  "user_id": "a1b2c3d4e5f6...",
  "phone": "13800138000",
  "nickname": "新用户_8000"
}
```

**更新资料**：`POST /api/profile`

**请求头**：
```
X-User-ID: a1b2c3d4e5f6...
```

**请求参数**：
```json
{
  "nickname": "新昵称"
}
```

**响应数据**：
```json
{
  "message": "昵称更新成功"
}
```

## 📁 项目结构

```
goWeb_demo/
├── main.go           # 主程序入口、路由注册、服务启动
├── handler.go        # HTTP 请求处理器、业务逻辑实现、CORS 中间件
├── mysql.go          # MySQL 数据库连接、数据模型定义、自动迁移
├── redis.go          # Redis 缓存操作、验证码存储、防刷锁机制
├── frontend/         # 前端页面目录
│   └── index.html    # 用户登录注册页面
├── logs/             # 日志目录
│   └── data.json     # 运行日志文件
├── docker-compose.yml # Docker 容器编排配置
├── go.mod            # Go 模块依赖声明
├── go.sum            # 依赖版本锁定文件
├── start.sh          # 服务启动脚本
└── .gitignore        # Git 版本控制忽略配置
```

### 核心模块说明

#### [main.go](file:///d:\go_project\goWeb_demo\main.go)

主程序入口文件，负责：
- 初始化 MySQL 和 Redis 连接
- 注册 API 路由：
  - `/api/sms/send` - 发送验证码接口
  - `/api/login` - 用户登录/注册接口
  - `/api/profile` - 用户资料查询和更新接口
- 托管前端静态文件
- 启动 HTTP 服务监听 0.0.0.0:8080

#### [handler.go](file:///d:\go_project\goWeb_demo\handler.go)

业务逻辑处理器，包含：
- `generateSecureID()` - 使用 crypto/rand 生成 32 位安全用户 ID
- `enableCORS()` - CORS 中间件，支持跨域请求
- `sendSmsHandler()` - 验证码发送逻辑，包含 60 秒防刷检查
- `loginHandler()` - 用户登录注册核心逻辑，支持测试后门 000000
- `profileHandler()` - 用户资料管理，实现缓存旁路模式

#### [mysql.go](file:///d:\go_project\goWeb_demo\mysql.go)

数据库层实现：
- `User` 数据模型：
  - `ID` - MySQL 自增主键（内部使用）
  - `SecureID` - 加密用户标识（对外暴露）
  - `Phone` - 手机号（唯一索引）
  - `Nickname` - 用户昵称
- `InitMySQL()` - 数据库连接初始化
- 自动表结构迁移功能

#### [redis.go](file:///d:\go_project\goWeb_demo\redis.go)

缓存和验证码管理：
- `SetUserCache()` / `GetUserCache()` - 用户缓存读写（1小时TTL）
- `DeleteUserCache()` - 缓存失效处理
- `SetSmsLock()` - 60秒防刷锁（SetNX实现）
- `SetVerifyCode()` - 验证码存储（5分钟TTL）
- `GetVerifyCode()` - 验证码读取
- `DeleteVerifyCode()` - 验证码销毁（阅后即焚）

## 🔐 安全特性

1. **安全 ID 生成**：使用 `crypto/rand` 生成 32 位十六进制字符串
2. **验证码防刷机制**：60秒发送限制，防止恶意轰炸
3. **验证码过期机制**：5分钟自动过期，减少安全窗口
4. **阅后即焚策略**：验证成功后立即删除验证码，防止重放攻击
5. **原子操作保证**：使用 Redis SetNX 实现防刷锁，防止并发问题
6. **CORS 保护**：配置跨域资源共享策略
7. **缓存失效策略**：数据更新时自动清理相关缓存
8. **数据库索引**：为关键字段添加唯一索引

## 📊 性能优化

1. **Redis 缓存**：热点数据缓存，缓存过期时间 1 小时
2. **连接池**：数据库和 Redis 都使用连接池管理
3. **缓存旁路模式**：减少数据库访问压力
4. **异步处理**：支持高并发请求

## 🐛 故障排查

### 常见问题

1. **端口冲突**：修改 docker-compose.yml 中的端口映射
2. **数据库连接失败**：检查 MySQL 容器是否正常启动
3. **缓存未命中**：查看 Redis 连接状态
4. **验证码发送失败**：检查手机号格式是否正确，是否在60秒防刷期内
5. **验证码校验失败**：检查验证码是否正确、是否已过期（5分钟有效期）

### 测试指南

1. **正常流程测试**：
   - 输入手机号：13800138000
   - 点击"获取验证码"按钮
   - 查看后端控制台输出的6位验证码
   - 输入验证码完成登录

2. **防刷机制测试**：
   - 连续点击"获取验证码"按钮
   - 应该看到"发送太频繁，请60秒后再试"的提示
   - 等待60秒后可重新发送

3. **测试后门使用**：
   - 直接输入验证码：000000
   - 可跳过验证码校验直接登录（仅开发环境）

### 日志查看

```bash
# 查看 Go 服务日志
docker compose logs -f golang-env

# 查看 MySQL 日志
docker compose logs -f mysql-db

# 查看 Redis 日志
docker compose logs -f redis-cache
```

## 🔧 配置说明

### Docker 环境变量

项目通过 docker-compose.yml 配置以下环境变量：

- `GOPROXY=https://goproxy.cn,direct` - Go 模块代理加速
- `GO111MODULE=on` - 启用 Go 模块支持
- `MYSQL_DSN` - MySQL 数据库连接字符串（容器内指向 mysql-db 服务）
- `REDIS_ADDR` - Redis 服务地址（容器内指向 redis-cache 服务）

### Docker 存储配置

- **MySQL 数据卷**：`mysql_data` 命名卷，持久化存储数据库文件
- **Redis 数据卷**：`redis_data` 命名卷，配合 AOF 持久化确保数据安全
- **应用代码挂载**：当前目录挂载到容器 `/usr/src/app`，实现代码热更新

### 数据库配置

- **MySQL**：8.0 官方镜像，端口 3306（对外映射），密码 root1234
- **Redis**：Alpine 轻量镜像，端口 6379（对外映射），开启 AOF 持久化
- **phpMyAdmin**：提供 Web 界面的数据库管理工具

### 本地开发配置

如需本地直接运行（非 Docker），需设置环境变量：

```bash
export MYSQL_DSN="root:root1234@tcp(127.0.0.1:3306)/user_center?charset=utf8mb4&parseTime=True&loc=Local"
export REDIS_ADDR="127.0.0.1:6379"
```

## 📝 开发指南

### 本地开发（非 Docker）

```bash
# 安装依赖
go mod download

# 设置本地环境变量
export MYSQL_DSN="root:root1234@tcp(127.0.0.1:3306)/user_center?charset=utf8mb4&parseTime=True&loc=Local"
export REDIS_ADDR="127.0.0.1:6379"

# 运行服务
go run .
```

### 项目架构图

```
┌─────────────────────────────────────────────────────────┐
│                     前端浏览器                           │
│            (http://localhost:8080)                      │
└─────────────────┬───────────────────────────────────────┘
                  │ HTTP + JSON
                  ▼
┌─────────────────────────────────────────────────────────┐
│              Go HTTP Server (net/http)                   │
│  ┌──────────────┬──────────────┬──────────────┐          │
│  │ sendSmsHandler│ loginHandler│ profileHandler│        │
│  └──────┬───────┴──────┬───────┴──────┬───────┘          │
│         │              │              │                   │
│         │    ┌─────────┴─────────┐    │                   │
│         │    │   业务逻辑层      │    │                   │
│         │    │ • generateSecureID() │ │                   │
│         │    │ • enableCORS()    │    │                   │
│         │    └─────────┬─────────┘    │                   │
│         │              │              │                   │
│         ▼              ▼              ▼                   │
│  ┌─────────────────────────────────────────────┐         │
│  │              数据访问层                       │         │
│  │  ┌─────────────────┐  ┌─────────────────┐   │         │
│  │  │    MySQL 层     │  │   Redis 层      │   │         │
│  │  │  (GORM + MySQL) │  │ (go-redis/v9)   │   │         │
│  │  │  用户数据持久化  │  │ 验证码/缓存     │   │         │
│  │  └────────┬────────┘  └────────┬────────┘   │         │
│  └───────────┼────────────────────┼────────────┘         │
│              │                    │                       │
│              ▼                    ▼                       │
│     ┌──────────────┐      ┌──────────────┐                │
│     │   MySQL 8.0  │      │ Redis Alpine │                │
│     │     3306      │      │    6379      │                │
│     └──────────────┘      └──────────────┘                │
└─────────────────────────────────────────────────────────┘
```

## 📄 许可证

MIT License

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

---

## 📌 生产环境部署建议

### 安全加固

1. **移除测试后门**：生产环境删除 handler.go 中的 `000000` 测试后门逻辑
2. **短信服务集成**：将模拟短信替换为真实的阿里云/腾讯云短信服务
3. **Redis 密码认证**：为 Redis 添加密码认证
4. **数据库连接加密**：启用 MySQL SSL/TLS 加密连接
5. **环境变量管理**：使用 Docker Secrets 或 Vault 管理敏感配置

### 性能优化

1. **连接池调优**：根据实际并发量调整 MySQL 和 Redis 的连接池大小
2. **缓存策略**：
   - 根据业务特点调整用户缓存 TTL
   - 考虑使用 Redis Cluster 实现缓存高可用
3. **数据库优化**：
   - 定期分析和优化查询
   - 考虑添加只读副本分离查询压力
   - 使用连接池管理数据库连接

### 监控告警

建议添加以下监控指标：
- API 请求量和响应时间
- MySQL 查询性能和连接状态
- Redis 缓存命中率和内存使用
- 验证码发送成功率和失败原因
- 系统错误日志和异常报警