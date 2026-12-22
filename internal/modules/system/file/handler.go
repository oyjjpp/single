package file

import (
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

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
	result, err := h.service.List(c.Request.Context(), principal, ListQuery{
		Page:     utils.QueryInt(c, "page", 1),
		PageSize: utils.QueryInt(c, "pageSize", 10),
		Keyword:  c.Query("keyword"),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) Upload(c *gin.Context) {
	h.upload(c, false)
}

func (h *Handler) UploadAvatar(c *gin.Context) {
	h.upload(c, true)
}

func (h *Handler) upload(c *gin.Context, imageOnly bool) {
	principal, ok := auth.GetPrincipal(c)
	if !ok {
		response.Fail(c, apperrors.ErrUnauthorized)
		return
	}
	header, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, apperrors.BadRequest("请选择文件"))
		return
	}
	src, err := header.Open()
	if err != nil {
		response.Fail(c, apperrors.ErrBadRequest)
		return
	}
	defer src.Close()

	var item *Item
	if imageOnly {
		item, err = h.service.UploadImage(c.Request.Context(), principal, header.Filename, header.Header.Get("Content-Type"), src, header.Size)
	} else {
		item, err = h.service.Upload(c.Request.Context(), principal, header.Filename, header.Header.Get("Content-Type"), src, header.Size)
	}
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

func (h *Handler) Download(c *gin.Context) {
	h.writeFile(c, false)
}

func (h *Handler) Content(c *gin.Context) {
	h.writeFile(c, true)
}

func (h *Handler) writeFile(c *gin.Context, inline bool) {
	principal, id, ok := principalAndID(c)
	if !ok {
		return
	}
	row, data, err := h.service.Open(c.Request.Context(), principal, id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if inline && !isImageFile(row) {
		response.Fail(c, apperrors.Forbidden("仅支持预览图片文件"))
		return
	}
	disposition := "attachment"
	if inline {
		disposition = "inline"
	}
	c.Header("Content-Disposition", fmt.Sprintf("%s; filename*=UTF-8''%s", disposition, url.PathEscape(row.OriginalName)))
	c.Data(http.StatusOK, row.ContentType, data)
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

func isImageFile(row *File) bool {
	switch strings.ToLower(row.ContentType) {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		return true
	}
	return isImageExt(strings.ToLower(filepath.Ext(row.OriginalName)))
}
