package apiresource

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

func (r *Repository) List(ctx context.Context, tenantID uint64, query ListQuery) ([]Resource, int64, error) {
	db := r.db.WithContext(ctx).Model(&Resource{}).Where("tenant_id = ?", tenantID)
	if query.Keyword != "" {
		like := "%" + query.Keyword + "%"
		db = db.Where("api_name LIKE ? OR api_path LIKE ? OR permission LIKE ?", like, like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Resource
	err := db.Order("id DESC").
		Offset((query.Page - 1) * query.PageSize).
		Limit(query.PageSize).
		Find(&rows).Error
	return rows, total, err
}

func (r *Repository) FindByID(ctx context.Context, tenantID, id uint64) (*Resource, error) {
	var row Resource
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) FindByMethodPath(ctx context.Context, tenantID uint64, method, path string) (*Resource, error) {
	var row Resource
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND http_method = ? AND api_path = ?", tenantID, method, path).
		Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) Create(ctx context.Context, row *Resource) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *Repository) Save(ctx context.Context, row *Resource) error {
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *Repository) Delete(ctx context.Context, tenantID, id uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM sys_role_api WHERE tenant_id = ? AND api_id = ?", tenantID, id).Error; err != nil {
			return err
		}
		return tx.Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&Resource{}).Error
	})
}
