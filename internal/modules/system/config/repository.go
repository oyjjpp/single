package config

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

func (r *Repository) List(ctx context.Context, tenantID uint64, query ListQuery) ([]ItemRow, int64, error) {
	db := r.db.WithContext(ctx).Model(&ItemRow{}).Where("tenant_id = ?", tenantID)
	if query.Keyword != "" {
		like := "%" + query.Keyword + "%"
		db = db.Where("config_name LIKE ? OR config_key LIKE ?", like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []ItemRow
	err := db.Order("id DESC").
		Offset((query.Page - 1) * query.PageSize).
		Limit(query.PageSize).
		Find(&rows).Error
	return rows, total, err
}

func (r *Repository) FindByID(ctx context.Context, tenantID, id uint64) (*ItemRow, error) {
	var row ItemRow
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) FindByKey(ctx context.Context, tenantID uint64, key string) (*ItemRow, error) {
	var row ItemRow
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND config_key = ?", tenantID, key).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) FindTenantIDByCode(ctx context.Context, code string) (uint64, error) {
	var id uint64
	err := r.db.WithContext(ctx).Table("sys_tenant").Select("id").Where("tenant_code = ? AND status = 1", code).Scan(&id).Error
	if err != nil {
		return 0, err
	}
	if id == 0 {
		return 0, gorm.ErrRecordNotFound
	}
	return id, nil
}

func (r *Repository) Create(ctx context.Context, row *ItemRow) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *Repository) Save(ctx context.Context, row *ItemRow) error {
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *Repository) Delete(ctx context.Context, tenantID, id uint64) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&ItemRow{}).Error
}
