package dict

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

func (r *Repository) ListTypes(ctx context.Context, tenantID uint64, query TypeListQuery) ([]Type, int64, error) {
	db := r.db.WithContext(ctx).Model(&Type{}).Where("tenant_id = ?", tenantID)
	if query.Keyword != "" {
		like := "%" + query.Keyword + "%"
		db = db.Where("dict_name LIKE ? OR dict_type LIKE ?", like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Type
	err := db.Order("id DESC").
		Offset((query.Page - 1) * query.PageSize).
		Limit(query.PageSize).
		Find(&rows).Error
	return rows, total, err
}

func (r *Repository) FindTypeByID(ctx context.Context, tenantID, id uint64) (*Type, error) {
	var row Type
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) FindTypeByCode(ctx context.Context, tenantID uint64, dictType string) (*Type, error) {
	var row Type
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND dict_type = ?", tenantID, dictType).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) CreateType(ctx context.Context, row *Type) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *Repository) SaveType(ctx context.Context, row *Type) error {
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *Repository) DeleteType(ctx context.Context, tenantID, id uint64) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&Type{}).Error
}

func (r *Repository) CountData(ctx context.Context, tenantID uint64, dictType string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&Data{}).
		Where("tenant_id = ? AND dict_type = ?", tenantID, dictType).
		Count(&count).Error
	return count, err
}

func (r *Repository) RenameDataType(ctx context.Context, tenantID uint64, oldType, newType string) error {
	return r.db.WithContext(ctx).Model(&Data{}).
		Where("tenant_id = ? AND dict_type = ?", tenantID, oldType).
		Update("dict_type", newType).Error
}

func (r *Repository) ListData(ctx context.Context, tenantID uint64, dictType string) ([]Data, error) {
	var rows []Data
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND dict_type = ?", tenantID, dictType).
		Order("sort ASC, id ASC").
		Find(&rows).Error
	return rows, err
}

func (r *Repository) ListEnabledData(ctx context.Context, tenantID uint64, dictType string) ([]Data, error) {
	var rows []Data
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND dict_type = ? AND status = 1", tenantID, dictType).
		Order("sort ASC, id ASC").
		Find(&rows).Error
	return rows, err
}

func (r *Repository) FindDataByID(ctx context.Context, tenantID, id uint64) (*Data, error) {
	var row Data
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) CreateData(ctx context.Context, row *Data) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *Repository) SaveData(ctx context.Context, row *Data) error {
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *Repository) DeleteData(ctx context.Context, tenantID, id uint64) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&Data{}).Error
}
