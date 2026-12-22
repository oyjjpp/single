package notice

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, principal auth.Principal, query ListQuery) (*response.PageResult[Item], error) {
	query.Page, query.PageSize = response.NormalizePage(query.Page, query.PageSize)
	rows, total, err := s.repo.List(ctx, principal.TenantID, query)
	if err != nil {
		return nil, err
	}
	return &response.PageResult[Item]{List: toItems(rows), Total: total, Page: query.Page, PageSize: query.PageSize}, nil
}

func (s *Service) Published(ctx context.Context, principal auth.Principal) ([]Item, error) {
	rows, err := s.repo.ListPublished(ctx, principal.TenantID, 8)
	if err != nil {
		return nil, err
	}
	return toItems(rows), nil
}

func (s *Service) Create(ctx context.Context, principal auth.Principal, req SaveRequest) (*Item, error) {
	row, err := normalize(principal, req)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, row); err != nil {
		return nil, err
	}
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
	next, err := normalize(principal, req)
	if err != nil {
		return nil, err
	}
	row.Title = next.Title
	row.Content = next.Content
	row.NoticeType = next.NoticeType
	row.Status = next.Status
	row.PublishedAt = next.PublishedAt
	if err := s.repo.Save(ctx, row); err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (s *Service) UpdateStatus(ctx context.Context, principal auth.Principal, id uint64, status int8) (*Item, error) {
	if status != StatusDraft && status != StatusPublished {
		return nil, apperrors.BadRequest("公告状态不正确")
	}
	row, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	row.Status = status
	if status == StatusPublished {
		now := time.Now()
		row.PublishedAt = &now
	}
	if err := s.repo.Save(ctx, row); err != nil {
		return nil, err
	}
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
	return s.repo.Delete(ctx, principal.TenantID, id)
}

func normalize(principal auth.Principal, req SaveRequest) (*Row, error) {
	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	if title == "" {
		return nil, apperrors.BadRequest("标题不能为空")
	}
	if content == "" {
		return nil, apperrors.BadRequest("内容不能为空")
	}
	noticeType := req.NoticeType
	if noticeType != TypeNotice && noticeType != TypeAnnouncement {
		noticeType = TypeNotice
	}
	status := req.Status
	if status != StatusDraft && status != StatusPublished {
		status = StatusDraft
	}
	row := &Row{
		TenantID:   principal.TenantID,
		Title:      title,
		Content:    content,
		NoticeType: noticeType,
		Status:     status,
		CreatedBy:  principal.UserID,
	}
	if status == StatusPublished {
		now := time.Now()
		row.PublishedAt = &now
	}
	return row, nil
}

func toItems(rows []Row) []Item {
	list := make([]Item, 0, len(rows))
	for _, row := range rows {
		list = append(list, toItem(row))
	}
	return list
}

func toItem(row Row) Item {
	item := Item{
		ID:         row.ID,
		Title:      row.Title,
		Content:    row.Content,
		NoticeType: row.NoticeType,
		Status:     row.Status,
		CreatedBy:  row.CreatedBy,
		CreatedAt:  row.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	if row.PublishedAt != nil {
		item.PublishedAt = row.PublishedAt.Format("2006-01-02 15:04:05")
	}
	return item
}
