package tenant

import "time"

const platformTenantID uint64 = 1

type Tenant struct {
	ID         uint64     `gorm:"column:id;primaryKey"`
	TenantCode string     `gorm:"column:tenant_code"`
	TenantName string     `gorm:"column:tenant_name"`
	Status     int8       `gorm:"column:status"`
	ExpireAt   *time.Time `gorm:"column:expire_at"`
	CreatedAt  time.Time  `gorm:"column:created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at"`
}

func (Tenant) TableName() string { return "sys_tenant" }

type departmentRow struct {
	ID       uint64 `gorm:"column:id;primaryKey"`
	TenantID uint64 `gorm:"column:tenant_id"`
	ParentID uint64 `gorm:"column:parent_id"`
	DeptName string `gorm:"column:dept_name"`
	Sort     int    `gorm:"column:sort"`
	Status   int8   `gorm:"column:status"`
}

func (departmentRow) TableName() string { return "sys_department" }

type userRow struct {
	ID       uint64 `gorm:"column:id;primaryKey"`
	TenantID uint64 `gorm:"column:tenant_id"`
	DeptID   uint64 `gorm:"column:dept_id"`
	Username string `gorm:"column:username"`
	Password string `gorm:"column:password"`
	Nickname string `gorm:"column:nickname"`
	Status   int8   `gorm:"column:status"`
	IsSuper  int8   `gorm:"column:is_super"`
}

func (userRow) TableName() string { return "sys_admin_user" }

type roleRow struct {
	ID          uint64 `gorm:"column:id;primaryKey"`
	TenantID    uint64 `gorm:"column:tenant_id"`
	RoleName    string `gorm:"column:role_name"`
	RoleCode    string `gorm:"column:role_code"`
	Description string `gorm:"column:description"`
	Status      int8   `gorm:"column:status"`
	Sort        int    `gorm:"column:sort"`
}

func (roleRow) TableName() string { return "sys_role" }

type userRoleRow struct {
	TenantID uint64 `gorm:"column:tenant_id"`
	UserID   uint64 `gorm:"column:user_id"`
	RoleID   uint64 `gorm:"column:role_id"`
}

func (userRoleRow) TableName() string { return "sys_user_role" }

type roleScopeRow struct {
	TenantID  uint64 `gorm:"column:tenant_id"`
	RoleID    uint64 `gorm:"column:role_id"`
	ScopeType string `gorm:"column:scope_type"`
}

func (roleScopeRow) TableName() string { return "sys_role_data_scope" }

type menuRow struct {
	ID         uint64 `gorm:"column:id;primaryKey"`
	TenantID   uint64 `gorm:"column:tenant_id"`
	ParentID   uint64 `gorm:"column:parent_id"`
	MenuName   string `gorm:"column:menu_name"`
	MenuType   int8   `gorm:"column:menu_type"`
	RouteName  string `gorm:"column:route_name"`
	RoutePath  string `gorm:"column:route_path"`
	Component  string `gorm:"column:component"`
	Permission string `gorm:"column:permission"`
	Icon       string `gorm:"column:icon"`
	Sort       int    `gorm:"column:sort"`
	Visible    int8   `gorm:"column:visible"`
	Status     int8   `gorm:"column:status"`
	KeepAlive  int8   `gorm:"column:keep_alive"`
	IsExternal int8   `gorm:"column:is_external"`
}

func (menuRow) TableName() string { return "sys_menu" }

type roleMenuRow struct {
	TenantID uint64 `gorm:"column:tenant_id"`
	RoleID   uint64 `gorm:"column:role_id"`
	MenuID   uint64 `gorm:"column:menu_id"`
}

func (roleMenuRow) TableName() string { return "sys_role_menu" }

type apiRow struct {
	ID          uint64 `gorm:"column:id;primaryKey"`
	TenantID    uint64 `gorm:"column:tenant_id"`
	APIName     string `gorm:"column:api_name"`
	APIPath     string `gorm:"column:api_path"`
	HTTPMethod  string `gorm:"column:http_method"`
	Permission  string `gorm:"column:permission"`
	Status      int8   `gorm:"column:status"`
	Description string `gorm:"column:description"`
}

func (apiRow) TableName() string { return "sys_api_resource" }

type roleAPIRow struct {
	TenantID uint64 `gorm:"column:tenant_id"`
	RoleID   uint64 `gorm:"column:role_id"`
	APIID    uint64 `gorm:"column:api_id"`
}

func (roleAPIRow) TableName() string { return "sys_role_api" }

type dictTypeRow struct {
	ID       uint64 `gorm:"column:id;primaryKey"`
	TenantID uint64 `gorm:"column:tenant_id"`
	DictName string `gorm:"column:dict_name"`
	DictType string `gorm:"column:dict_type"`
	Status   int8   `gorm:"column:status"`
	Remark   string `gorm:"column:remark"`
}

func (dictTypeRow) TableName() string { return "sys_dict_type" }

type dictDataRow struct {
	ID        uint64 `gorm:"column:id;primaryKey"`
	TenantID  uint64 `gorm:"column:tenant_id"`
	DictType  string `gorm:"column:dict_type"`
	DictLabel string `gorm:"column:dict_label"`
	DictValue string `gorm:"column:dict_value"`
	Sort      int    `gorm:"column:sort"`
	Status    int8   `gorm:"column:status"`
	Remark    string `gorm:"column:remark"`
}

func (dictDataRow) TableName() string { return "sys_dict_data" }

type configRow struct {
	ID          uint64 `gorm:"column:id;primaryKey"`
	TenantID    uint64 `gorm:"column:tenant_id"`
	ConfigName  string `gorm:"column:config_name"`
	ConfigKey   string `gorm:"column:config_key"`
	ConfigValue string `gorm:"column:config_value"`
	Remark      string `gorm:"column:remark"`
}

func (configRow) TableName() string { return "sys_config" }

type Item struct {
	ID         uint64 `json:"id"`
	TenantCode string `json:"tenantCode"`
	TenantName string `json:"tenantName"`
	Status     int8   `json:"status"`
	ExpireAt   string `json:"expireAt"`
	CreatedAt  string `json:"createdAt"`
}

type ListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Status   *int8
}

type CreateRequest struct {
	TenantCode    string `json:"tenantCode"`
	TenantName    string `json:"tenantName"`
	ExpireAt      string `json:"expireAt"`
	AdminUsername string `json:"adminUsername"`
	AdminPassword string `json:"adminPassword"`
	AdminNickname string `json:"adminNickname"`
}

type UpdateRequest struct {
	TenantName string `json:"tenantName"`
	ExpireAt   string `json:"expireAt"`
	Status     *int8  `json:"status"`
}

type StatusRequest struct {
	Status int8 `json:"status"`
}
