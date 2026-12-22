package role

import "time"

type Role struct {
	ID          uint64    `gorm:"column:id;primaryKey"`
	TenantID    uint64    `gorm:"column:tenant_id"`
	RoleName    string    `gorm:"column:role_name"`
	RoleCode    string    `gorm:"column:role_code"`
	Description string    `gorm:"column:description"`
	Status      int8      `gorm:"column:status"`
	Sort        int       `gorm:"column:sort"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (Role) TableName() string { return "sys_role" }

type RoleMenu struct {
	ID       uint64 `gorm:"column:id;primaryKey"`
	TenantID uint64 `gorm:"column:tenant_id"`
	RoleID   uint64 `gorm:"column:role_id"`
	MenuID   uint64 `gorm:"column:menu_id"`
}

func (RoleMenu) TableName() string { return "sys_role_menu" }

type RoleAPI struct {
	ID       uint64 `gorm:"column:id;primaryKey"`
	TenantID uint64 `gorm:"column:tenant_id"`
	RoleID   uint64 `gorm:"column:role_id"`
	APIID    uint64 `gorm:"column:api_id"`
}

func (RoleAPI) TableName() string { return "sys_role_api" }

type RoleDataScope struct {
	ID        uint64 `gorm:"column:id;primaryKey"`
	TenantID  uint64 `gorm:"column:tenant_id"`
	RoleID    uint64 `gorm:"column:role_id"`
	ScopeType string `gorm:"column:scope_type"`
}

func (RoleDataScope) TableName() string { return "sys_role_data_scope" }

type RoleDataScopeDept struct {
	ID       uint64 `gorm:"column:id;primaryKey"`
	TenantID uint64 `gorm:"column:tenant_id"`
	RoleID   uint64 `gorm:"column:role_id"`
	DeptID   uint64 `gorm:"column:dept_id"`
}

func (RoleDataScopeDept) TableName() string { return "sys_role_data_scope_dept" }
