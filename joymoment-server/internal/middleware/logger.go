package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 请求日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method

		if query != "" {
			path = path + "?" + query
		}

		gin.DefaultWriter.Write([]byte(
			fmt.Sprintf("[GIN] %s | %s | %s | %s | %d | %s\n",
				time.Now().Format("2006/01/02 - 15:04:05"),
				method, path, clientIP, status, latency,
			),
		))
	}
}
