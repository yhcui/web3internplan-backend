package main

import (
	"log"

	"github.com/example/gin-gorm-app/configs"
	_ "github.com/example/gin-gorm-app/docs"
	"github.com/example/gin-gorm-app/internal/client"
	"github.com/example/gin-gorm-app/internal/database"
	"github.com/example/gin-gorm-app/internal/model"
	"github.com/example/gin-gorm-app/internal/router"

	"github.com/gin-gonic/gin"
)

// @title Go Gin GORM API
// @version 1.0
// @description Go + Gin + GORM 基础框架示例 API
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败：%v", err)
	}

	// 初始化数据库
	if err := database.Init(&cfg.Database); err != nil {
		log.Fatalf("初始化数据库失败：%v", err)
	}

	// 自动迁移模型
	if err := database.GetDB().AutoMigrate(&model.Item{}, &model.Banner{}); err != nil {
		log.Fatalf("数据库迁移失败：%v", err)
	}

	// 初始化认证客户端
	authClient := client.NewAuthClient(cfg.Auth.APIURL, cfg.Auth.Timeout)

	// 设置路由
	r := router.Setup(&router.RouterConfig{
		AuthClient: authClient,
	})

	// 启动服务器
	addr := ":" + cfg.Server.Port
	log.Printf("服务器启动在 %s", addr)
	log.Printf("Swagger UI: http://localhost%s/swagger/index.html", addr)
	log.Printf("登录接口：POST http://localhost%s/login", addr)
	log.Printf("Items 接口：http://localhost%s/api/v1/items", addr)
	log.Printf("Banners 接口：http://localhost%s/api/v1/banners", addr)
	log.Printf("图片上传：POST http://localhost%s/api/v1/banners/upload", addr)
	log.Printf("图片访问：http://localhost%s/uploads/banners/{filename}", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("启动服务器失败：%v", err)
	}
}

// 禁用 Gin 调试模式（生产环境）
func init() {
	gin.SetMode(gin.ReleaseMode)
}
