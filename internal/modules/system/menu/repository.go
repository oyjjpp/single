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

func (r *Repository) ListAll(ctx context.Context, tenantID uint64) ([]Menu, error) {
	var menus []Menu
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("sort ASC, id ASC").
		Find(&menus).Error
	return menus, err
}

func (r *Repository) FindByID(ctx context.Context, tenantID, id uint64) (*Menu, error) {
	var menu Menu
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&menu).Error; err != nil {
		return nil, err
	}
	return &menu, nil
}

func (r *Repository) Create(ctx context.Context, menu *Menu) error {
	return r.db.WithContext(ctx).Create(menu).Error
}

func (r *Repository) Save(ctx context.Context, menu *Menu) error {
	return r.db.WithContext(ctx).Save(menu).Error
}

func (r *Repository) CountChildren(ctx context.Context, tenantID, parentID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&Menu{}).
		Where("tenant_id = ? AND parent_id = ?", tenantID, parentID).
		Count(&count).Error
	return count, err
}

func (r *Repository) Delete(ctx context.Context, tenantID, id uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM sys_role_menu WHERE tenant_id = ? AND menu_id = ?", tenantID, id).Error; err != nil {
			return err
		}
		return tx.Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&Menu{}).Error
	})
}

func (r *Repository) UpdateSort(ctx context.Context, tenantID uint64, items []SortItem) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			if err := tx.Model(&Menu{}).
				Where("tenant_id = ? AND id = ?", tenantID, item.ID).
				Update("sort", item.Sort).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
