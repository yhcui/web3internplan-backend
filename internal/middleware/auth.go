package middleware

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// UserIDKey 上下文中存储用户 ID 的键
const UserIDKey = "userID"

// AuthMiddleware JWT 认证中间件
// 从 Authorization header 中提取并验证 token，将用户 ID 存入上下文
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取 Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "缺少 Authorization header"})
			c.Abort()
			return
		}

		// 验证 Bearer 格式
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header 格式错误，应为：Bearer <token>"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 解析 token（不验证签名，仅验证格式和有效期）
		// 使用 Parser 来跳过签名验证
		parser := jwt.NewParser(jwt.WithoutClaimsValidation())
		token, _, err := parser.ParseUnverified(tokenString, jwt.MapClaims{})
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的 token 格式"})
			c.Abort()
			return
		}

		// 验证 token 有效期
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无法解析 token claims"})
			c.Abort()
			return
		}

		// 检查 exp 声明（过期时间）
		if exp, exists := claims["exp"]; exists {
			var expInt int64
			switch expVal := exp.(type) {
			case float64:
				expInt = int64(expVal)
			case int64:
				expInt = expVal
			case json.Number:
				var err error
				expInt, err = expVal.Int64()
				if err != nil {
					c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的 exp 声明"})
					c.Abort()
					return
				}
			default:
				c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的 exp 声明类型"})
				c.Abort()
				return
			}

			if time.Unix(expInt, 0).Before(time.Now()) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "token 已过期"})
				c.Abort()
				return
			}
		}

		// 从 claims 中提取用户 ID
		// 尝试多个可能的字段名：sub, id, user_id, userID
		var userID interface{}
		for _, key := range []string{"sub", "id", "user_id", "userID"} {
			if val, exists := claims[key]; exists && val != nil {
				userID = val
				break
			}
		}

		if userID == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token 中未找到用户 ID"})
			c.Abort()
			return
		}

		// 将用户 ID 存入上下文
		c.Set(UserIDKey, userID)

		c.Next()
	}
}

// GetUserID 从上下文中获取用户 ID
// 返回用户 ID 和是否存在（bool）
func GetUserID(c *gin.Context) (interface{}, bool) {
	val, exists := c.Get(UserIDKey)
	if !exists {
		return nil, false
	}
	return val, true
}

// GetUserIDString 从上下文中获取用户 ID 并转换为字符串
func GetUserIDString(c *gin.Context) (string, bool) {
	val, exists := GetUserID(c)
	if !exists {
		return "", false
	}
	// 尝试转换为字符串
	if str, ok := val.(string); ok {
		return str, true
	}
	// 如果是浮点数（JSON 解析的默认类型），转换为字符串
	if num, ok := val.(float64); ok {
		return string(rune(num)), true
	}
	return "", false
}
