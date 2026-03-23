## 新增需求

### 需求：中间件必须验证 Authorization header 是否存在

系统必须检查请求头中是否包含 `Authorization` 字段，且格式为 `Bearer <token>`。

#### 场景：缺少 Authorization header
- **当** 请求未包含 `Authorization` header
- **那么** 中间件必须返回 401 Unauthorized 并中断请求

#### 场景：Authorization header 格式错误
- **当** `Authorization` header 不以 `Bearer ` 开头
- **那么** 中间件必须返回 401 Unauthorized 并中断请求

### 需求：中间件必须解析和验证 JWT token

系统必须使用 golang-jwt/jwt/v5 解析 token，并验证其有效性。

#### 场景：Token 格式有效
- **当** token 是有效的 JWT 格式
- **那么** 中间件必须成功解析并继续处理请求

#### 场景：Token 格式无效
- **当** token 不是有效的 JWT 格式
- **那么** 中间件必须返回 401 Unauthorized 并中断请求

### 需求：中间件必须验证 token 未过期

系统必须检查 JWT 的 `exp` (expiration) 声明，确保 token 未过期。

#### 场景：Token 未过期
- **当** 当前时间早于 `exp` 声明的时间
- **那么** 中间件必须允许请求继续

#### 场景：Token 已过期
- **当** 当前时间晚于或等于 `exp` 声明的时间
- **那么** 中间件必须返回 401 Unauthorized 并中断请求
