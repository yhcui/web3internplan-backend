## 新增需求

### 需求：系统必须生成 Swagger 文档

系统必须通过代码注释自动生成 Swagger/OpenAPI 文档。

#### 场景：初始化 Swagger
- **当** 应用程序启动时
- **那么** 必须配置 swag 生成 API 文档

#### 场景：访问文档 UI
- **当** 用户访问 /swagger/index.html 时
- **那么** 必须显示 Swagger UI 界面

### 需求：API 端点必须有注释

所有 API 处理器必须使用 swag 注释格式标注接口信息。

#### 场景：标注 GET 端点
- **当** 创建 GET 接口时
- **那么** 必须包含 @Summary、@Description、@Tags、@Success 注释

#### 场景：生成文档
- **当** 运行 swag init 命令时
- **那么** 必须生成 docs/docs.go 包含 API 文档
