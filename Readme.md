# Golang 极简用户中心 (User Center)

本项目为一个满足零配置、开箱即用的轻量级用户服务，集成了 MySQL 数据库、Redis 缓存和现代化的前端界面。

## 🌟 核心设计亮点

1. **企业级架构设计**：采用 MySQL + Redis 双存储架构，实现数据持久化与高性能缓存的完美结合
2. **高强度安全脱敏**：数据库内部使用整型自增 ID (`InternalID`) 保证检索性能，但与前端交互时，严格采用基于 `crypto/rand` 生成的哈希字符串 (`SecureID`)。彻底避免了连续数字 ID 带来的被恶意遍历拉取用户数据的风险
3. **缓存旁路模式**：实现了经典的高并发缓存策略，先查 Redis，未命中再查 MySQL 并回写缓存
4. **极简认证流**：采用注册登录一体化设计。万能验证码 `000000` 即可秒速放行验证逻辑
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
- ✅ 手机号验证码登录（演示模式使用固定验证码）
- ✅ 用户信息查询与更新
- ✅ 安全的用户身份标识系统
- ✅ Redis 缓存加速
- ✅ CORS 跨域支持
- ✅ 数据库自动迁移
- ✅ 完整的 Docker 部署方案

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

### 登录/注册接口

**接口地址**：`POST /api/login`

**请求参数**：
```json
{
  "phone": "13800138000",
  "code": "000000"
}
```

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
├── main.go           # 主程序入口
├── handler.go        # HTTP 请求处理器
├── mysql.go          # MySQL 数据库连接和模型
├── redis.go          # Redis 缓存操作
├── frontend/         # 前端页面
│   └── index.html
├── logs/             # 日志目录
│   └── data.json
├── docker-compose.yml # Docker 编排配置
├── go.mod            # Go 模块依赖
├── go.sum            # 依赖版本锁定
├── start.sh          # 启动脚本
└── .gitignore        # Git 忽略配置
```

## 🔧 配置说明

### 环境变量

项目支持通过环境变量进行配置：

- `MYSQL_DSN`：MySQL 数据库连接字符串
- `REDIS_ADDR`：Redis 服务器地址
- `GOPROXY`：Go 模块代理地址
- `GO111MODULE`：Go 模块支持开关

### 数据库配置

- **MySQL**：8.0 版本，默认端口 3306
- **Redis**：Alpine 版本，默认端口 6379，开启 AOF 持久化
- **数据卷**：使用 Docker 命名卷持久化数据

## 🔐 安全特性

1. **安全 ID 生成**：使用 `crypto/rand` 生成 32 位十六进制字符串
2. **CORS 保护**：配置跨域资源共享策略
3. **缓存失效策略**：数据更新时自动清理相关缓存
4. **数据库索引**：为关键字段添加唯一索引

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

### 日志查看

```bash
# 查看 Go 服务日志
docker compose logs -f golang-env

# 查看 MySQL 日志
docker compose logs -f mysql-db

# 查看 Redis 日志
docker compose logs -f redis-cache
```

## 📝 开发指南

### 本地开发

```bash
# 安装依赖
go mod download

# 设置本地环境变量
export MYSQL_DSN="root:root1234@tcp(127.0.0.1:3306)/user_center?charset=utf8mb4&parseTime=True&loc=Local"
export REDIS_ADDR="127.0.0.1:6379"

# 运行服务
go run .
```

### 代码结构说明

- [main.go](file:///d:\go_project\goWeb_demo\main.go)：服务启动、路由注册
- [handler.go](file:///d:\go_project\goWeb_demo\handler.go)：业务逻辑处理、CORS 中间件
- [mysql.go](file:///d:\go_project\goWeb_demo\mysql.go)：数据模型定义、数据库初始化
- [redis.go](file:///d:\go_project\goWeb_demo\redis.go)：缓存操作、连接管理

## 📄 许可证

MIT License

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！