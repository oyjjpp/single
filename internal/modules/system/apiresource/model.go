package apiresource

import "time"

type Resource struct {
	ID          uint64    `gorm:"column:id;primaryKey"`
	TenantID    uint64    `gorm:"column:tenant_id"`
	APIName     string    `gorm:"column:api_name"`
	APIPath     string    `gorm:"column:api_path"`
	HTTPMethod  string    `gorm:"column:http_method"`
	Permission  string    `gorm:"column:permission"`
	Status      int8      `gorm:"column:status"`
	Description string    `gorm:"column:description"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (Resource) TableName() string { return "sys_api_resource" }

type Item struct {
	ID          uint64 `json:"id"`
	APIName     string `json:"apiName"`
	APIPath     string `json:"apiPath"`
	HTTPMethod  string `json:"httpMethod"`
	Permission  string `json:"permission"`
	Status      int8   `json:"status"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}

type ListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Status   *int8
}

type SaveRequest struct {
	APIName     string `json:"apiName"`
	APIPath     string `json:"apiPath"`
	HTTPMethod  string `json:"httpMethod"`
	Permission  string `json:"permission"`
	Status      *int8  `json:"status"`
	Description string `json:"description"`
}
