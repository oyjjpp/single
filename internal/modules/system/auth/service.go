package auth

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	platformauth "admin-system/internal/platform/auth"
	"admin-system/internal/platform/cache"
	"admin-system/internal/platform/captcha"
	"admin-system/internal/platform/permission"
	"admin-system/internal/platform/session"
	"admin-system/internal/shared/constants"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/utils"
)

const maxLoginFailures = 5

type Service struct {
	repo       *Repository
	tokens     *platformauth.TokenManager
	cache      cache.Store
	permission *permission.Service
	sessions   *session.Store
	captcha    *captcha.Service
}

func NewService(repo *Repository, tokens *platformauth.TokenManager, cacheClient cache.Store, permissionService *permission.Service, sessions *session.Store, captchaService *captcha.Service) *Service {
	return &Service{repo: repo, tokens: tokens, cache: cacheClient, permission: permissionService, sessions: sessions, captcha: captchaService}
}

func (s *Service) Captcha(ctx context.Context) (*captcha.Challenge, error) {
	return s.captcha.Issue(ctx)
}

func (s *Service) Login(ctx context.Context, req LoginRequest, ip, userAgent string) (*TokenResponse, error) {
	tenantCode := utils.FirstNonEmpty(req.TenantCode, constants.DefaultTenantCode)
	failKey := cache.LoginFailKey(ip, req.Username)
	if s.captcha != nil && s.captcha.Enabled() && !s.captcha.Verify(ctx, req.CaptchaID, req.CaptchaCode) {
		s.recordFailure(ctx, 0, 0, req.Username, ip, userAgent, "验证码错误")
		return nil, apperrors.BadRequest("验证码错误")
	}
	if n, err := s.cache.Get(ctx, failKey); err == nil {
		if count, convErr := strconv.Atoi(n); convErr == nil && count >= maxLoginFailures {
			return nil, apperrors.ErrTooManyRequest
		}
	}

	tenant, err := s.repo.FindTenantByCode(ctx, tenantCode)
	if err != nil {
		s.recordFailure(ctx, 0, 0, req.Username, ip, userAgent, "租户不存在")
		s.bumpFailure(ctx, failKey)
		return nil, apperrors.Unauthorized("账号或密码错误")
	}
	if tenant.Status != constants.StatusEnabled {
		s.recordFailure(ctx, tenant.ID, 0, req.Username, ip, userAgent, "租户已禁用")
		return nil, apperrors.Unauthorized("租户已禁用")
	}
	if tenant.ExpireAt != nil && tenant.ExpireAt.Before(time.Now()) {
		s.recordFailure(ctx, tenant.ID, 0, req.Username, ip, userAgent, "租户已过期")
		return nil, apperrors.Unauthorized("租户已过期")
	}

	user, err := s.repo.FindUserByUsername(ctx, tenant.ID, req.Username)
	if err != nil {
		s.recordFailure(ctx, tenant.ID, 0, req.Username, ip, userAgent, "用户不存在")
		s.bumpFailure(ctx, failKey)
		return nil, apperrors.Unauthorized("账号或密码错误")
	}
	if user.Status != constants.StatusEnabled {
		s.recordFailure(ctx, tenant.ID, user.ID, req.Username, ip, userAgent, "账号已禁用")
		return nil, apperrors.Unauthorized("账号已禁用")
	}
	if !platformauth.CheckPassword(user.Password, req.Password) {
		s.recordFailure(ctx, tenant.ID, user.ID, req.Username, ip, userAgent, "密码错误")
		s.bumpFailure(ctx, failKey)
		return nil, apperrors.Unauthorized("账号或密码错误")
	}

	tokens, err := s.issueSession(ctx, user, ip, userAgent)
	if err != nil {
		return nil, err
	}
	_ = s.cache.Del(ctx, failKey)
	_ = s.repo.CreateLoginLog(ctx, &LoginLog{
		TenantID:  tenant.ID,
		UserID:    user.ID,
		Username:  user.Username,
		Success:   1,
		IP:        ip,
		UserAgent: truncate(userAgent, 255),
	})
	return tokens, nil
}

func (s *Service) Logout(ctx context.Context, principal platformauth.Principal) error {
	return s.sessions.Delete(ctx, principal.TenantID, principal.UserID, principal.SessionID)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	claims, err := s.tokens.Parse(refreshToken)
	if err != nil || claims.TokenType != platformauth.TokenTypeRefresh {
		return nil, apperrors.ErrUnauthorized
	}

	record, err := s.sessions.Get(ctx, claims.TenantID, claims.UserID, claims.SessionID)
	if err != nil || record.RefreshToken != refreshToken {
		return nil, apperrors.ErrUnauthorized
	}

	if err := s.ensureTenantActive(ctx, claims.TenantID); err != nil {
		_ = s.sessions.Delete(ctx, claims.TenantID, claims.UserID, claims.SessionID)
		return nil, err
	}

	user, err := s.repo.FindUserByID(ctx, claims.TenantID, claims.UserID)
	if err != nil || user.Status != constants.StatusEnabled {
		_ = s.sessions.Delete(ctx, claims.TenantID, claims.UserID, claims.SessionID)
		return nil, apperrors.ErrUnauthorized
	}

	_ = s.sessions.Delete(ctx, claims.TenantID, claims.UserID, claims.SessionID)
	return s.issueSession(ctx, user, record.IP, record.UserAgent)
}

func (s *Service) Profile(ctx context.Context, principal platformauth.Principal) (*ProfileResponse, error) {
	user, err := s.repo.FindUserByID(ctx, principal.TenantID, principal.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrUnauthorized
		}
		return nil, err
	}
	return toProfile(user), nil
}

func (s *Service) UpdateProfile(ctx context.Context, principal platformauth.Principal, req UpdateProfileRequest) (*ProfileResponse, error) {
	user, err := s.repo.FindUserByID(ctx, principal.TenantID, principal.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrUnauthorized
		}
		return nil, err
	}

	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		nickname = user.Username
	}
	avatar := strings.TrimSpace(req.Avatar)
	mobile := strings.TrimSpace(req.Mobile)
	email := strings.TrimSpace(req.Email)
	if email != "" && !strings.Contains(email, "@") {
		return nil, apperrors.BadRequest("邮箱格式不正确")
	}
	if err := s.repo.UpdateProfile(ctx, principal.TenantID, principal.UserID, nickname, avatar, mobile, email); err != nil {
		return nil, err
	}
	user.Nickname = nickname
	user.Avatar = avatar
	user.Mobile = mobile
	user.Email = email
	return toProfile(user), nil
}

func (s *Service) ChangePassword(ctx context.Context, principal platformauth.Principal, req ChangePasswordRequest) error {
	if strings.TrimSpace(req.OldPassword) == "" || strings.TrimSpace(req.NewPassword) == "" {
		return apperrors.BadRequest("请填写原密码和新密码")
	}
	if len(req.NewPassword) < 6 {
		return apperrors.BadRequest("密码至少 6 位")
	}
	if req.OldPassword == req.NewPassword {
		return apperrors.BadRequest("新密码不能与原密码相同")
	}

	user, err := s.repo.FindUserByID(ctx, principal.TenantID, principal.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.ErrUnauthorized
		}
		return err
	}
	if !platformauth.CheckPassword(user.Password, req.OldPassword) {
		return apperrors.BadRequest("原密码不正确")
	}
	hashed, err := platformauth.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, principal.TenantID, principal.UserID, hashed); err != nil {
		return err
	}
	return s.sessions.RevokeUserExcept(ctx, principal.TenantID, principal.UserID, principal.SessionID)
}

func toProfile(user *AdminUser) *ProfileResponse {
	return &ProfileResponse{
		ID:       user.ID,
		TenantID: user.TenantID,
		Username: user.Username,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		Mobile:   user.Mobile,
		Email:    user.Email,
		IsSuper:  user.IsSuper == 1,
	}
}

func (s *Service) Permissions(ctx context.Context, principal platformauth.Principal) ([]string, error) {
	return s.permission.ListPermissions(ctx, principal)
}

func (s *Service) issueSession(ctx context.Context, user *AdminUser, ip, userAgent string) (*TokenResponse, error) {
	sessionID := utils.NewID()
	access, _, err := s.tokens.Issue(user.ID, user.TenantID, user.Username, sessionID, platformauth.TokenTypeAccess)
	if err != nil {
		return nil, err
	}
	refresh, _, err := s.tokens.Issue(user.ID, user.TenantID, user.Username, sessionID, platformauth.TokenTypeRefresh)
	if err != nil {
		return nil, err
	}
	if err := s.sessions.Save(ctx, user.TenantID, user.ID, sessionID, session.Record{
		RefreshToken: refresh,
		Username:     user.Username,
		IP:           ip,
		UserAgent:    truncate(userAgent, 255),
		LoginAt:      session.FormatLoginAt(time.Now()),
	}, s.tokens.RefreshTTL()); err != nil {
		return nil, err
	}
	return &TokenResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    int64(s.tokens.AccessTTL().Seconds()),
	}, nil
}

func (s *Service) ensureTenantActive(ctx context.Context, tenantID uint64) error {
	tenant, err := s.repo.FindTenantByID(ctx, tenantID)
	if err != nil {
		return apperrors.ErrUnauthorized
	}
	if tenant.Status != constants.StatusEnabled {
		return apperrors.Unauthorized("租户已禁用")
	}
	if tenant.ExpireAt != nil && tenant.ExpireAt.Before(time.Now()) {
		return apperrors.Unauthorized("租户已过期")
	}
	return nil
}

func (s *Service) recordFailure(ctx context.Context, tenantID, userID uint64, username, ip, userAgent, reason string) {
	_ = s.repo.CreateLoginLog(ctx, &LoginLog{
		TenantID:   tenantID,
		UserID:     userID,
		Username:   username,
		Success:    0,
		IP:         ip,
		UserAgent:  truncate(userAgent, 255),
		FailReason: reason,
	})
}

func (s *Service) bumpFailure(ctx context.Context, key string) {
	_, _ = s.cache.IncrExpire(ctx, key, 15*time.Minute)
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}
