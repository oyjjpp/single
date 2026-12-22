package permission

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	"admin-system/internal/platform/cache"
	apperrors "admin-system/internal/shared/errors"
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

type deptRow struct {
	ID       uint64
	ParentID uint64
}

type roleScopeRow struct {
	RoleID    uint64
	ScopeType string
}

func (s *Service) ResolveDataScope(ctx context.Context, principal auth.Principal) (DataScope, error) {
	if principal.IsSuper {
		return DataScope{TenantID: principal.TenantID, UserID: principal.UserID, Type: ScopeAll}, nil
	}

	var rows []roleScopeRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT r.id AS role_id, COALESCE(ds.scope_type, '') AS scope_type
		FROM sys_user_role ur
		JOIN sys_role r ON r.id = ur.role_id AND r.tenant_id = ur.tenant_id AND r.status = 1
		LEFT JOIN sys_role_data_scope ds ON ds.role_id = r.id AND ds.tenant_id = ur.tenant_id
		WHERE ur.tenant_id = ? AND ur.user_id = ?
	`, principal.TenantID, principal.UserID).Scan(&rows).Error; err != nil {
		return DataScope{}, err
	}

	var customRows []struct {
		RoleID uint64
		DeptID uint64
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT role_id, dept_id
		FROM sys_role_data_scope_dept
		WHERE tenant_id = ? AND role_id IN (
			SELECT role_id FROM sys_user_role WHERE tenant_id = ? AND user_id = ?
		)
	`, principal.TenantID, principal.TenantID, principal.UserID).Scan(&customRows).Error; err != nil {
		return DataScope{}, err
	}
	customByRole := map[uint64][]uint64{}
	for _, row := range customRows {
		customByRole[row.RoleID] = append(customByRole[row.RoleID], row.DeptID)
	}

	var depts []deptRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT id, parent_id FROM sys_department
		WHERE tenant_id = ? AND deleted_at IS NULL AND status = 1
	`, principal.TenantID).Scan(&depts).Error; err != nil {
		return DataScope{}, err
	}
	children := map[uint64][]uint64{}
	for _, dept := range depts {
		children[dept.ParentID] = append(children[dept.ParentID], dept.ID)
	}

	roles := make([]RoleScope, 0, len(rows))
	for _, row := range rows {
		roles = append(roles, RoleScope{Type: row.ScopeType, DeptIDs: customByRole[row.RoleID]})
	}
	return MergeRoleScopes(principal.TenantID, principal.UserID, principal.DeptID, roles, children), nil
}

type apiResourceRow struct {
	ID     uint64
	Status int8
}

// CheckAPIAccess enforces sys_role_api when a registered resource matches the request.
// Unregistered paths fall through to route-level permission checks.
func (s *Service) CheckAPIAccess(ctx context.Context, principal auth.Principal, method, path string) error {
	normalized := NormalizeAPIPath(path)
	var resource apiResourceRow
	err := s.db.WithContext(ctx).
		Table("sys_api_resource").
		Select("id, status").
		Where("tenant_id = ? AND http_method = ? AND api_path = ?", principal.TenantID, method, normalized).
		Take(&resource).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	if resource.Status != 1 {
		return apperrors.Forbidden("接口已停用")
	}
	if principal.IsSuper {
		return nil
	}

	var count int64
	if err := s.db.WithContext(ctx).Raw(`
		SELECT COUNT(1)
		FROM sys_user_role ur
		JOIN sys_role r ON r.id = ur.role_id AND r.tenant_id = ur.tenant_id AND r.status = 1
		JOIN sys_role_api ra ON ra.role_id = r.id AND ra.tenant_id = ur.tenant_id
		WHERE ur.tenant_id = ? AND ur.user_id = ? AND ra.api_id = ?
	`, principal.TenantID, principal.UserID, resource.ID).Scan(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return apperrors.ErrForbidden
	}
	return nil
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
