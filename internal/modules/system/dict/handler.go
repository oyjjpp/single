package dict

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

func (h *Handler) ListTypes(c *gin.Context) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return
	}
	query := TypeListQuery{
		Page:     utils.QueryInt(c, "page", 1),
		PageSize: utils.QueryInt(c, "pageSize", 10),
		Keyword:  c.Query("keyword"),
	}
	if raw := c.Query("status"); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil {
			status := int8(value)
			query.Status = &status
		}
	}
	result, err := h.service.ListTypes(c.Request.Context(), principal, query)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) CreateType(c *gin.Context) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return
	}
	var req TypeSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, apperrors.ErrBadRequest)
		return
	}
	item, err := h.service.CreateType(c.Request.Context(), principal, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

func (h *Handler) UpdateType(c *gin.Context) {
	principal, id, ok := principalAndID(c)
	if !ok {
		return
	}
	var req TypeSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, apperrors.ErrBadRequest)
		return
	}
	item, err := h.service.UpdateType(c.Request.Context(), principal, id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

func (h *Handler) DeleteType(c *gin.Context) {
	principal, id, ok := principalAndID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteType(c.Request.Context(), principal, id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{})
}

func (h *Handler) ListData(c *gin.Context) {
	principal, id, ok := principalAndID(c)
	if !ok {
		return
	}
	items, err := h.service.ListData(c.Request.Context(), principal, id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

func (h *Handler) Options(c *gin.Context) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return
	}
	items, err := h.service.Options(c.Request.Context(), principal, c.Query("type"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

func (h *Handler) CreateData(c *gin.Context) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return
	}
	var req DataSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, apperrors.ErrBadRequest)
		return
	}
	item, err := h.service.CreateData(c.Request.Context(), principal, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

func (h *Handler) UpdateData(c *gin.Context) {
	principal, id, ok := principalAndID(c)
	if !ok {
		return
	}
	var req DataSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, apperrors.ErrBadRequest)
		return
	}
	item, err := h.service.UpdateData(c.Request.Context(), principal, id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

func (h *Handler) DeleteData(c *gin.Context) {
	principal, id, ok := principalAndID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteData(c.Request.Context(), principal, id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{})
}

func principalAndID(c *gin.Context) (auth.Principal, uint64, bool) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return auth.Principal{}, 0, false
	}
	id, err := utils.ParseID(c)
	if err != nil {
		response.Fail(c, err)
		return auth.Principal{}, 0, false
	}
	return principal, id, true
}
