package middleware

import (
	"github.com/gin-gonic/gin"

	"admin-system/internal/shared/constants"
	"admin-system/internal/shared/utils"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader(constants.HeaderRequestID)
		if requestID == "" {
			requestID = utils.NewID()
		}
		c.Set(constants.ContextRequestID, requestID)
		c.Writer.Header().Set(constants.HeaderRequestID, requestID)
		c.Next()
	}
}
