package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"joymoment-server/internal/pkg/response"
)

// Recovery 异常恢复中间件, 防止 panic 导致服务崩溃
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[PANIC] %v\n%s", err, debug.Stack())
				response.ErrorServer(c, "服务器内部错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}

// NotFound 404 处理
func NotFound() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"data":    nil,
			"message": "接口不存在",
		})
	}
}
