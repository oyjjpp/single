package operation_log

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"admin-system/internal/platform/auth"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
	"admin-system/internal/shared/utils"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return
	}
	query := ListQuery{
		Page:     utils.QueryInt(c, "page", 1),
		PageSize: utils.QueryInt(c, "pageSize", 10),
		Keyword:  c.Query("keyword"),
		Module:   c.Query("module"),
	}
	if raw := c.Query("success"); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil {
			success := int8(value)
			query.Success = &success
		}
	}
	result, err := h.service.List(c.Request.Context(), principal, query)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}
