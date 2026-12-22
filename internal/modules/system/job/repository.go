package job

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, tenantID uint64, query ListQuery) ([]Row, int64, error) {
	db := r.db.WithContext(ctx).Model(&Row{}).Where("tenant_id = ?", tenantID)
	if query.Keyword != "" {
		like := "%" + query.Keyword + "%"
		db = db.Where("job_name LIKE ? OR job_code LIKE ?", like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Row
	err := db.Order("id DESC").
		Offset((query.Page - 1) * query.PageSize).
		Limit(query.PageSize).
		Find(&rows).Error
	return rows, total, err
}

func (r *Repository) ListEnabled(ctx context.Context) ([]Row, error) {
	var rows []Row
	err := r.db.WithContext(ctx).Where("status = ?", StatusEnabled).Find(&rows).Error
	return rows, err
}

func (r *Repository) FindByID(ctx context.Context, tenantID, id uint64) (*Row, error) {
	var row Row
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) FindByCode(ctx context.Context, tenantID uint64, code string) (*Row, error) {
	var row Row
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND job_code = ?", tenantID, code).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) Create(ctx context.Context, row *Row) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *Repository) Save(ctx context.Context, row *Row) error {
	return r.db.WithContext(ctx).Save(row).Error
}

func (r *Repository) Delete(ctx context.Context, tenantID, id uint64) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&Row{}).Error
}

func (r *Repository) TouchLastRun(ctx context.Context, id uint64, at time.Time) error {
	return r.db.WithContext(ctx).Model(&Row{}).Where("id = ?", id).Update("last_run_at", at).Error
}

func (r *Repository) CreateLog(ctx context.Context, row *LogRow) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *Repository) ListLogs(ctx context.Context, tenantID uint64, query LogQuery) ([]LogRow, int64, error) {
	db := r.db.WithContext(ctx).Model(&LogRow{}).Where("tenant_id = ?", tenantID)
	if query.JobID > 0 {
		db = db.Where("job_id = ?", query.JobID)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []LogRow
	err := db.Order("id DESC").
		Offset((query.Page - 1) * query.PageSize).
		Limit(query.PageSize).
		Find(&rows).Error
	return rows, total, err
}

func (r *Repository) DeleteLogsBefore(ctx context.Context, before time.Time) error {
	return r.db.WithContext(ctx).Where("started_at < ?", before).Delete(&LogRow{}).Error
}
