package config

import "time"

type ItemRow struct {
	ID          uint64    `gorm:"column:id;primaryKey"`
	TenantID    uint64    `gorm:"column:tenant_id"`
	ConfigName  string    `gorm:"column:config_name"`
	ConfigKey   string    `gorm:"column:config_key"`
	ConfigValue string    `gorm:"column:config_value"`
	Remark      string    `gorm:"column:remark"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (ItemRow) TableName() string { return "sys_config" }

type Item struct {
	ID          uint64 `json:"id"`
	ConfigName  string `json:"configName"`
	ConfigKey   string `json:"configKey"`
	ConfigValue string `json:"configValue"`
	Remark      string `json:"remark"`
	CreatedAt   string `json:"createdAt"`
}

type ListQuery struct {
	Page     int
	PageSize int
	Keyword  string
}

type SaveRequest struct {
	ConfigName  string `json:"configName"`
	ConfigKey   string `json:"configKey"`
	ConfigValue string `json:"configValue"`
	Remark      string `json:"remark"`
}
