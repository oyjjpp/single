package openapi

import (
	"github.com/gin-gonic/gin"

	"admin-system/internal/shared/response"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Document(c *gin.Context) {
	response.OK(c, Document())
}
