package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
	"joymoment-server/internal/config"
	"joymoment-server/internal/pkg/response"
)

// IPRateLimiter IP 级别限流器
type IPRateLimiter struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
	rate     rate.Limit
	burst    int
}

// NewIPRateLimiter 创建 IP 限流器
func NewIPRateLimiter(r rate.Limit, burst int) *IPRateLimiter {
	return &IPRateLimiter{
		limiters: make(map[string]*rate.Limiter),
		rate:     r,
		burst:    burst,
	}
}

// GetLimiter 获取指定IP的限流器
func (l *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()

	limiter, exists := l.limiters[ip]
	if !exists {
		limiter = rate.NewLimiter(l.rate, l.burst)
		l.limiters[ip] = limiter
	}
	return limiter
}

// cleanupLimiters 清理过期的限流器 (每5分钟执行一次)
func (l *IPRateLimiter) cleanupLimiters() {
	l.mu.Lock()
	defer l.mu.Unlock()

	// 简单清理: 每次保留最近的记录
	// 生产环境可以用 LRU 策略
	if len(l.limiters) > 10000 {
		l.limiters = make(map[string]*rate.Limiter)
	}
}

var ipLimiter *IPRateLimiter

// RateLimit 限流中间件
func RateLimit() gin.HandlerFunc {
	cfg := config.C.RateLimit

	// 全局限流: rps 请求/秒
	globalLimiter := rate.NewLimiter(rate.Limit(cfg.RPS), cfg.RPS*2)
	// IP 限流: 每IP ip_rps 请求/秒
	ipLimiter = NewIPRateLimiter(rate.Limit(cfg.IPRPS), cfg.IPRPS*3)

	// 定期清理
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			ipLimiter.cleanupLimiters()
		}
	}()

	return func(c *gin.Context) {
		// 全局限流
		if !globalLimiter.Allow() {
			response.ErrorTooManyRequests(c, "服务器繁忙,请稍后重试")
			c.Abort()
			return
		}

		// IP限流
		ip := c.ClientIP()
		if !ipLimiter.GetLimiter(ip).Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": "请求过于频繁,请稍后重试",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
