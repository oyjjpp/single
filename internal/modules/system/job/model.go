package job

import "time"

const (
	StatusDisabled int8 = 0
	StatusEnabled  int8 = 1
	LogSuccess     int8 = 1
	LogFailed      int8 = 0
)

type Row struct {
	ID        uint64     `gorm:"column:id;primaryKey"`
	TenantID  uint64     `gorm:"column:tenant_id"`
	JobName   string     `gorm:"column:job_name"`
	JobCode   string     `gorm:"column:job_code"`
	CronExpr  string     `gorm:"column:cron_expr"`
	Handler   string     `gorm:"column:handler"`
	Status    int8       `gorm:"column:status"`
	Remark    string     `gorm:"column:remark"`
	LastRunAt *time.Time `gorm:"column:last_run_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
}

func (Row) TableName() string { return "sys_job" }

type LogRow struct {
	ID         uint64     `gorm:"column:id;primaryKey"`
	TenantID   uint64     `gorm:"column:tenant_id"`
	JobID      uint64     `gorm:"column:job_id"`
	JobName    string     `gorm:"column:job_name"`
	Status     int8       `gorm:"column:status"`
	Message    string     `gorm:"column:message"`
	StartedAt  time.Time  `gorm:"column:started_at"`
	FinishedAt *time.Time `gorm:"column:finished_at"`
	DurationMs int        `gorm:"column:duration_ms"`
}

func (LogRow) TableName() string { return "sys_job_log" }

type Item struct {
	ID        uint64 `json:"id"`
	JobName   string `json:"jobName"`
	JobCode   string `json:"jobCode"`
	CronExpr  string `json:"cronExpr"`
	Handler   string `json:"handler"`
	Status    int8   `json:"status"`
	Remark    string `json:"remark"`
	LastRunAt string `json:"lastRunAt"`
	CreatedAt string `json:"createdAt"`
}

type LogItem struct {
	ID         uint64 `json:"id"`
	JobID      uint64 `json:"jobId"`
	JobName    string `json:"jobName"`
	Status     int8   `json:"status"`
	Message    string `json:"message"`
	StartedAt  string `json:"startedAt"`
	FinishedAt string `json:"finishedAt"`
	DurationMs int    `json:"durationMs"`
}

type ListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Status   *int8
}

type LogQuery struct {
	Page     int
	PageSize int
	JobID    uint64
	Status   *int8
}

type SaveRequest struct {
	JobName  string `json:"jobName"`
	JobCode  string `json:"jobCode"`
	CronExpr string `json:"cronExpr"`
	Handler  string `json:"handler"`
	Status   int8   `json:"status"`
	Remark   string `json:"remark"`
}

type StatusRequest struct {
	Status int8 `json:"status"`
}
