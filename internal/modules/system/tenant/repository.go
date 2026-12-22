package tenant

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"admin-system/internal/shared/constants"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, query ListQuery) ([]Tenant, int64, error) {
	db := r.db.WithContext(ctx).Model(&Tenant{})
	if query.Keyword != "" {
		like := "%" + query.Keyword + "%"
		db = db.Where("tenant_code LIKE ? OR tenant_name LIKE ?", like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Tenant
	err := db.Order("id ASC").
		Offset((query.Page - 1) * query.PageSize).
		Limit(query.PageSize).
		Find(&rows).Error
	return rows, total, err
}

func (r *Repository) FindByID(ctx context.Context, id uint64) (*Tenant, error) {
	var row Tenant
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) FindByCode(ctx context.Context, code string) (*Tenant, error) {
	var row Tenant
	if err := r.db.WithContext(ctx).Where("tenant_code = ?", code).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) Save(ctx context.Context, row *Tenant) error {
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *Repository) CreateWithDefaults(ctx context.Context, tenant *Tenant, adminUsername, adminPassword, adminNickname string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(tenant).Error; err != nil {
			return err
		}

		dept := departmentRow{
			TenantID: tenant.ID,
			ParentID: 0,
			DeptName: "总部",
			Sort:     0,
			Status:   constants.StatusEnabled,
		}
		if err := tx.Create(&dept).Error; err != nil {
			return err
		}

		user := userRow{
			TenantID: tenant.ID,
			DeptID:   dept.ID,
			Username: adminUsername,
			Password: adminPassword,
			Nickname: adminNickname,
			Status:   constants.StatusEnabled,
			IsSuper:  1,
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		role := roleRow{
			TenantID:    tenant.ID,
			RoleName:    "超级管理员",
			RoleCode:    "super_admin",
			Description: "租户内全部权限",
			Status:      constants.StatusEnabled,
		}
		if err := tx.Create(&role).Error; err != nil {
			return err
		}
		if err := tx.Create(&userRoleRow{TenantID: tenant.ID, UserID: user.ID, RoleID: role.ID}).Error; err != nil {
			return err
		}
		if err := tx.Create(&roleScopeRow{TenantID: tenant.ID, RoleID: role.ID, ScopeType: constants.DataScopeAll}).Error; err != nil {
			return err
		}

		menuIDs, err := copyMenus(tx, tenant.ID)
		if err != nil {
			return err
		}
		if len(menuIDs) > 0 {
			rows := make([]roleMenuRow, 0, len(menuIDs))
			for _, menuID := range menuIDs {
				rows = append(rows, roleMenuRow{TenantID: tenant.ID, RoleID: role.ID, MenuID: menuID})
			}
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}

		apiIDs, err := copyAPIs(tx, tenant.ID)
		if err != nil {
			return err
		}
		if len(apiIDs) > 0 {
			rows := make([]roleAPIRow, 0, len(apiIDs))
			for _, apiID := range apiIDs {
				rows = append(rows, roleAPIRow{TenantID: tenant.ID, RoleID: role.ID, APIID: apiID})
			}
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}

		if err := copyDicts(tx, tenant.ID); err != nil {
			return err
		}
		return copyConfigs(tx, tenant.ID)
	})
}

func copyMenus(tx *gorm.DB, tenantID uint64) ([]uint64, error) {
	var source []menuRow
	if err := tx.Where("tenant_id = ?", platformTenantID).Order("id ASC").Find(&source).Error; err != nil {
		return nil, err
	}
	idMap := map[uint64]uint64{0: 0}
	created := make([]uint64, 0, len(source))
	pending := append([]menuRow(nil), source...)
	for len(pending) > 0 {
		next := make([]menuRow, 0)
		progress := false
		for _, item := range pending {
			if skipPlatformMenu(item) {
				progress = true
				continue
			}
			parentID, ok := idMap[item.ParentID]
			if !ok {
				next = append(next, item)
				continue
			}
			row := item
			row.ID = 0
			row.TenantID = tenantID
			row.ParentID = parentID
			if err := tx.Create(&row).Error; err != nil {
				return nil, err
			}
			idMap[item.ID] = row.ID
			created = append(created, row.ID)
			progress = true
		}
		if !progress {
			return nil, gorm.ErrInvalidData
		}
		pending = next
	}
	return created, nil
}

func copyAPIs(tx *gorm.DB, tenantID uint64) ([]uint64, error) {
	var source []apiRow
	if err := tx.Where("tenant_id = ?", platformTenantID).Order("id ASC").Find(&source).Error; err != nil {
		return nil, err
	}
	ids := make([]uint64, 0, len(source))
	for _, item := range source {
		if skipPlatformPermission(item.Permission) {
			continue
		}
		row := item
		row.ID = 0
		row.TenantID = tenantID
		if err := tx.Create(&row).Error; err != nil {
			return nil, err
		}
		ids = append(ids, row.ID)
	}
	return ids, nil
}

func copyDicts(tx *gorm.DB, tenantID uint64) error {
	var types []dictTypeRow
	if err := tx.Where("tenant_id = ?", platformTenantID).Find(&types).Error; err != nil {
		return err
	}
	for _, item := range types {
		row := item
		row.ID = 0
		row.TenantID = tenantID
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
	}
	var data []dictDataRow
	if err := tx.Where("tenant_id = ?", platformTenantID).Find(&data).Error; err != nil {
		return err
	}
	for _, item := range data {
		row := item
		row.ID = 0
		row.TenantID = tenantID
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func copyConfigs(tx *gorm.DB, tenantID uint64) error {
	var rows []configRow
	if err := tx.Where("tenant_id = ?", platformTenantID).Find(&rows).Error; err != nil {
		return err
	}
	for _, item := range rows {
		row := item
		row.ID = 0
		row.TenantID = tenantID
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func skipPlatformMenu(item menuRow) bool {
	if item.RoutePath == "/system/tenant" {
		return true
	}
	return skipPlatformPermission(item.Permission)
}

func skipPlatformPermission(permission string) bool {
	return strings.HasPrefix(permission, "system:tenant:")
}
