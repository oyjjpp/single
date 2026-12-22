package department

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

func (r *Repository) List(ctx context.Context, tenantID uint64) ([]Department, error) {
	var rows []Department
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("sort ASC, id ASC").
		Find(&rows).Error
	return rows, err
}

func (r *Repository) FindByID(ctx context.Context, tenantID, id uint64) (*Department, error) {
	var row Department
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) Create(ctx context.Context, row *Department) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *Repository) Save(ctx context.Context, row *Department) error {
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *Repository) CountChildren(ctx context.Context, tenantID, parentID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&Department{}).
		Where("tenant_id = ? AND parent_id = ?", tenantID, parentID).
		Count(&count).Error
	return count, err
}

func (r *Repository) CountUsers(ctx context.Context, tenantID, deptID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("sys_admin_user").
		Where("tenant_id = ? AND dept_id = ? AND deleted_at IS NULL", tenantID, deptID).
		Count(&count).Error
	return count, err
}

func (r *Repository) Delete(ctx context.Context, tenantID, id uint64) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&Department{}).Error
}
