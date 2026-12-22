package permission

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	"admin-system/internal/platform/cache"
)

const permissionCacheTTL = 10 * time.Minute

// Service is the single source of permission decisions.
type Service struct {
	db    *gorm.DB
	cache *cache.Client
}

func NewService(db *gorm.DB, cacheClient *cache.Client) *Service {
	return &Service{db: db, cache: cacheClient}
}

func (s *Service) HasPermission(ctx context.Context, principal auth.Principal, code string) (bool, error) {
	if principal.IsSuper {
		return true, nil
	}
	codes, err := s.ListPermissions(ctx, principal)
	if err != nil {
		return false, err
	}
	return slices.Contains(codes, code), nil
}

func (s *Service) ListPermissions(ctx context.Context, principal auth.Principal) ([]string, error) {
	if principal.IsSuper {
		var codes []string
		err := s.db.WithContext(ctx).
			Table("sys_menu").
			Where("tenant_id = ? AND status = 1 AND permission <> ''", principal.TenantID).
			Distinct("permission").
			Pluck("permission", &codes).Error
		return codes, err
	}

	cacheKey := cache.PermissionKey(principal.TenantID, principal.UserID)
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
		var codes []string
		if json.Unmarshal([]byte(cached), &codes) == nil {
			return codes, nil
		}
	}

	var codes []string
	err := s.db.WithContext(ctx).Raw(`
		SELECT DISTINCT m.permission
		FROM sys_user_role ur
		JOIN sys_role r ON r.id = ur.role_id AND r.tenant_id = ur.tenant_id AND r.status = 1
		JOIN sys_role_menu rm ON rm.role_id = r.id AND rm.tenant_id = ur.tenant_id
		JOIN sys_menu m ON m.id = rm.menu_id AND m.tenant_id = ur.tenant_id
		WHERE ur.tenant_id = ? AND ur.user_id = ? AND m.status = 1 AND m.permission <> ''
	`, principal.TenantID, principal.UserID).Scan(&codes).Error
	if err != nil {
		return nil, err
	}

	if payload, marshalErr := json.Marshal(codes); marshalErr == nil {
		_ = s.cache.Set(ctx, cacheKey, string(payload), permissionCacheTTL)
	}
	return codes, nil
}

func (s *Service) InvalidateUser(ctx context.Context, tenantID, userID uint64) error {
	return s.cache.Del(ctx,
		cache.PermissionKey(tenantID, userID),
		cache.MenusKey(tenantID, userID),
		cache.RolesKey(tenantID, userID),
	)
}

func (s *Service) InvalidateTenant(ctx context.Context, tenantID uint64) error {
	prefixes := []string{
		fmt.Sprintf("admin:permission:%d:", tenantID),
		fmt.Sprintf("admin:menus:%d:", tenantID),
		fmt.Sprintf("admin:roles:%d:", tenantID),
	}
	for _, prefix := range prefixes {
		if err := s.cache.DeleteByPrefix(ctx, prefix); err != nil {
			return err
		}
	}
	return nil
}
