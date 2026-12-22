package menu

type Menu struct {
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

func (Menu) TableName() string { return "sys_menu" }
