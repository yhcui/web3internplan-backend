# Web3 Intern Plan Backend

Go + Gin + GORM 基础框架示例 API

## 环境要求

- Go 1.25.0+
- MySQL 5.7+

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 配置环境变量

复制 `.env.example` 为 `.env` 并修改配置：

```bash
cp .env.example .env
```

编辑 `.env` 文件，配置数据库连接：

```env
# 服务器配置
SERVER_PORT=8080

# 数据库配置
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=internplan

# 数据库连接池配置
DB_MAX_IDLE_CONNS=10
DB_MAX_OPEN_CONNS=100
DB_CONN_MAX_LIFETIME=1h

# 认证服务配置
AUTH_API_URL=https://apibeta.moledao.io/api/auth/login/intern
AUTH_API_TIMEOUT=30
```

### 3. 创建数据库

在 MySQL 中创建数据库：

```sql
CREATE DATABASE internplan CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 4. 启动服务

**开发模式（热重载需配合 air 等工具）：**

```bash
go run cmd/main.go
```

**编译后运行：**

```bash
# 编译
go build -o server.exe cmd/main.go

# 运行
./server.exe
```

## API 文档

启动服务后访问：

- **Swagger UI**: http://localhost:8080/swagger/index.html

### 主要接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /health | 健康检查 |
| POST | /api/v1/login | 用户登录 |
| GET | /api/v1/items | 获取物品列表 |
| POST | /api/v1/items | 创建物品 |
| PUT | /api/v1/items/:id | 更新物品 |
| DELETE | /api/v1/items/:id | 删除物品 |

## 项目结构

```
.
├── cmd/              # 应用入口
│   └── main.go
├── configs/          # 配置加载
├── internal/
│   ├── client/       # 外部 API 客户端
│   ├── database/     # 数据库连接
│   ├── handler/      # HTTP 处理器
│   ├── model/        # 数据模型
│   └── router/       # 路由配置
├── .env.example      # 环境变量示例
└── go.mod            # Go 模块定义
```

## 重新生成 Swagger 文档

如需更新 API 文档注释，请安装 swag 并重新生成：

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/main.go -o ./docs
```
