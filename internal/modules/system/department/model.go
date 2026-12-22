package department

import (
	"time"

	"gorm.io/gorm"
)

type Department struct {
	ID           uint64         `gorm:"column:id;primaryKey"`
	TenantID     uint64         `gorm:"column:tenant_id"`
	ParentID     uint64         `gorm:"column:parent_id"`
	DeptName     string         `gorm:"column:dept_name"`
	LeaderUserID uint64         `gorm:"column:leader_user_id"`
	Sort         int            `gorm:"column:sort"`
	Status       int8           `gorm:"column:status"`
	CreatedAt    time.Time      `gorm:"column:created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (Department) TableName() string { return "sys_department" }

type Item struct {
	ID           uint64 `json:"id"`
	ParentID     uint64 `json:"parentId"`
	DeptName     string `json:"deptName"`
	LeaderUserID uint64 `json:"leaderUserId"`
	Sort         int    `json:"sort"`
	Status       int8   `json:"status"`
	Children     []Item `json:"children,omitempty"`
}

type SaveRequest struct {
	ParentID     uint64 `json:"parentId"`
	DeptName     string `json:"deptName"`
	LeaderUserID uint64 `json:"leaderUserId"`
	Sort         int    `json:"sort"`
	Status       *int8  `json:"status"`
}
