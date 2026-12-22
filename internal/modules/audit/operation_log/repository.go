package operation_log

import (
	"context"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, tenantID uint64, query ListQuery) ([]Log, int64, error) {
	db := r.db.WithContext(ctx).Model(&Log{}).Where("tenant_id = ?", tenantID)
	if query.Keyword != "" {
		like := "%" + query.Keyword + "%"
		db = db.Where("username LIKE ? OR path LIKE ? OR request_summary LIKE ?", like, like, like)
	}
	if query.Module != "" {
		db = db.Where("module = ?", query.Module)
	}
	if query.Success != nil {
		db = db.Where("success = ?", *query.Success)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Log
	err := db.Order("id DESC").
		Offset((query.Page - 1) * query.PageSize).
		Limit(query.PageSize).
		Find(&rows).Error
	return rows, total, err
}
