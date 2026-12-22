package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"admin-system/internal/platform/auth"
	"admin-system/internal/shared/constants"
)

func AccessLog(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		requestID, _ := c.Get(constants.ContextRequestID)
		fields := []zap.Field{
			zap.Any("request_id", requestID),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.String("ip", c.ClientIP()),
		}
		if principal, ok := auth.GetPrincipal(c); ok {
			fields = append(fields,
				zap.Uint64("tenant_id", principal.TenantID),
				zap.Uint64("user_id", principal.UserID),
			)
		}
		log.Info("http_request", fields...)
	}
}
