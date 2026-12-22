package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	"admin-system/internal/platform/cache"
	"admin-system/internal/platform/permission"
	"admin-system/internal/platform/tenant"
	"admin-system/internal/shared/constants"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

type userStatus struct {
	ID       uint64
	TenantID uint64
	DeptID   uint64
	Username string
	Status   int8
	IsSuper  int8
}

func Authenticate(tokens *auth.TokenManager, cacheClient *cache.Client, db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			response.Abort(c, apperrors.ErrUnauthorized)
			return
		}

		claims, err := tokens.Parse(strings.TrimPrefix(header, "Bearer "))
		if err != nil || claims.TokenType != auth.TokenTypeAccess {
			response.Abort(c, apperrors.ErrUnauthorized)
			return
		}

		sessionKey := cache.SessionKey(claims.TenantID, claims.UserID, claims.SessionID)
		if _, err := cacheClient.Get(c.Request.Context(), sessionKey); err != nil {
			response.Abort(c, apperrors.ErrUnauthorized)
			return
		}

		var user userStatus
		if err := db.WithContext(c.Request.Context()).
			Table("sys_admin_user").
			Select("id, tenant_id, dept_id, username, status, is_super").
			Where("id = ? AND tenant_id = ? AND deleted_at IS NULL", claims.UserID, claims.TenantID).
			Take(&user).Error; err != nil {
			response.Abort(c, apperrors.ErrUnauthorized)
			return
		}
		if user.Status != constants.StatusEnabled {
			response.Abort(c, apperrors.Unauthorized("账号已禁用"))
			return
		}

		var tenantStatus struct {
			Status   int8
			ExpireAt *time.Time
		}
		if err := db.WithContext(c.Request.Context()).
			Table("sys_tenant").
			Select("status, expire_at").
			Where("id = ?", user.TenantID).
			Take(&tenantStatus).Error; err != nil {
			response.Abort(c, apperrors.ErrUnauthorized)
			return
		}
		if tenantStatus.Status != constants.StatusEnabled {
			response.Abort(c, apperrors.Unauthorized("租户已禁用"))
			return
		}
		if tenantStatus.ExpireAt != nil && tenantStatus.ExpireAt.Before(time.Now()) {
			response.Abort(c, apperrors.Unauthorized("租户已过期"))
			return
		}

		principal := auth.Principal{
			UserID:    user.ID,
			TenantID:  user.TenantID,
			Username:  user.Username,
			SessionID: claims.SessionID,
			IsSuper:   user.IsSuper == 1,
			DeptID:    user.DeptID,
		}
		auth.SetPrincipal(c, principal)
		c.Request = c.Request.WithContext(tenant.WithInfo(c.Request.Context(), tenant.FromPrincipal(principal)))
		c.Next()
	}
}

func RequirePermission(permissionService *permission.Service, code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := auth.GetPrincipal(c)
		if !ok {
			response.Abort(c, apperrors.ErrUnauthorized)
			return
		}

		allowed, err := permissionService.HasPermission(c.Request.Context(), principal, code)
		if err != nil {
			// Fail closed: permission service errors must not grant access.
			response.Abort(c, apperrors.ErrInternal)
			return
		}
		if !allowed {
			response.Abort(c, apperrors.ErrForbidden)
			return
		}
		c.Next()
	}
}
