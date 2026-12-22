package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"

	"admin-system/internal/platform/auth"
	"admin-system/internal/platform/permission"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

func RequireAPI(permissionService *permission.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := auth.GetPrincipal(c)
		if !ok {
			response.Abort(c, apperrors.ErrUnauthorized)
			return
		}

		err := permissionService.CheckAPIAccess(c.Request.Context(), principal, c.Request.Method, c.Request.URL.Path)
		if err == nil {
			c.Next()
			return
		}
		var appErr *apperrors.AppError
		if errors.As(err, &appErr) {
			response.Abort(c, appErr)
			return
		}
		response.Abort(c, apperrors.ErrInternal)
	}
}
