package router

import (
	"github.com/example/gin-gorm-app/internal/middleware"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/example/gin-gorm-app/internal/client"
	"github.com/example/gin-gorm-app/internal/handler"
)

// RouterConfig 路由配置
type RouterConfig struct {
	AuthClient *client.AuthClient
}

// Setup 配置路由
func Setup(cfg *RouterConfig) *gin.Engine {
	r := gin.Default()

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 认证路由
	r.POST("/login", handler.Login(cfg.AuthClient))

	// API v1 路由组
	v1 := r.Group("/api/v1")
	v1.Use(middleware.AuthMiddleware())
	{

		// Items 路由（需要认证）
		items := v1.Group("/items")
		{
			items.GET("", handler.GetItems)
			items.GET("/:id", handler.GetItem)
			items.POST("", handler.CreateItem)
			items.PUT("/:id", handler.UpdateItem)
			items.DELETE("/:id", handler.DeleteItem)
		}
	}

	// Swagger 路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}
