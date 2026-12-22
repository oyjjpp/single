package department

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	"admin-system/internal/platform/permission"
	"admin-system/internal/shared/constants"
	apperrors "admin-system/internal/shared/errors"
)

type Service struct {
	repo       *Repository
	permission *permission.Service
}

func NewService(repo *Repository, permissionService *permission.Service) *Service {
	return &Service{repo: repo, permission: permissionService}
}

func (s *Service) Tree(ctx context.Context, principal auth.Principal) ([]Item, error) {
	rows, err := s.repo.List(ctx, principal.TenantID)
	if err != nil {
		return nil, err
	}
	return buildTree(rows, 0), nil
}

func (s *Service) Options(ctx context.Context, principal auth.Principal) ([]Item, error) {
	scope, err := s.permission.ResolveDataScope(ctx, principal)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.List(ctx, principal.TenantID)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(rows))
	for _, row := range rows {
		if row.Status != constants.StatusEnabled {
			continue
		}
		if scope.Type != permission.ScopeAll && !scope.Allows(row.ID, 0) && !(scope.IncludeSelf && row.ID == principal.DeptID) {
			continue
		}
		items = append(items, toItem(row))
	}
	return items, nil
}

func (s *Service) Create(ctx context.Context, principal auth.Principal, req SaveRequest) (*Item, error) {
	if err := s.validate(ctx, principal.TenantID, 0, req); err != nil {
		return nil, err
	}
	row := fromRequest(principal.TenantID, req)
	if err := s.repo.Create(ctx, row); err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (s *Service) Update(ctx context.Context, principal auth.Principal, id uint64, req SaveRequest) (*Item, error) {
	row, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		return nil, wrapNotFound(err)
	}
	if err := s.validate(ctx, principal.TenantID, id, req); err != nil {
		return nil, err
	}
	updated := fromRequest(principal.TenantID, req)
	row.ParentID = updated.ParentID
	row.DeptName = updated.DeptName
	row.LeaderUserID = updated.LeaderUserID
	row.Sort = updated.Sort
	row.Status = updated.Status
	if err := s.repo.Save(ctx, row); err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (s *Service) Delete(ctx context.Context, principal auth.Principal, id uint64) error {
	if _, err := s.repo.FindByID(ctx, principal.TenantID, id); err != nil {
		return wrapNotFound(err)
	}
	children, err := s.repo.CountChildren(ctx, principal.TenantID, id)
	if err != nil {
		return err
	}
	if children > 0 {
		return apperrors.Conflict("请先删除下级部门")
	}
	users, err := s.repo.CountUsers(ctx, principal.TenantID, id)
	if err != nil {
		return err
	}
	if users > 0 {
		return apperrors.Conflict("部门下仍有用户，不能删除")
	}
	return s.repo.Delete(ctx, principal.TenantID, id)
}

func (s *Service) validate(ctx context.Context, tenantID, currentID uint64, req SaveRequest) error {
	if strings.TrimSpace(req.DeptName) == "" {
		return apperrors.BadRequest("部门名称不能为空")
	}
	if req.ParentID == 0 {
		return nil
	}
	if req.ParentID == currentID {
		return apperrors.BadRequest("上级部门不能是自己")
	}
	if _, err := s.repo.FindByID(ctx, tenantID, req.ParentID); err != nil {
		return wrapNotFound(err)
	}
	if currentID == 0 {
		return nil
	}
	rows, err := s.repo.List(ctx, tenantID)
	if err != nil {
		return err
	}
	children := map[uint64][]uint64{}
	for _, row := range rows {
		children[row.ParentID] = append(children[row.ParentID], row.ID)
	}
	for _, id := range permission.DescendantIDs(currentID, children) {
		if id == req.ParentID {
			return apperrors.BadRequest("上级部门不能是自己的下级")
		}
	}
	return nil
}

func fromRequest(tenantID uint64, req SaveRequest) *Department {
	status := constants.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	return &Department{
		TenantID:     tenantID,
		ParentID:     req.ParentID,
		DeptName:     strings.TrimSpace(req.DeptName),
		LeaderUserID: req.LeaderUserID,
		Sort:         req.Sort,
		Status:       status,
	}
}

func toItem(row Department) Item {
	return Item{
		ID:           row.ID,
		ParentID:     row.ParentID,
		DeptName:     row.DeptName,
		LeaderUserID: row.LeaderUserID,
		Sort:         row.Sort,
		Status:       row.Status,
	}
}

func buildTree(rows []Department, parentID uint64) []Item {
	items := make([]Item, 0)
	for _, row := range rows {
		if row.ParentID != parentID {
			continue
		}
		item := toItem(row)
		item.Children = buildTree(rows, row.ID)
		items = append(items, item)
	}
	return items
}

func wrapNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperrors.NotFound("部门不存在")
	}
	return err
}
