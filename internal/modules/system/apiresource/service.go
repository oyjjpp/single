package apiresource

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

type Service struct {
	repo       *Repository
	permission *permission.Service
}

func NewService(repo *Repository, permissionService *permission.Service) *Service {
	return &Service{repo: repo, permission: permissionService}
}

func (s *Service) List(ctx context.Context, principal auth.Principal, query ListQuery) (*response.PageResult[Item], error) {
	query.Page, query.PageSize = response.NormalizePage(query.Page, query.PageSize)
	rows, total, err := s.repo.List(ctx, principal.TenantID, query)
	if err != nil {
		return nil, err
	}
	list := make([]Item, 0, len(rows))
	for _, row := range rows {
		list = append(list, toItem(row))
	}
	return &response.PageResult[Item]{List: list, Total: total, Page: query.Page, PageSize: query.PageSize}, nil
}

func (s *Service) Create(ctx context.Context, principal auth.Principal, req SaveRequest) (*Item, error) {
	row, err := normalizeSave(principal.TenantID, req)
	if err != nil {
		return nil, err
	}
	if _, findErr := s.repo.FindByMethodPath(ctx, principal.TenantID, row.HTTPMethod, row.APIPath); findErr == nil {
		return nil, apperrors.Conflict("相同方法和路径的接口已存在")
	} else if !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return nil, findErr
	}
	if err := s.repo.Create(ctx, row); err != nil {
		return nil, err
	}
	_ = s.permission.InvalidateTenant(ctx, principal.TenantID)
	item := toItem(*row)
	return &item, nil
}

func (s *Service) Update(ctx context.Context, principal auth.Principal, id uint64, req SaveRequest) (*Item, error) {
	existing, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		return nil, wrapNotFound(err)
	}
	row, err := normalizeSave(principal.TenantID, req)
	if err != nil {
		return nil, err
	}
	if found, findErr := s.repo.FindByMethodPath(ctx, principal.TenantID, row.HTTPMethod, row.APIPath); findErr == nil && found.ID != id {
		return nil, apperrors.Conflict("相同方法和路径的接口已存在")
	} else if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return nil, findErr
	}
	existing.APIName = row.APIName
	existing.APIPath = row.APIPath
	existing.HTTPMethod = row.HTTPMethod
	existing.Permission = row.Permission
	existing.Status = row.Status
	existing.Description = row.Description
	if err := s.repo.Save(ctx, existing); err != nil {
		return nil, err
	}
	_ = s.permission.InvalidateTenant(ctx, principal.TenantID)
	item := toItem(*existing)
	return &item, nil
}

func (s *Service) Delete(ctx context.Context, principal auth.Principal, id uint64) error {
	if _, err := s.repo.FindByID(ctx, principal.TenantID, id); err != nil {
		return wrapNotFound(err)
	}
	if err := s.repo.Delete(ctx, principal.TenantID, id); err != nil {
		return err
	}
	return s.permission.InvalidateTenant(ctx, principal.TenantID)
}

func normalizeSave(tenantID uint64, req SaveRequest) (*Resource, error) {
	name := strings.TrimSpace(req.APIName)
	path := permission.NormalizeAPIPath(strings.TrimSpace(req.APIPath))
	method := strings.ToUpper(strings.TrimSpace(req.HTTPMethod))
	perm := strings.TrimSpace(req.Permission)
	if name == "" || path == "" || method == "" || perm == "" {
		return nil, apperrors.BadRequest("接口名称、路径、方法和权限编码不能为空")
	}
	switch method {
	case "GET", "POST", "PUT", "PATCH", "DELETE":
	default:
		return nil, apperrors.BadRequest("HTTP 方法不正确")
	}
	status := constants.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	return &Resource{
		TenantID:    tenantID,
		APIName:     name,
		APIPath:     path,
		HTTPMethod:  method,
		Permission:  perm,
		Status:      status,
		Description: strings.TrimSpace(req.Description),
	}, nil
}

func toItem(row Resource) Item {
	return Item{
		ID:          row.ID,
		APIName:     row.APIName,
		APIPath:     row.APIPath,
		HTTPMethod:  row.HTTPMethod,
		Permission:  row.Permission,
		Status:      row.Status,
		Description: row.Description,
		CreatedAt:   row.CreatedAt.Format(time.DateTime),
	}
}

func wrapNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperrors.NotFound("接口不存在")
	}
	return err
}
