package user

import (
	"context"

	"admin-system/internal/platform/permission"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) DB() *gorm.DB {
	return r.db
}

func (r *Repository) List(ctx context.Context, query ListQuery, scope permission.DataScope) ([]AdminUser, int64, error) {
	db := permission.ApplyDataScopeColumns(r.db.WithContext(ctx).Model(&AdminUser{}), scope, "dept_id", "id")
	if query.Keyword != "" {
		like := "%" + query.Keyword + "%"
		db = db.Where("username LIKE ? OR nickname LIKE ? OR mobile LIKE ?", like, like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []AdminUser
	err := db.Order("id DESC").
		Offset((query.Page - 1) * query.PageSize).
		Limit(query.PageSize).
		Find(&users).Error
	return users, total, err
}

func (r *Repository) ListAll(ctx context.Context, query ListQuery, scope permission.DataScope, limit int) ([]AdminUser, error) {
	db := permission.ApplyDataScopeColumns(r.db.WithContext(ctx).Model(&AdminUser{}), scope, "dept_id", "id")
	if query.Keyword != "" {
		like := "%" + query.Keyword + "%"
		db = db.Where("username LIKE ? OR nickname LIKE ? OR mobile LIKE ?", like, like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	var users []AdminUser
	err := db.Order("id DESC").Limit(limit).Find(&users).Error
	return users, err
}

func (r *Repository) FindByID(ctx context.Context, tenantID, id uint64) (*AdminUser, error) {
	var user AdminUser
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) FindByUsername(ctx context.Context, tenantID uint64, username string) (*AdminUser, error) {
	var user AdminUser
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND username = ?", tenantID, username).Take(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) Create(ctx context.Context, user *AdminUser) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *Repository) Save(ctx context.Context, user *AdminUser) error {
	return r.db.WithContext(ctx).Save(user).Error
}

func (r *Repository) Delete(ctx context.Context, tenantID, id uint64) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&AdminUser{}).Error
}

func (r *Repository) ListRolesByUserIDs(ctx context.Context, tenantID uint64, userIDs []uint64) (map[uint64][]Role, error) {
	result := make(map[uint64][]Role, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}

	type row struct {
		UserID   uint64
		RoleID   uint64
		RoleName string
		RoleCode string
		Status   int8
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT ur.user_id, r.id AS role_id, r.role_name, r.role_code, r.status
		FROM sys_user_role ur
		JOIN sys_role r ON r.id = ur.role_id AND r.tenant_id = ur.tenant_id
		WHERE ur.tenant_id = ? AND ur.user_id IN ?
	`, tenantID, userIDs).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, item := range rows {
		result[item.UserID] = append(result[item.UserID], Role{
			ID:       item.RoleID,
			TenantID: tenantID,
			RoleName: item.RoleName,
			RoleCode: item.RoleCode,
			Status:   item.Status,
		})
	}
	return result, nil
}

func (r *Repository) ReplaceRoles(ctx context.Context, tenantID, userID uint64, roleIDs []uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND user_id = ?", tenantID, userID).Delete(&UserRole{}).Error; err != nil {
			return err
		}
		if len(roleIDs) == 0 {
			return nil
		}
		rows := make([]UserRole, 0, len(roleIDs))
		for _, roleID := range roleIDs {
			rows = append(rows, UserRole{TenantID: tenantID, UserID: userID, RoleID: roleID})
		}
		return tx.Create(&rows).Error
	})
}

func (r *Repository) CountRoles(ctx context.Context, tenantID uint64, roleIDs []uint64) (int64, error) {
	if len(roleIDs) == 0 {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Model(&Role{}).
		Where("tenant_id = ? AND id IN ? AND status = 1", tenantID, roleIDs).
		Count(&count).Error
	return count, err
}

func (r *Repository) DeptExists(ctx context.Context, tenantID, deptID uint64) (bool, error) {
	if deptID == 0 {
		return true, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Table("sys_department").
		Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, deptID).
		Count(&count).Error
	return count > 0, err
}
