## 1. 依赖和结构

- [ ] 1.1 添加 golang-jwt/jwt/v5 依赖到 go.mod
- [ ] 1.2 创建 internal/middleware 目录

## 2. JWT 认证中间件实现

- [ ] 2.1 创建 internal/middleware/auth.go 文件
- [ ] 2.2 实现 AuthMiddleware 函数（解析 Authorization header）
- [ ] 2.3 实现 JWT 解析和有效期验证
- [ ] 2.4 实现用户 ID 提取并存入 gin.Context
- [ ] 2.5 实现错误处理和响应

## 3. 上下文辅助函数

- [ ] 3.1 定义 UserIDKey 常量
- [ ] 3.2 实现 GetUserID 辅助函数

## 4. 路由配置

- [ ] 4.1 修改 internal/router/setup.go 导入中间件
- [ ] 4.2 为 items 路由组添加 AuthMiddleware

## 5. 配置和文档

- [ ] 5.1 添加 JWT_SECRET 到 .env.example（用于签名验证，可选）
- [ ] 5.2 更新 Swagger 文档说明认证要求
