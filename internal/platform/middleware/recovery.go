package middleware

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"admin-system/internal/shared/constants"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

func Recovery(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				requestID, _ := c.Get(constants.ContextRequestID)
				log.Error("panic recovered",
					zap.Any("panic", rec),
					zap.Any("request_id", requestID),
					zap.String("path", c.Request.URL.Path),
				)
				response.Abort(c, apperrors.ErrInternal)
			}
		}()
		c.Next()
	}
}
