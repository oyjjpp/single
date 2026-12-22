package onlinesession

import (
	"context"

	"gorm.io/gorm"
)

type userRow struct {
	ID       uint64
	Username string
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) UsernamesByIDs(ctx context.Context, tenantID uint64, ids []uint64) (map[uint64]string, error) {
	result := make(map[uint64]string, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []userRow
	err := r.db.WithContext(ctx).
		Table("sys_admin_user").
		Select("id, username").
		Where("tenant_id = ? AND id IN ? AND deleted_at IS NULL", tenantID, ids).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ID] = row.Username
	}
	return result, nil
}
