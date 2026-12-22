package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "admin-system/internal/shared/errors"
)

// Body is the unified API response envelope.
type Body struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Body{Code: 0, Message: "ok", Data: data})
}

func Fail(c *gin.Context, err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.HTTPStatus, Body{Code: appErr.Code, Message: appErr.Message})
		return
	}
	c.JSON(http.StatusInternalServerError, Body{
		Code:    apperrors.ErrInternal.Code,
		Message: apperrors.ErrInternal.Message,
	})
}

func Abort(c *gin.Context, err error) {
	Fail(c, err)
	c.Abort()
}
