package login_log

import "time"

type Log struct {
	ID         uint64    `gorm:"column:id;primaryKey"`
	TenantID   uint64    `gorm:"column:tenant_id"`
	UserID     uint64    `gorm:"column:user_id"`
	Username   string    `gorm:"column:username"`
	Success    int8      `gorm:"column:success"`
	IP         string    `gorm:"column:ip"`
	UserAgent  string    `gorm:"column:user_agent"`
	FailReason string    `gorm:"column:fail_reason"`
	CreatedAt  time.Time `gorm:"column:created_at"`
}

func (Log) TableName() string { return "sys_login_log" }

type Item struct {
	ID         uint64 `json:"id"`
	UserID     uint64 `json:"userId"`
	Username   string `json:"username"`
	Success    bool   `json:"success"`
	IP         string `json:"ip"`
	UserAgent  string `json:"userAgent"`
	FailReason string `json:"failReason"`
	CreatedAt  string `json:"createdAt"`
}

type ListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Success  *int8
}
