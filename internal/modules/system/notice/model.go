package notice

import "time"

const (
	TypeNotice       int8 = 1
	TypeAnnouncement int8 = 2
	StatusDraft      int8 = 0
	StatusPublished  int8 = 1
)

type Row struct {
	ID          uint64     `gorm:"column:id;primaryKey"`
	TenantID    uint64     `gorm:"column:tenant_id"`
	Title       string     `gorm:"column:title"`
	Content     string     `gorm:"column:content"`
	NoticeType  int8       `gorm:"column:notice_type"`
	Status      int8       `gorm:"column:status"`
	CreatedBy   uint64     `gorm:"column:created_by"`
	PublishedAt *time.Time `gorm:"column:published_at"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`
}

func (Row) TableName() string { return "sys_notice" }

type Item struct {
	ID          uint64 `json:"id"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	NoticeType  int8   `json:"noticeType"`
	Status      int8   `json:"status"`
	CreatedBy   uint64 `json:"createdBy"`
	PublishedAt string `json:"publishedAt"`
	CreatedAt   string `json:"createdAt"`
}

type ListQuery struct {
	Page       int
	PageSize   int
	Keyword    string
	Status     *int8
	NoticeType *int8
}

type SaveRequest struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	NoticeType int8   `json:"noticeType"`
	Status     int8   `json:"status"`
}

type StatusRequest struct {
	Status int8 `json:"status"`
}
