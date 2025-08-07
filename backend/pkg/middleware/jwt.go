package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTAuth JWT认证中间件
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未提供认证信息",
			})
			c.Abort()
			return
		}

		// 检查Bearer前缀
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "认证格式错误",
			})
			c.Abort()
			return
		}

		// 解析token
		token := parts[1]
		claims := jwt.MapClaims{}
		_, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte("your-secret-key"), nil // 使用配置文件中的密钥
		})

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "无效的token",
			})
			c.Abort()
			return
		}

		// 将用户信息存储到上下文
		if userID, exists := claims["user_id"]; exists {
			// 将float64转换为uint
			if userIDFloat, ok := userID.(float64); ok {
				c.Set("userID", uint(userIDFloat))
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":    500,
					"message": "无效的用户ID",
				})
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

// GetUserID 从上下文中获取用户ID
func GetUserID(c *gin.Context) uint {
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(uint); ok {
			return id
		}
	}
	return 0
}

// ValidateToken 验证token并返回用户ID
func ValidateToken(tokenString string) (uint, error) {
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte("your-secret-key"), nil // 使用配置文件中的密钥
	})

	if err != nil {
		return 0, err
	}

	// 获取用户ID
	if userID, exists := claims["user_id"]; exists {
		if userIDFloat, ok := userID.(float64); ok {
			return uint(userIDFloat), nil
		}
		return 0, fmt.Errorf("无效的用户ID")
	}

	return 0, fmt.Errorf("token中未包含用户ID")
}
