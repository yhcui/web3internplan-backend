## 1. 数据模型

- [ ] 1.1 创建 `internal/model/banner.go` 文件
- [ ] 1.2 定义 Banner 结构体（包含所有字段和 GORM 标签）
- [ ] 1.3 添加 Swagger 文档注释

## 2. CRUD Handler

- [ ] 2.1 创建 `internal/handler/banner_handler.go` 文件
- [ ] 2.2 实现 GetBanners（分页查询，支持 status/tag 筛选）
- [ ] 2.3 实现 GetBanner（根据 ID 查询）
- [ ] 2.4 实现 CreateBanner（创建）
- [ ] 2.5 实现 UpdateBanner（更新）
- [ ] 2.6 实现 DeleteBanner（删除）

## 3. 图片上传功能

- [ ] 3.1 创建 `internal/handler/banner_upload.go` 文件
- [ ] 3.2 实现 UploadBannerImage handler
- [ ] 3.3 创建 `uploads/banners/` 目录
- [ ] 3.4 实现文件验证（大小、格式）
- [ ] 3.5 实现唯一文件名生成

## 4. 路由配置

- [ ] 4.1 修改 `internal/router/setup.go` 添加 banners 路由组
- [ ] 4.2 添加静态文件服务 `/uploads` 路由

## 5. 数据库迁移

- [ ] 5.1 修改 `cmd/main.go` 添加 Banner 模型自动迁移

## 6. Swagger 文档

- [ ] 6.1 为所有 handler 添加 Swagger 注释
- [ ] 6.2 在 `cmd/main.go` 添加 Banners 相关 API 说明
- [ ] 6.3 运行 `swag init` 重新生成文档
