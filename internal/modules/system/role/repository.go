package role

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

func (r *Repository) List(ctx context.Context, tenantID uint64, query ListQuery) ([]Role, int64, error) {
	db := r.db.WithContext(ctx).Model(&Role{}).Where("tenant_id = ?", tenantID)
	if query.Keyword != "" {
		like := "%" + query.Keyword + "%"
		db = db.Where("role_name LIKE ? OR role_code LIKE ?", like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var roles []Role
	err := db.Order("sort ASC, id DESC").
		Offset((query.Page - 1) * query.PageSize).
		Limit(query.PageSize).
		Find(&roles).Error
	return roles, total, err
}

func (r *Repository) FindByID(ctx context.Context, tenantID, id uint64) (*Role, error) {
	var role Role
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *Repository) FindByCode(ctx context.Context, tenantID uint64, code string) (*Role, error) {
	var role Role
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND role_code = ?", tenantID, code).Take(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *Repository) Create(ctx context.Context, role *Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *Repository) Save(ctx context.Context, role *Role) error {
	return r.db.WithContext(ctx).Save(role).Error
}

func (r *Repository) Delete(ctx context.Context, tenantID, id uint64) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&Role{}).Error
}

func (r *Repository) CountUsers(ctx context.Context, tenantID, roleID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("sys_user_role").
		Where("tenant_id = ? AND role_id = ?", tenantID, roleID).
		Count(&count).Error
	return count, err
}

func (r *Repository) ListMenuIDs(ctx context.Context, tenantID, roleID uint64) ([]uint64, error) {
	var ids []uint64
	err := r.db.WithContext(ctx).Model(&RoleMenu{}).
		Where("tenant_id = ? AND role_id = ?", tenantID, roleID).
		Pluck("menu_id", &ids).Error
	return ids, err
}

func (r *Repository) CountMenus(ctx context.Context, tenantID uint64, menuIDs []uint64) (int64, error) {
	if len(menuIDs) == 0 {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Table("sys_menu").
		Where("tenant_id = ? AND id IN ?", tenantID, menuIDs).
		Count(&count).Error
	return count, err
}

func (r *Repository) ReplaceMenus(ctx context.Context, tenantID, roleID uint64, menuIDs []uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND role_id = ?", tenantID, roleID).Delete(&RoleMenu{}).Error; err != nil {
			return err
		}
		if len(menuIDs) == 0 {
			return nil
		}
		rows := make([]RoleMenu, 0, len(menuIDs))
		for _, menuID := range menuIDs {
			rows = append(rows, RoleMenu{TenantID: tenantID, RoleID: roleID, MenuID: menuID})
		}
		return tx.Create(&rows).Error
	})
}

func (r *Repository) DeleteMenus(ctx context.Context, tenantID, roleID uint64) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND role_id = ?", tenantID, roleID).Delete(&RoleMenu{}).Error
}
