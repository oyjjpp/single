package dict

import "time"

type Type struct {
	ID        uint64    `gorm:"column:id;primaryKey"`
	TenantID  uint64    `gorm:"column:tenant_id"`
	DictName  string    `gorm:"column:dict_name"`
	DictType  string    `gorm:"column:dict_type"`
	Status    int8      `gorm:"column:status"`
	Remark    string    `gorm:"column:remark"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (Type) TableName() string { return "sys_dict_type" }

type Data struct {
	ID        uint64    `gorm:"column:id;primaryKey"`
	TenantID  uint64    `gorm:"column:tenant_id"`
	DictType  string    `gorm:"column:dict_type"`
	DictLabel string    `gorm:"column:dict_label"`
	DictValue string    `gorm:"column:dict_value"`
	Sort      int       `gorm:"column:sort"`
	Status    int8      `gorm:"column:status"`
	Remark    string    `gorm:"column:remark"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (Data) TableName() string { return "sys_dict_data" }

type TypeItem struct {
	ID        uint64 `json:"id"`
	DictName  string `json:"dictName"`
	DictType  string `json:"dictType"`
	Status    int8   `json:"status"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"createdAt"`
}

type DataItem struct {
	ID        uint64 `json:"id"`
	DictType  string `json:"dictType"`
	DictLabel string `json:"dictLabel"`
	DictValue string `json:"dictValue"`
	Sort      int    `json:"sort"`
	Status    int8   `json:"status"`
	Remark    string `json:"remark"`
}

type OptionItem struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type TypeListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Status   *int8
}

type TypeSaveRequest struct {
	DictName string `json:"dictName"`
	DictType string `json:"dictType"`
	Status   *int8  `json:"status"`
	Remark   string `json:"remark"`
}

type DataSaveRequest struct {
	DictType  string `json:"dictType"`
	DictLabel string `json:"dictLabel"`
	DictValue string `json:"dictValue"`
	Sort      int    `json:"sort"`
	Status    *int8  `json:"status"`
	Remark    string `json:"remark"`
}
