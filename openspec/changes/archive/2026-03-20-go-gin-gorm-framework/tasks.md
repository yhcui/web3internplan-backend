## 1. 项目初始化

- [x] 1.1 创建项目目录结构（cmd/, internal/, pkg/, configs/）
- [x] 1.2 初始化 Go 模块并创建 go.mod
- [x] 1.3 创建 .gitignore 文件（包含 .env 忽略规则）
- [x] 1.4 创建 .env.example 模板文件

## 2. 依赖安装

- [x] 2.1 安装 Gin Web 框架
- [x] 2.2 安装 GORM 和 MySQL 驱动
- [x] 2.3 安装 Swaggo Swagger 工具
- [x] 2.4 安装 godotenv 环境变量加载库

## 3. 配置管理

- [x] 3.1 创建配置结构体（Config）
- [x] 3.2 实现从环境变量加载配置的函数
- [x] 3.3 创建 configs/config.go 配置文件

## 4. 数据库层

- [x] 4.1 创建 internal/database/connection.go
- [x] 4.2 实现数据库连接函数（含连接池配置）
- [x] 4.3 创建 internal/model/item.go 示例模型

## 5. Gin 服务器

- [x] 5.1 创建 internal/router/setup.go
- [x] 5.2 配置 Gin 中间件（日志、恢复、CORS）
- [x] 5.3 设置 API 路由组（/api/v1）
- [x] 5.4 配置 Swagger 路由

## 6. 示例 API

- [x] 6.1 创建 internal/handler/item_handler.go
- [x] 6.2 实现 GET /items 列表接口
- [x] 6.3 实现 GET /items/:id 详情接口
- [x] 6.4 实现 POST /items 创建接口
- [x] 6.5 实现 PUT /items/:id 更新接口
- [x] 6.6 实现 DELETE /items/:id 删除接口
- [x] 6.7 为所有接口添加 Swagger 注释

## 7. 入口文件

- [x] 7.1 创建 cmd/main.go
- [x] 7.2 实现应用启动逻辑（加载配置、连接数据库、启动服务器）
- [x] 7.3 运行 swag init 生成文档

## 8. 验证

- [ ] 8.1 启动服务器验证运行
- [ ] 8.2 访问 Swagger UI 验证文档
- [ ] 8.3 测试 CRUD API 端点
