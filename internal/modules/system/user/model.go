package user

import (
	"time"

	"gorm.io/gorm"
)

type AdminUser struct {
	ID        uint64         `gorm:"column:id;primaryKey"`
	TenantID  uint64         `gorm:"column:tenant_id"`
	DeptID    uint64         `gorm:"column:dept_id"`
	Username  string         `gorm:"column:username"`
	Password  string         `gorm:"column:password"`
	Nickname  string         `gorm:"column:nickname"`
	Avatar    string         `gorm:"column:avatar"`
	Mobile    string         `gorm:"column:mobile"`
	Email     string         `gorm:"column:email"`
	Status    int8           `gorm:"column:status"`
	IsSuper   int8           `gorm:"column:is_super"`
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (AdminUser) TableName() string { return "sys_admin_user" }

type UserRole struct {
	ID       uint64 `gorm:"column:id;primaryKey"`
	TenantID uint64 `gorm:"column:tenant_id"`
	UserID   uint64 `gorm:"column:user_id"`
	RoleID   uint64 `gorm:"column:role_id"`
}

func (UserRole) TableName() string { return "sys_user_role" }

type Role struct {
	ID       uint64 `gorm:"column:id;primaryKey"`
	TenantID uint64 `gorm:"column:tenant_id"`
	RoleName string `gorm:"column:role_name"`
	RoleCode string `gorm:"column:role_code"`
	Status   int8   `gorm:"column:status"`
}

func (Role) TableName() string { return "sys_role" }
