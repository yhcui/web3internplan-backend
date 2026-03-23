## 新增需求

### 需求：中间件必须将用户 ID 存入上下文

系统必须在验证 token 成功后，从 token 的 `sub` 或 `id` 声明中提取用户 ID，并存入 gin.Context。

#### 场景：成功存储用户 ID
- **当** token 验证成功
- **那么** 用户 ID 必须以键 `"userID"` 存入上下文

### 需求：必须提供获取用户 ID 的辅助函数

系统必须提供导出的 `GetUserID(c *gin.Context) (uint, bool)` 函数供 handler 使用。

#### 场景：Handler 获取用户 ID
- **当** handler 调用 `GetUserID(c)`
- **那么** 函数必须返回存储的用户 ID 和 true

#### 场景：上下文中无用户 ID
- **当** 上下文中不存在用户 ID（未经过中间件）
- **那么** 函数必须返回 0 和 false
