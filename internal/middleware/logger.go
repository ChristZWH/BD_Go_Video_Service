package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 请求日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		log.Printf("[%d] %s %s %v",
			statusCode,
			c.Request.Method,
			path,
			latency,
		)
	}

	// CORSmiddleware is disabled — see cors.go for the real implementation.
	// Keep this comment to avoid confusion with the deprecated cors.go above.
}
