package auth

import "time"

type Tenant struct {
	ID         uint64     `gorm:"column:id;primaryKey"`
	TenantCode string     `gorm:"column:tenant_code"`
	TenantName string     `gorm:"column:tenant_name"`
	Status     int8       `gorm:"column:status"`
	ExpireAt   *time.Time `gorm:"column:expire_at"`
}

func (Tenant) TableName() string { return "sys_tenant" }

type AdminUser struct {
	ID       uint64 `gorm:"column:id;primaryKey"`
	TenantID uint64 `gorm:"column:tenant_id"`
	DeptID   uint64 `gorm:"column:dept_id"`
	Username string `gorm:"column:username"`
	Password string `gorm:"column:password"`
	Nickname string `gorm:"column:nickname"`
	Avatar   string `gorm:"column:avatar"`
	Mobile   string `gorm:"column:mobile"`
	Email    string `gorm:"column:email"`
	Status   int8   `gorm:"column:status"`
	IsSuper  int8   `gorm:"column:is_super"`
}

func (AdminUser) TableName() string { return "sys_admin_user" }

type LoginLog struct {
	ID         uint64 `gorm:"column:id;primaryKey"`
	TenantID   uint64 `gorm:"column:tenant_id"`
	UserID     uint64 `gorm:"column:user_id"`
	Username   string `gorm:"column:username"`
	Success    int8   `gorm:"column:success"`
	IP         string `gorm:"column:ip"`
	UserAgent  string `gorm:"column:user_agent"`
	FailReason string `gorm:"column:fail_reason"`
}

func (LoginLog) TableName() string { return "sys_login_log" }
