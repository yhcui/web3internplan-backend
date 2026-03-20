package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/example/gin-gorm-app/internal/client"
	"github.com/example/gin-gorm-app/internal/model"

	"github.com/gin-gonic/gin"
)

// Login 登录处理器
// @Summary 用户登录
// @Description 调用外部认证服务进行用户登录
// @Tags auth
// @Accept json
// @Produce json
// @Param request body model.LoginRequest true "登录信息"
// @Success 200 {object} client.LoginResponse "登录成功"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 503 {object} map[string]string "外部服务不可用"
// @Failure 504 {object} map[string]string "请求超时"
// @Router /api/v1/login [post]
func Login(authClient *client.AuthClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req model.LoginRequest

		// 验证请求参数
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误：" + err.Error()})
			return
		}

		// 调用外部认证服务
		resp, err := authClient.Login(&req)
		if err != nil {
			// 判断错误类型
			if errors.Is(err, context.DeadlineExceeded) || err.Error() == "请求超时" {
				c.JSON(http.StatusGatewayTimeout, gin.H{"error": "请求超时，请稍后重试"})
				return
			}
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "认证服务不可用：" + err.Error()})
			return
		}

		// 返回认证结果
		c.JSON(http.StatusOK, resp)
	}
}
