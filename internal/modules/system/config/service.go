package config

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

const defaultSiteName = "管理后台"

type SiteConfig struct {
	SiteName string `json:"siteName"`
}

func (s *Service) SiteConfig(ctx context.Context, tenantID uint64) (*SiteConfig, error) {
	name := defaultSiteName
	row, err := s.repo.FindByKey(ctx, tenantID, "site.name")
	if err == nil && strings.TrimSpace(row.ConfigValue) != "" {
		name = strings.TrimSpace(row.ConfigValue)
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &SiteConfig{SiteName: name}, nil
}

func (s *Service) PublicSiteConfig(ctx context.Context, tenantCode string) (*SiteConfig, error) {
	code := strings.TrimSpace(tenantCode)
	if code == "" {
		code = "default"
	}
	tenantID, err := s.repo.FindTenantIDByCode(ctx, code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &SiteConfig{SiteName: defaultSiteName}, nil
		}
		return nil, err
	}
	return s.SiteConfig(ctx, tenantID)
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
	if _, findErr := s.repo.FindByKey(ctx, principal.TenantID, row.ConfigKey); findErr == nil {
		return nil, apperrors.Conflict("参数键已存在")
	} else if !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return nil, findErr
	}
	if err := s.repo.Create(ctx, row); err != nil {
		return nil, err
	}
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
	if found, findErr := s.repo.FindByKey(ctx, principal.TenantID, row.ConfigKey); findErr == nil && found.ID != id {
		return nil, apperrors.Conflict("参数键已存在")
	} else if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return nil, findErr
	}
	existing.ConfigName = row.ConfigName
	existing.ConfigKey = row.ConfigKey
	existing.ConfigValue = row.ConfigValue
	existing.Remark = row.Remark
	if err := s.repo.Save(ctx, existing); err != nil {
		return nil, err
	}
	item := toItem(*existing)
	return &item, nil
}

func (s *Service) Delete(ctx context.Context, principal auth.Principal, id uint64) error {
	if _, err := s.repo.FindByID(ctx, principal.TenantID, id); err != nil {
		return wrapNotFound(err)
	}
	return s.repo.Delete(ctx, principal.TenantID, id)
}

func normalizeSave(tenantID uint64, req SaveRequest) (*ItemRow, error) {
	name := strings.TrimSpace(req.ConfigName)
	key := strings.TrimSpace(req.ConfigKey)
	if name == "" || key == "" {
		return nil, apperrors.BadRequest("参数名称和键不能为空")
	}
	return &ItemRow{
		TenantID:    tenantID,
		ConfigName:  name,
		ConfigKey:   key,
		ConfigValue: req.ConfigValue,
		Remark:      strings.TrimSpace(req.Remark),
	}, nil
}

func toItem(row ItemRow) Item {
	return Item{
		ID:          row.ID,
		ConfigName:  row.ConfigName,
		ConfigKey:   row.ConfigKey,
		ConfigValue: row.ConfigValue,
		Remark:      row.Remark,
		CreatedAt:   row.CreatedAt.Format(time.DateTime),
	}
}

func wrapNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperrors.NotFound("系统参数不存在")
	}
	return err
}
