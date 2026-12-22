package monitor

import (
	"github.com/gin-gonic/gin"

	"admin-system/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Snapshot(c *gin.Context) {
	response.OK(c, h.service.Snapshot(c.Request.Context()))
}
