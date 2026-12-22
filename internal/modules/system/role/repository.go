package role

import (
	"context"
	"errors"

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

func (r *Repository) DeleteDataScope(ctx context.Context, tenantID, roleID uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND role_id = ?", tenantID, roleID).Delete(&RoleDataScopeDept{}).Error; err != nil {
			return err
		}
		return tx.Where("tenant_id = ? AND role_id = ?", tenantID, roleID).Delete(&RoleDataScope{}).Error
	})
}

func (r *Repository) SaveDataScope(ctx context.Context, tenantID, roleID uint64, scopeType string, deptIDs []uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND role_id = ?", tenantID, roleID).Delete(&RoleDataScope{}).Error; err != nil {
			return err
		}
		if err := tx.Where("tenant_id = ? AND role_id = ?", tenantID, roleID).Delete(&RoleDataScopeDept{}).Error; err != nil {
			return err
		}
		if err := tx.Create(&RoleDataScope{TenantID: tenantID, RoleID: roleID, ScopeType: scopeType}).Error; err != nil {
			return err
		}
		if scopeType != "CUSTOM" || len(deptIDs) == 0 {
			return nil
		}
		rows := make([]RoleDataScopeDept, 0, len(deptIDs))
		for _, deptID := range deptIDs {
			rows = append(rows, RoleDataScopeDept{TenantID: tenantID, RoleID: roleID, DeptID: deptID})
		}
		return tx.Create(&rows).Error
	})
}

func (r *Repository) GetDataScope(ctx context.Context, tenantID, roleID uint64) (string, []uint64, error) {
	var scope RoleDataScope
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND role_id = ?", tenantID, roleID).Take(&scope).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "SELF", []uint64{}, nil
	}
	if err != nil {
		return "", nil, err
	}
	var deptIDs []uint64
	if err := r.db.WithContext(ctx).Model(&RoleDataScopeDept{}).
		Where("tenant_id = ? AND role_id = ?", tenantID, roleID).
		Pluck("dept_id", &deptIDs).Error; err != nil {
		return "", nil, err
	}
	if deptIDs == nil {
		deptIDs = []uint64{}
	}
	return scope.ScopeType, deptIDs, nil
}

func (r *Repository) CountDepts(ctx context.Context, tenantID uint64, deptIDs []uint64) (int64, error) {
	if len(deptIDs) == 0 {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Table("sys_department").
		Where("tenant_id = ? AND id IN ? AND deleted_at IS NULL", tenantID, deptIDs).
		Count(&count).Error
	return count, err
}

func (r *Repository) ListAPIIDs(ctx context.Context, tenantID, roleID uint64) ([]uint64, error) {
	var ids []uint64
	err := r.db.WithContext(ctx).Model(&RoleAPI{}).
		Where("tenant_id = ? AND role_id = ?", tenantID, roleID).
		Pluck("api_id", &ids).Error
	if ids == nil {
		ids = []uint64{}
	}
	return ids, err
}

func (r *Repository) CountAPIs(ctx context.Context, tenantID uint64, apiIDs []uint64) (int64, error) {
	if len(apiIDs) == 0 {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Table("sys_api_resource").
		Where("tenant_id = ? AND id IN ?", tenantID, apiIDs).
		Count(&count).Error
	return count, err
}

func (r *Repository) ReplaceAPIs(ctx context.Context, tenantID, roleID uint64, apiIDs []uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND role_id = ?", tenantID, roleID).Delete(&RoleAPI{}).Error; err != nil {
			return err
		}
		if len(apiIDs) == 0 {
			return nil
		}
		rows := make([]RoleAPI, 0, len(apiIDs))
		for _, apiID := range apiIDs {
			rows = append(rows, RoleAPI{TenantID: tenantID, RoleID: roleID, APIID: apiID})
		}
		return tx.Create(&rows).Error
	})
}
