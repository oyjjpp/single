package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
)

type operationLogRow struct {
	TenantID       uint64    `gorm:"column:tenant_id"`
	UserID         uint64    `gorm:"column:user_id"`
	Username       string    `gorm:"column:username"`
	Module         string    `gorm:"column:module"`
	Action         string    `gorm:"column:action"`
	Method         string    `gorm:"column:method"`
	Path           string    `gorm:"column:path"`
	RequestSummary string    `gorm:"column:request_summary"`
	Success        int8      `gorm:"column:success"`
	DurationMs     int       `gorm:"column:duration_ms"`
	IP             string    `gorm:"column:ip"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (operationLogRow) TableName() string { return "sys_operation_log" }

func OperationLog(db *gorm.DB, log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		if method != "POST" && method != "PUT" && method != "PATCH" && method != "DELETE" {
			c.Next()
			return
		}

		start := time.Now()
		c.Next()

		principal, ok := auth.GetPrincipal(c)
		if !ok {
			return
		}

		success := int8(1)
		if c.Writer.Status() >= 400 {
			success = 0
		}
		row := operationLogRow{
			TenantID:       principal.TenantID,
			UserID:         principal.UserID,
			Username:       principal.Username,
			Module:         moduleFromPath(c.Request.URL.Path),
			Action:         actionFromMethod(method),
			Method:         method,
			Path:           c.Request.URL.Path,
			RequestSummary: method + " " + c.Request.URL.Path,
			Success:        success,
			DurationMs:     int(time.Since(start).Milliseconds()),
			IP:             c.ClientIP(),
			CreatedAt:      time.Now(),
		}
		if err := db.WithContext(c.Request.Context()).Create(&row).Error; err != nil && log != nil {
			log.Error("write operation log failed", zap.Error(err))
		}
	}
}

func moduleFromPath(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	// /api/v1/admin/<module>/...
	if len(parts) >= 4 {
		return parts[3]
	}
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

func actionFromMethod(method string) string {
	switch method {
	case "POST":
		return "create"
	case "PUT", "PATCH":
		return "update"
	case "DELETE":
		return "delete"
	default:
		return strings.ToLower(method)
	}
}
