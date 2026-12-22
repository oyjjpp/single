package department

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) List(c *gin.Context) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return
	}

	var rows []Department
	if err := h.db.WithContext(c.Request.Context()).
		Where("tenant_id = ? AND status = 1 AND deleted_at IS NULL", principal.TenantID).
		Order("sort ASC, id ASC").
		Find(&rows).Error; err != nil {
		response.Fail(c, err)
		return
	}

	items := make([]Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, Item{ID: row.ID, ParentID: row.ParentID, DeptName: row.DeptName})
	}
	response.OK(c, items)
}
