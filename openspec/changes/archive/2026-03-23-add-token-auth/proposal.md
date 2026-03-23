## 为什么

当前 API 的 items 路由（GET/POST/PUT/DELETE）没有认证保护，任何用户都可以访问。需要添加 accessToken 验证机制，确保只有认证用户才能访问这些受保护的接口，同时让 handler 能够获取当前登录用户的 ID。

## 变更内容

- **新增 JWT 认证中间件**：解析和验证 accessToken，检查有效期
- **新增上下文用户 ID 存储**：将解析后的用户 ID 存入 gin.Context
- **修改路由配置**：为 items 路由组添加认证中间件保护
- **新增辅助函数**：提供从上下文获取用户 ID 的工具函数

## 功能 (Capabilities)

### 新增功能
- `token-middleware`: JWT token 验证中间件，包括 token 解析、有效期验证、错误处理
- `context-user-id`: 从 token 解析用户 ID 并存入上下文，提供获取用户 ID 的辅助函数

### 修改功能
- 无

## 影响

- **新增文件**: `internal/middleware/auth.go` - JWT 认证中间件
- **修改文件**: `internal/router/setup.go` - 为 items 路由添加中间件
- **新增依赖**: `github.com/golang-jwt/jwt/v5` - JWT 解析库
- **API 变更**: /api/v1/items/* 路由需要 Authorization header 携带 Bearer token
