package auth

import (
	"context"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindTenantByCode(ctx context.Context, code string) (*Tenant, error) {
	var tenant Tenant
	if err := r.db.WithContext(ctx).Where("tenant_code = ?", code).Take(&tenant).Error; err != nil {
		return nil, err
	}
	return &tenant, nil
}

func (r *Repository) FindTenantByID(ctx context.Context, id uint64) (*Tenant, error) {
	var tenant Tenant
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&tenant).Error; err != nil {
		return nil, err
	}
	return &tenant, nil
}

func (r *Repository) FindUserByUsername(ctx context.Context, tenantID uint64, username string) (*AdminUser, error) {
	var user AdminUser
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND username = ? AND deleted_at IS NULL", tenantID, username).
		Take(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) FindUserByID(ctx context.Context, tenantID, userID uint64) (*AdminUser, error) {
	var user AdminUser
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, userID).
		Take(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) CreateLoginLog(ctx context.Context, log *LoginLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *Repository) UpdateProfile(ctx context.Context, tenantID, userID uint64, nickname, avatar, mobile, email string) error {
	return r.db.WithContext(ctx).Model(&AdminUser{}).
		Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, userID).
		Updates(map[string]any{
			"nickname": nickname,
			"avatar":   avatar,
			"mobile":   mobile,
			"email":    email,
		}).Error
}

func (r *Repository) UpdatePassword(ctx context.Context, tenantID, userID uint64, password string) error {
	return r.db.WithContext(ctx).Model(&AdminUser{}).
		Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, userID).
		Update("password", password).Error
}
