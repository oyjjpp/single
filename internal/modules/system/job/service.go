package job

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

var jobCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)

type Reloader interface {
	Reload(ctx context.Context) error
}

type Service struct {
	repo     *Repository
	handlers map[string]HandlerFunc
	reload   Reloader
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo, handlers: builtinHandlers(repo)}
}

func (s *Service) SetReloader(reloader Reloader) {
	s.reload = reloader
}

func (s *Service) List(ctx context.Context, principal auth.Principal, query ListQuery) (*response.PageResult[Item], error) {
	query.Page, query.PageSize = response.NormalizePage(query.Page, query.PageSize)
	rows, total, err := s.repo.List(ctx, principal.TenantID, query)
	if err != nil {
		return nil, err
	}
	list := make([]Item, 0, len(rows))
	for _, row := range rows {
		list = append(list, toItem(row))
	}
	return &response.PageResult[Item]{List: list, Total: total, Page: query.Page, PageSize: query.PageSize}, nil
}

func (s *Service) ListLogs(ctx context.Context, principal auth.Principal, query LogQuery) (*response.PageResult[LogItem], error) {
	query.Page, query.PageSize = response.NormalizePage(query.Page, query.PageSize)
	rows, total, err := s.repo.ListLogs(ctx, principal.TenantID, query)
	if err != nil {
		return nil, err
	}
	list := make([]LogItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, toLogItem(row))
	}
	return &response.PageResult[LogItem]{List: list, Total: total, Page: query.Page, PageSize: query.PageSize}, nil
}

func (s *Service) Create(ctx context.Context, principal auth.Principal, req SaveRequest) (*Item, error) {
	row, err := normalize(principal.TenantID, req)
	if err != nil {
		return nil, err
	}
	if _, findErr := s.repo.FindByCode(ctx, principal.TenantID, row.JobCode); findErr == nil {
		return nil, apperrors.Conflict("任务编码已存在")
	} else if !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return nil, findErr
	}
	if err := s.repo.Create(ctx, row); err != nil {
		return nil, err
	}
	s.reloadQuietly(ctx)
	item := toItem(*row)
	return &item, nil
}

func (s *Service) Update(ctx context.Context, principal auth.Principal, id uint64, req SaveRequest) (*Item, error) {
	row, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	next, err := normalize(principal.TenantID, req)
	if err != nil {
		return nil, err
	}
	if next.JobCode != row.JobCode {
		if _, findErr := s.repo.FindByCode(ctx, principal.TenantID, next.JobCode); findErr == nil {
			return nil, apperrors.Conflict("任务编码已存在")
		} else if !errors.Is(findErr, gorm.ErrRecordNotFound) {
			return nil, findErr
		}
	}
	row.JobName = next.JobName
	row.JobCode = next.JobCode
	row.CronExpr = next.CronExpr
	row.Handler = next.Handler
	row.Status = next.Status
	row.Remark = next.Remark
	if err := s.repo.Save(ctx, row); err != nil {
		return nil, err
	}
	s.reloadQuietly(ctx)
	item := toItem(*row)
	return &item, nil
}

func (s *Service) UpdateStatus(ctx context.Context, principal auth.Principal, id uint64, status int8) (*Item, error) {
	if status != StatusDisabled && status != StatusEnabled {
		return nil, apperrors.BadRequest("任务状态不正确")
	}
	row, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	row.Status = status
	if err := s.repo.Save(ctx, row); err != nil {
		return nil, err
	}
	s.reloadQuietly(ctx)
	item := toItem(*row)
	return &item, nil
}

func (s *Service) Delete(ctx context.Context, principal auth.Principal, id uint64) error {
	if _, err := s.repo.FindByID(ctx, principal.TenantID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}
	if err := s.repo.Delete(ctx, principal.TenantID, id); err != nil {
		return err
	}
	s.reloadQuietly(ctx)
	return nil
}

func (s *Service) RunNow(ctx context.Context, principal auth.Principal, id uint64) (*LogItem, error) {
	row, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	logRow := s.execute(ctx, *row)
	item := toLogItem(logRow)
	return &item, nil
}

func (s *Service) execute(ctx context.Context, row Row) LogRow {
	started := time.Now()
	logRow := LogRow{
		TenantID:  row.TenantID,
		JobID:     row.ID,
		JobName:   row.JobName,
		StartedAt: started,
	}
	handler, ok := s.handlers[row.Handler]
	if !ok {
		logRow.Status = LogFailed
		logRow.Message = "未登记的任务处理器"
	} else {
		message, err := handler(ctx, row)
		if err != nil {
			logRow.Status = LogFailed
			logRow.Message = err.Error()
		} else {
			logRow.Status = LogSuccess
			logRow.Message = message
		}
	}
	finished := time.Now()
	logRow.FinishedAt = &finished
	logRow.DurationMs = int(finished.Sub(started).Milliseconds())
	_ = s.repo.CreateLog(ctx, &logRow)
	_ = s.repo.TouchLastRun(ctx, row.ID, finished)
	return logRow
}

func (s *Service) reloadQuietly(ctx context.Context) {
	if s.reload != nil {
		_ = s.reload.Reload(ctx)
	}
}

func normalize(tenantID uint64, req SaveRequest) (*Row, error) {
	name := strings.TrimSpace(req.JobName)
	code := strings.ToLower(strings.TrimSpace(req.JobCode))
	expr := strings.TrimSpace(req.CronExpr)
	handler := strings.TrimSpace(req.Handler)
	if name == "" {
		return nil, apperrors.BadRequest("任务名称不能为空")
	}
	if !jobCodePattern.MatchString(code) {
		return nil, apperrors.BadRequest("任务编码需以字母开头，仅含小写字母、数字和下划线")
	}
	if _, err := cron.ParseStandard(expr); err != nil {
		return nil, apperrors.BadRequest("Cron 表达式不正确")
	}
	if handler == "" {
		return nil, apperrors.BadRequest("请选择任务处理器")
	}
	known := false
	for _, item := range KnownHandlers() {
		if item == handler {
			known = true
			break
		}
	}
	if !known {
		return nil, apperrors.BadRequest("任务处理器不存在")
	}
	status := req.Status
	if status != StatusDisabled && status != StatusEnabled {
		status = StatusDisabled
	}
	return &Row{
		TenantID: tenantID,
		JobName:  name,
		JobCode:  code,
		CronExpr: expr,
		Handler:  handler,
		Status:   status,
		Remark:   strings.TrimSpace(req.Remark),
	}, nil
}

func toItem(row Row) Item {
	item := Item{
		ID:        row.ID,
		JobName:   row.JobName,
		JobCode:   row.JobCode,
		CronExpr:  row.CronExpr,
		Handler:   row.Handler,
		Status:    row.Status,
		Remark:    row.Remark,
		CreatedAt: row.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	if row.LastRunAt != nil {
		item.LastRunAt = row.LastRunAt.Format("2006-01-02 15:04:05")
	}
	return item
}

func toLogItem(row LogRow) LogItem {
	item := LogItem{
		ID:         row.ID,
		JobID:      row.JobID,
		JobName:    row.JobName,
		Status:     row.Status,
		Message:    row.Message,
		StartedAt:  row.StartedAt.Format("2006-01-02 15:04:05"),
		DurationMs: row.DurationMs,
	}
	if row.FinishedAt != nil {
		item.FinishedAt = row.FinishedAt.Format("2006-01-02 15:04:05")
	}
	return item
}
