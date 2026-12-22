package department

import (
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

func (h *Handler) Options(c *gin.Context) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return
	}
	items, err := h.service.Options(c.Request.Context(), principal)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

func (h *Handler) Tree(c *gin.Context) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return
	}
	items, err := h.service.Tree(c.Request.Context(), principal)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

func (h *Handler) Create(c *gin.Context) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return
	}
	var req SaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, apperrors.ErrBadRequest)
		return
	}
	item, err := h.service.Create(c.Request.Context(), principal, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

func (h *Handler) Update(c *gin.Context) {
	principal, id, ok := principalAndID(c)
	if !ok {
		return
	}
	var req SaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, apperrors.ErrBadRequest)
		return
	}
	item, err := h.service.Update(c.Request.Context(), principal, id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

func (h *Handler) Delete(c *gin.Context) {
	principal, id, ok := principalAndID(c)
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), principal, id); err != nil {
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
