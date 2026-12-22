package operation_log

import "time"

type Log struct {
	ID             uint64    `gorm:"column:id;primaryKey"`
	TenantID       uint64    `gorm:"column:tenant_id"`
	UserID         uint64    `gorm:"column:user_id"`
	Username       string    `gorm:"column:username"`
	Module         string    `gorm:"column:module"`
	Action         string    `gorm:"column:action"`
	Method         string    `gorm:"column:method"`
	Path           string    `gorm:"column:path"`
	RequestSummary string    `gorm:"column:request_summary"`
	Success        int8      `gorm:"column:success"`
	DurationMs     int       `gorm:"column:duration_ms"`
	IP             string    `gorm:"column:ip"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (Log) TableName() string { return "sys_operation_log" }

type Item struct {
	ID             uint64 `json:"id"`
	UserID         uint64 `json:"userId"`
	Username       string `json:"username"`
	Module         string `json:"module"`
	Action         string `json:"action"`
	Method         string `json:"method"`
	Path           string `json:"path"`
	RequestSummary string `json:"requestSummary"`
	Success        bool   `json:"success"`
	DurationMs     int    `json:"durationMs"`
	IP             string `json:"ip"`
	CreatedAt      string `json:"createdAt"`
}

type ListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Module   string
	Success  *int8
}
