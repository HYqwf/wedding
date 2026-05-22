package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	jwtPkg "joymoment-server/internal/pkg/jwt"
	"joymoment-server/internal/pkg/response"
)

const (
	// ContextUserID 用户ID上下文key
	ContextUserID = "user_id"
	// ContextOpenID 微信OpenID上下文key
	ContextOpenID = "openid"
)

// JWTAuth JWT 鉴权中间件
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.ErrorUnauthorized(c, "请先登录")
			c.Abort()
			return
		}

		// Bearer {token}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.ErrorUnauthorized(c, "认证格式错误")
			c.Abort()
			return
		}

		claims, err := jwtPkg.ParseToken(parts[1])
		if err != nil {
			switch err {
			case jwtPkg.ErrTokenExpired:
				response.ErrorUnauthorized(c, "登录已过期,请重新登录")
			case jwtPkg.ErrTokenMalformed:
				response.ErrorUnauthorized(c, "认证格式错误")
			default:
				response.ErrorUnauthorized(c, "认证失败")
			}
			c.Abort()
			return
		}

		// 将用户信息写入上下文
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextOpenID, claims.OpenID)
		c.Next()
	}
}

// OptionalJWT 可选JWT鉴权(未登录也能访问,但有登录信息时携带)
func OptionalJWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			claims, err := jwtPkg.ParseToken(parts[1])
			if err == nil {
				c.Set(ContextUserID, claims.UserID)
				c.Set(ContextOpenID, claims.OpenID)
			}
		}
		c.Next()
	}
}

// GetUserID 从上下文获取用户ID
func GetUserID(c *gin.Context) int64 {
	id, _ := c.Get(ContextUserID)
	if id == nil {
		return 0
	}
	return id.(int64)
}

// GetOpenID 从上下文获取OpenID
func GetOpenID(c *gin.Context) string {
	id, _ := c.Get(ContextOpenID)
	if id == nil {
		return ""
	}
	return id.(string)
}
