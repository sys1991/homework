package middleware

import (
	"homework/internal/pkg/errno"
	"homework/internal/pkg/jwt"
	"homework/internal/pkg/response"
	"strings"

	"github.com/gin-gonic/gin"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Fail(c, errno.Unauthorized, "未提供 token")
			c.Abort()
			return
		}

		// Authorization: Bearer xxx
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Fail(c, errno.Unauthorized, "token 格式错误")
			c.Abort()
			return
		}

		claims, err := jwt.ParseToken(parts[1])
		if err != nil {
			response.Fail(c, errno.Unauthorized, "token 无效或已过期")
			c.Abort()
			return
		}

		// 将 user_id 放入上下文
		c.Set("user_id", claims.UserId)

		c.Next()
	}
}
