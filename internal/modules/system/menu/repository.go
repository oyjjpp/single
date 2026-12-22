package menu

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

func (r *Repository) ListEnabled(ctx context.Context, tenantID uint64) ([]Menu, error) {
	var menus []Menu
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND status = 1", tenantID).
		Order("sort ASC, id ASC").
		Find(&menus).Error
	return menus, err
}

func (r *Repository) ListEnabledByUser(ctx context.Context, tenantID, userID uint64) ([]Menu, error) {
	var menus []Menu
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT m.*
		FROM sys_menu m
		JOIN sys_role_menu rm ON rm.menu_id = m.id AND rm.tenant_id = m.tenant_id
		JOIN sys_user_role ur ON ur.role_id = rm.role_id AND ur.tenant_id = m.tenant_id
		JOIN sys_role r ON r.id = ur.role_id AND r.tenant_id = m.tenant_id AND r.status = 1
		WHERE m.tenant_id = ? AND ur.user_id = ? AND m.status = 1
		ORDER BY m.sort ASC, m.id ASC
	`, tenantID, userID).Scan(&menus).Error
	return menus, err
}
