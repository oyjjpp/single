package file

import "time"

type File struct {
	ID           uint64    `gorm:"column:id;primaryKey"`
	TenantID     uint64    `gorm:"column:tenant_id"`
	OriginalName string    `gorm:"column:original_name"`
	StorageKey   string    `gorm:"column:storage_key"`
	ContentType  string    `gorm:"column:content_type"`
	SizeBytes    int64     `gorm:"column:size_bytes"`
	CreatedBy    uint64    `gorm:"column:created_by"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

func (File) TableName() string { return "sys_file" }

type Item struct {
	ID           uint64 `json:"id"`
	OriginalName string `json:"originalName"`
	ContentType  string `json:"contentType"`
	SizeBytes    int64  `json:"sizeBytes"`
	CreatedBy    uint64 `json:"createdBy"`
	CreatedAt    string `json:"createdAt"`
	URL          string `json:"url"`
}

type ListQuery struct {
	Page     int
	PageSize int
	Keyword  string
}
