## 为什么

需要一个标准的 Go Web 开发框架来快速构建 RESTful API 服务，支持 Swagger 文档和 MySQL 数据库连接，提高开发效率和代码可维护性。

## 变更内容

- **新增** Go + Gin + GORM 基础框架
- **新增** Swagger API 文档支持
- **新增** MySQL 数据库连接配置
- **新增** 项目目录结构和基础配置

## 功能 (Capabilities)

### 新增功能

- `project-setup`: 项目目录结构、Go 模块配置、依赖管理
- `gin-server`: Gin 服务器配置、路由设置、中间件配置
- `gorm-database`: GORM 数据库连接、模型定义、自动迁移
- `swagger-docs`: Swagger 文档配置、API 注释规范
- `api-example`: 示例 API 端点、CRUD 操作演示

### 修改功能

## 影响

- **代码**: 新增项目基础结构
- **API**: 新增 RESTful API 端点
- **依赖项**:
  - github.com/gin-gonic/gin
  - gorm.io/gorm
  - gorm.io/driver/mysql
  - github.com/swaggo/gin-swagger
  - github.com/swaggo/swag
- **系统**: 需要 MySQL 数据库服务
