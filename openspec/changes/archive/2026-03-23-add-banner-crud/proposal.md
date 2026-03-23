## 为什么

需要实现 banners 表的 CRUD 功能，用于管理首页/活动/推广横幅。当前系统缺少对 banners 数据的管理接口，需要添加分页查询、详情查询、增删改功能，以及图片上传和访问能力。

## 变更内容

- **新增 Banner 模型**：创建 `internal/model/banner.go`，定义 Banner 结构体和 GORM 模型
- **新增 Banner Handler**：创建 `internal/handler/banner_handler.go`，实现 CRUD 和分页查询逻辑
- **新增图片上传功能**：创建 `internal/handler/banner_upload.go`，处理图片上传到本地存储
- **新增图片访问接口**：创建路由 `/uploads/banners/*` 提供本地图片文件的 HTTP 访问
- **新增路由配置**：在 `internal/router/setup.go` 中添加 `/api/v1/banners` 路由组和静态文件服务
- **数据库迁移**：启动时自动迁移 Banner 模型到数据库

## 功能 (Capabilities)

### 新增功能
- `banner-crud`: banners 表的增删改查功能，包括分页查询、详情查询、创建、更新、删除
- `banner-image-upload`: banner 图片上传功能，存储到本地 `uploads/banners/` 目录
- `banner-image-access`: 通过 HTTP 访问已上传的 banner 图片

### 修改功能
- 无

## 影响

- **新增文件**:
  - `internal/model/banner.go` - Banner 数据模型
  - `internal/handler/banner_handler.go` - Banner CRUD 处理器
  - `internal/handler/banner_upload.go` - 图片上传处理器
  - `uploads/banners/` - 本地图片存储目录
- **修改文件**:
  - `internal/router/setup.go` - 添加 banners 路由和静态文件服务
  - `cmd/main.go` - 添加 Banner 模型自动迁移
- **API 变更**:
  - 新增 `GET/POST /api/v1/banners` - 分页查询/创建
  - 新增 `GET/PUT/DELETE /api/v1/banners/:id` - 详情/更新/删除
  - 新增 `POST /api/v1/banners/upload` - 图片上传
  - 新增 `GET /uploads/banners/*` - 图片访问
