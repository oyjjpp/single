package department

type Department struct {
	ID       uint64 `gorm:"column:id;primaryKey"`
	TenantID uint64 `gorm:"column:tenant_id"`
	ParentID uint64 `gorm:"column:parent_id"`
	DeptName string `gorm:"column:dept_name"`
	Status   int8   `gorm:"column:status"`
	Sort     int    `gorm:"column:sort"`
}

func (Department) TableName() string { return "sys_department" }

type Item struct {
	ID       uint64 `json:"id"`
	ParentID uint64 `json:"parentId"`
	DeptName string `json:"deptName"`
}
