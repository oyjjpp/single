package job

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
	}
	if raw := c.Query("status"); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil {
			status := int8(value)
			query.Status = &status
		}
	}
	result, err := h.service.List(c.Request.Context(), principal, query)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Handlers(c *gin.Context) {
	response.OK(c, KnownHandlers())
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

func (h *Handler) UpdateStatus(c *gin.Context) {
	principal, id, ok := principalAndID(c)
	if !ok {
		return
	}
	var req StatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, apperrors.ErrBadRequest)
		return
	}
	item, err := h.service.UpdateStatus(c.Request.Context(), principal, id, req.Status)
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

func (h *Handler) Run(c *gin.Context) {
	principal, id, ok := principalAndID(c)
	if !ok {
		return
	}
	item, err := h.service.RunNow(c.Request.Context(), principal, id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

func (h *Handler) Logs(c *gin.Context) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return
	}
	query := LogQuery{
		Page:     utils.QueryInt(c, "page", 1),
		PageSize: utils.QueryInt(c, "pageSize", 10),
		JobID:    uint64(utils.QueryInt(c, "jobId", 0)),
	}
	if raw := c.Query("status"); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil {
			status := int8(value)
			query.Status = &status
		}
	}
	result, err := h.service.ListLogs(c.Request.Context(), principal, query)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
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
