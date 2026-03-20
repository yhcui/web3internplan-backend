## 1. 环境配置

- [x] 1.1 在 configs/config.go 中添加 AuthConfig 配置结构
- [x] 1.2 添加 AUTH_API_URL 和 AUTH_API_TIMEOUT 环境变量支持
- [x] 1.3 更新 .env.example 添加认证服务配置示例

## 2. 数据类型定义

- [x] 2.1 创建 internal/model/login.go 定义请求结构
- [x] 2.2 创建 internal/client/types.go 定义外部 API 响应结构
- [x] 2.3 定义 LoginRequest、LoginResponse、UserData 结构体

## 3. 认证客户端

- [x] 3.1 创建 internal/client/auth_client.go
- [x] 3.2 实现 Login 函数调用外部认证服务
- [x] 3.3 实现 HTTP 超时和错误处理

## 4. 登录处理器

- [x] 4.1 创建 internal/handler/login_handler.go
- [x] 4.2 实现 Login 处理器函数
- [x] 4.3 添加请求验证逻辑
- [x] 4.4 为登录接口添加 Swagger 注释

## 5. 路由配置

- [x] 5.1 在 internal/router/setup.go 中添加登录路由
- [x] 5.2 配置 POST /api/v1/login 路由

## 6. 验证

- [x] 6.1 编译验证代码
- [ ] 6.2 测试登录接口
