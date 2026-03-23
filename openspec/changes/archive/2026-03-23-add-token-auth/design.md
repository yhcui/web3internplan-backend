## 上下文

当前项目使用 Gin 框架和 GORM ORM，外部认证服务返回的响应包含 `accessToken` 和 `refreshToken`。items 路由组（GET/POST/PUT/DELETE /api/v1/items/*）目前没有认证保护。

**约束条件：**
- accessToken 来自外部认证服务（apibeta.moledao.io），token 格式为标准 JWT
- 不能修改外部认证服务的行为
- 需要与现有 handler 代码兼容

## 目标 / 非目标

**目标：**
- 为 items 路由添加 JWT token 验证中间件
- 验证 token 有效期，拒绝过期 token
- 从 token 中提取用户 ID 并存入 gin.Context
- 提供辅助函数供 handler 获取当前用户 ID

**非目标：**
- 不实现 token 刷新逻辑（由客户端负责）
- 不实现用户会话管理
- 不修改 login 接口（保持现有认证流程）
- 不实现细粒度的权限控制（所有认证用户同等访问）

## 决策

### 1. JWT 库选择：golang-jwt/jwt/v5

**理由：**
- 社区标准库，维护活跃
- 支持标准的 JWT 声明（exp, iat, sub 等）
- API 简洁，易于使用

**替代方案：**
- `golang-jwt/jwt/v4` - v5 是更新的版本，有更好的 API 设计
- `lestrrat-go/jwx` - 更复杂，适合需要 JWKS 的场景

### 2. 中间件实现方式

**决策：** 使用 gin.HandlerFunc 模式的中间件函数

```go
func AuthMiddleware(secretKey []byte) gin.HandlerFunc
```

**理由：**
- 与现有路由配置风格一致
- Gin 原生支持的中间件模式
- 易于测试和复用

### 3. Token 验证策略

**决策：** 仅验证 token 格式和有效期（exp 声明），不进行签名验证

**理由：**
- 外部认证服务返回的 token 可能是 opaque token 或我们不知道签名密钥
- 如果 token 是 JWT 但没有有效的签名密钥，只能验证格式和有效期
- 更安全的做法是需要签名验证，但这需要认证服务提供公钥

**风险：** 如果 token 可以被伪造，则只能依赖有效期保护。建议后续添加签名验证。

### 4. 上下文键名

**决策：** 使用常量 `"userID"` 作为上下文键

```go
const UserIDKey = "userID"
func GetUserID(c *gin.Context) (uint, bool)
```

**理由：**
- 简单直观
- 导出辅助函数提供类型安全的访问

### 5. Header 格式

**决策：** 使用标准 `Authorization: Bearer <token>` 格式

**理由：**
- REST API 标准实践
- 与 Swagger/OpenAPI 兼容

## 风险 / 权衡

| 风险 | 缓解措施 |
|------|----------|
| 无法验证 token 签名（如果没有公钥） | 仅验证格式和有效期；建议认证服务提供签名验证能力 |
| token 过期时间由外部服务控制 | 依赖外部服务设置合理的过期时间 |
| 中间件可能影响性能 | JWT 解析开销很小（微秒级） |
| 破坏性变更（需要客户端添加 header） | 在文档中明确说明认证要求 |
