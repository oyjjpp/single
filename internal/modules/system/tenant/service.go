package tenant

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	platformauth "admin-system/internal/platform/auth"
	"admin-system/internal/platform/permission"
	"admin-system/internal/platform/session"
	"admin-system/internal/shared/constants"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

var tenantCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,31}$`)

type Service struct {
	repo       *Repository
	sessions   *session.Store
	permission *permission.Service
}

func NewService(repo *Repository, sessions *session.Store, permissionService *permission.Service) *Service {
	return &Service{repo: repo, sessions: sessions, permission: permissionService}
}

func (s *Service) List(ctx context.Context, principal platformauth.Principal, query ListQuery) (*response.PageResult[Item], error) {
	if err := requirePlatformAdmin(principal); err != nil {
		return nil, err
	}
	query.Page, query.PageSize = response.NormalizePage(query.Page, query.PageSize)
	rows, total, err := s.repo.List(ctx, query)
	if err != nil {
		return nil, err
	}
	list := make([]Item, 0, len(rows))
	for _, row := range rows {
		list = append(list, toItem(row))
	}
	return &response.PageResult[Item]{List: list, Total: total, Page: query.Page, PageSize: query.PageSize}, nil
}

func (s *Service) Create(ctx context.Context, principal platformauth.Principal, req CreateRequest) (*Item, error) {
	if err := requirePlatformAdmin(principal); err != nil {
		return nil, err
	}
	code := strings.ToLower(strings.TrimSpace(req.TenantCode))
	name := strings.TrimSpace(req.TenantName)
	username := strings.TrimSpace(req.AdminUsername)
	if !tenantCodePattern.MatchString(code) {
		return nil, apperrors.BadRequest("租户编码需以字母开头，仅含小写字母、数字、下划线和中划线")
	}
	if name == "" {
		return nil, apperrors.BadRequest("租户名称不能为空")
	}
	if username == "" {
		return nil, apperrors.BadRequest("管理员账号不能为空")
	}
	if len(req.AdminPassword) < 6 {
		return nil, apperrors.BadRequest("管理员密码至少 6 位")
	}
	expireAt, err := parseExpireAt(req.ExpireAt)
	if err != nil {
		return nil, err
	}
	if _, findErr := s.repo.FindByCode(ctx, code); findErr == nil {
		return nil, apperrors.Conflict("租户编码已存在")
	} else if !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return nil, findErr
	}

	hashed, err := platformauth.HashPassword(req.AdminPassword)
	if err != nil {
		return nil, err
	}
	nickname := strings.TrimSpace(req.AdminNickname)
	if nickname == "" {
		nickname = username
	}
	row := &Tenant{
		TenantCode: code,
		TenantName: name,
		Status:     constants.StatusEnabled,
		ExpireAt:   expireAt,
	}
	if err := s.repo.CreateWithDefaults(ctx, row, username, hashed, nickname); err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (s *Service) Update(ctx context.Context, principal platformauth.Principal, id uint64, req UpdateRequest) (*Item, error) {
	if err := requirePlatformAdmin(principal); err != nil {
		return nil, err
	}
	row, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, wrapNotFound(err)
	}
	name := strings.TrimSpace(req.TenantName)
	if name == "" {
		return nil, apperrors.BadRequest("租户名称不能为空")
	}
	expireAt, err := parseExpireAt(req.ExpireAt)
	if err != nil {
		return nil, err
	}
	row.TenantName = name
	row.ExpireAt = expireAt
	if req.Status != nil {
		if err := s.applyStatus(ctx, row, *req.Status); err != nil {
			return nil, err
		}
	}
	if err := s.repo.Save(ctx, row); err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (s *Service) UpdateStatus(ctx context.Context, principal platformauth.Principal, id uint64, status int8) error {
	if err := requirePlatformAdmin(principal); err != nil {
		return err
	}
	row, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return wrapNotFound(err)
	}
	if err := s.applyStatus(ctx, row, status); err != nil {
		return err
	}
	return s.repo.Save(ctx, row)
}

func (s *Service) applyStatus(ctx context.Context, row *Tenant, status int8) error {
	if status != constants.StatusEnabled && status != constants.StatusDisabled {
		return apperrors.BadRequest("状态不正确")
	}
	if row.ID == platformTenantID && status != constants.StatusEnabled {
		return apperrors.BadRequest("不能停用默认租户")
	}
	row.Status = status
	if status != constants.StatusEnabled {
		_ = s.sessions.RevokeTenant(ctx, row.ID)
		_ = s.permission.InvalidateTenant(ctx, row.ID)
	}
	return nil
}

func requirePlatformAdmin(principal platformauth.Principal) error {
	if principal.TenantID != platformTenantID || !principal.IsSuper {
		return apperrors.Forbidden("仅默认租户超级管理员可管理租户")
	}
	return nil
}

func parseExpireAt(raw string) (*time.Time, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.ParseInLocation(time.DateTime, value, time.Local)
	if err != nil {
		parsed, err = time.ParseInLocation("2006-01-02", value, time.Local)
		if err != nil {
			return nil, apperrors.BadRequest("有效期格式不正确")
		}
	}
	return &parsed, nil
}

func toItem(row Tenant) Item {
	expireAt := ""
	if row.ExpireAt != nil {
		expireAt = row.ExpireAt.Format(time.DateTime)
	}
	return Item{
		ID:         row.ID,
		TenantCode: row.TenantCode,
		TenantName: row.TenantName,
		Status:     row.Status,
		ExpireAt:   expireAt,
		CreatedAt:  row.CreatedAt.Format(time.DateTime),
	}
}

func wrapNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperrors.NotFound("租户不存在")
	}
	return err
}
