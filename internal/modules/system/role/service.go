package role

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	"admin-system/internal/platform/permission"
	"admin-system/internal/shared/constants"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

const superAdminCode = "super_admin"

type Service struct {
	repo       *Repository
	permission *permission.Service
}

func NewService(repo *Repository, permissionService *permission.Service) *Service {
	return &Service{repo: repo, permission: permissionService}
}

func (s *Service) List(ctx context.Context, principal auth.Principal, query ListQuery) (*response.PageResult[Item], error) {
	query.Page, query.PageSize = response.NormalizePage(query.Page, query.PageSize)
	roles, total, err := s.repo.List(ctx, principal.TenantID, query)
	if err != nil {
		return nil, err
	}
	list := make([]Item, 0, len(roles))
	for _, item := range roles {
		list = append(list, toItem(item))
	}
	return &response.PageResult[Item]{List: list, Total: total, Page: query.Page, PageSize: query.PageSize}, nil
}

func (s *Service) Create(ctx context.Context, principal auth.Principal, req SaveRequest) (*Item, error) {
	if err := validateSave(req); err != nil {
		return nil, err
	}
	if _, err := s.repo.FindByCode(ctx, principal.TenantID, req.RoleCode); err == nil {
		return nil, apperrors.Conflict("角色编码已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	status := constants.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	role := &Role{
		TenantID:    principal.TenantID,
		RoleName:    strings.TrimSpace(req.RoleName),
		RoleCode:    strings.TrimSpace(req.RoleCode),
		Description: req.Description,
		Status:      status,
		Sort:        req.Sort,
	}
	if err := s.repo.Create(ctx, role); err != nil {
		return nil, err
	}
	if err := s.repo.SaveDataScope(ctx, principal.TenantID, role.ID, permission.ScopeSelf, nil); err != nil {
		return nil, err
	}
	item := toItem(*role)
	return &item, nil
}

func (s *Service) Update(ctx context.Context, principal auth.Principal, id uint64, req SaveRequest) (*Item, error) {
	role, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		return nil, wrapNotFound(err, "角色不存在")
	}
	if err := validateSave(req); err != nil {
		return nil, err
	}
	if role.RoleCode == superAdminCode && req.RoleCode != superAdminCode {
		return nil, apperrors.BadRequest("不能修改超级管理员角色编码")
	}
	if existing, findErr := s.repo.FindByCode(ctx, principal.TenantID, req.RoleCode); findErr == nil && existing.ID != id {
		return nil, apperrors.Conflict("角色编码已存在")
	} else if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return nil, findErr
	}

	role.RoleName = strings.TrimSpace(req.RoleName)
	role.RoleCode = strings.TrimSpace(req.RoleCode)
	role.Description = req.Description
	role.Sort = req.Sort
	if req.Status != nil {
		role.Status = *req.Status
	}
	if err := s.repo.Save(ctx, role); err != nil {
		return nil, err
	}
	_ = s.permission.InvalidateTenant(ctx, principal.TenantID)
	item := toItem(*role)
	return &item, nil
}

func (s *Service) Delete(ctx context.Context, principal auth.Principal, id uint64) error {
	role, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		return wrapNotFound(err, "角色不存在")
	}
	if role.RoleCode == superAdminCode {
		return apperrors.Forbidden("不能删除超级管理员角色")
	}
	count, err := s.repo.CountUsers(ctx, principal.TenantID, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return apperrors.Conflict("角色已分配给用户，不能删除")
	}
	if err := s.repo.DeleteMenus(ctx, principal.TenantID, id); err != nil {
		return err
	}
	if err := s.repo.ReplaceAPIs(ctx, principal.TenantID, id, nil); err != nil {
		return err
	}
	if err := s.repo.DeleteDataScope(ctx, principal.TenantID, id); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, principal.TenantID, id); err != nil {
		return err
	}
	return s.permission.InvalidateTenant(ctx, principal.TenantID)
}

func (s *Service) Resources(ctx context.Context, principal auth.Principal, id uint64) (*ResourceResult, error) {
	if _, err := s.repo.FindByID(ctx, principal.TenantID, id); err != nil {
		return nil, wrapNotFound(err, "角色不存在")
	}
	menuIDs, err := s.repo.ListMenuIDs(ctx, principal.TenantID, id)
	if err != nil {
		return nil, err
	}
	if menuIDs == nil {
		menuIDs = []uint64{}
	}
	return &ResourceResult{MenuIDs: menuIDs}, nil
}

func (s *Service) Assign(ctx context.Context, principal auth.Principal, id uint64, menuIDs []uint64) error {
	role, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		return wrapNotFound(err, "角色不存在")
	}
	if role.RoleCode == superAdminCode && !principal.IsSuper {
		return apperrors.Forbidden("不能修改超级管理员角色授权")
	}
	ids := uniqueIDs(menuIDs)
	count, err := s.repo.CountMenus(ctx, principal.TenantID, ids)
	if err != nil {
		return err
	}
	if int(count) != len(ids) {
		return apperrors.BadRequest("存在无效菜单")
	}
	if err := s.repo.ReplaceMenus(ctx, principal.TenantID, id, ids); err != nil {
		return err
	}
	return s.permission.InvalidateTenant(ctx, principal.TenantID)
}

func (s *Service) GetDataScope(ctx context.Context, principal auth.Principal, id uint64) (*DataScopeResult, error) {
	if _, err := s.repo.FindByID(ctx, principal.TenantID, id); err != nil {
		return nil, wrapNotFound(err, "角色不存在")
	}
	scopeType, deptIDs, err := s.repo.GetDataScope(ctx, principal.TenantID, id)
	if err != nil {
		return nil, err
	}
	return &DataScopeResult{ScopeType: scopeType, DeptIDs: deptIDs}, nil
}

func (s *Service) SaveDataScope(ctx context.Context, principal auth.Principal, id uint64, req DataScopeRequest) error {
	role, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		return wrapNotFound(err, "角色不存在")
	}
	if role.RoleCode == superAdminCode && !principal.IsSuper {
		return apperrors.Forbidden("不能修改超级管理员的数据权限")
	}
	switch req.ScopeType {
	case permission.ScopeAll, permission.ScopeDept, permission.ScopeDeptChild, permission.ScopeSelf, permission.ScopeCustom:
	default:
		return apperrors.BadRequest("数据权限类型不正确")
	}
	deptIDs := uniqueIDs(req.DeptIDs)
	if req.ScopeType == permission.ScopeCustom {
		count, countErr := s.repo.CountDepts(ctx, principal.TenantID, deptIDs)
		if countErr != nil {
			return countErr
		}
		if int(count) != len(deptIDs) || len(deptIDs) == 0 {
			return apperrors.BadRequest("请选择有效部门")
		}
	}
	if err := s.repo.SaveDataScope(ctx, principal.TenantID, id, req.ScopeType, deptIDs); err != nil {
		return err
	}
	return s.permission.InvalidateTenant(ctx, principal.TenantID)
}

func (s *Service) APIs(ctx context.Context, principal auth.Principal, id uint64) (*APIAssignResult, error) {
	if _, err := s.repo.FindByID(ctx, principal.TenantID, id); err != nil {
		return nil, wrapNotFound(err, "角色不存在")
	}
	ids, err := s.repo.ListAPIIDs(ctx, principal.TenantID, id)
	if err != nil {
		return nil, err
	}
	return &APIAssignResult{APIIDs: ids}, nil
}

func (s *Service) AssignAPIs(ctx context.Context, principal auth.Principal, id uint64, apiIDs []uint64) error {
	role, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		return wrapNotFound(err, "角色不存在")
	}
	if role.RoleCode == superAdminCode && !principal.IsSuper {
		return apperrors.Forbidden("不能修改超级管理员的 API 授权")
	}
	ids := uniqueIDs(apiIDs)
	count, err := s.repo.CountAPIs(ctx, principal.TenantID, ids)
	if err != nil {
		return err
	}
	if int(count) != len(ids) {
		return apperrors.BadRequest("存在无效 API")
	}
	if err := s.repo.ReplaceAPIs(ctx, principal.TenantID, id, ids); err != nil {
		return err
	}
	return s.permission.InvalidateTenant(ctx, principal.TenantID)
}

func validateSave(req SaveRequest) error {
	if strings.TrimSpace(req.RoleName) == "" {
		return apperrors.BadRequest("角色名称不能为空")
	}
	if strings.TrimSpace(req.RoleCode) == "" {
		return apperrors.BadRequest("角色编码不能为空")
	}
	return nil
}

func toItem(role Role) Item {
	return Item{
		ID:          role.ID,
		RoleName:    role.RoleName,
		RoleCode:    role.RoleCode,
		Description: role.Description,
		Status:      role.Status,
		Sort:        role.Sort,
		CreatedAt:   role.CreatedAt.Format(time.DateTime),
	}
}

func uniqueIDs(ids []uint64) []uint64 {
	seen := make(map[uint64]struct{}, len(ids))
	result := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func wrapNotFound(err error, message string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperrors.NotFound(message)
	}
	return err
}
