package middleware

import (
	"time"

	"github.com/gin-gonic/gin"

	"admin-system/internal/platform/metrics"
)

func Metrics(collector *metrics.Collector) gin.HandlerFunc {
	return func(c *gin.Context) {
		if collector == nil {
			c.Next()
			return
		}
		start := time.Now()
		c.Next()
		failed := c.Writer.Status() >= 400
		collector.Observe(time.Since(start), failed)
	}
}
