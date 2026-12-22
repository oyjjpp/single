package login_log

import (
	"context"
	"time"

	"admin-system/internal/platform/auth"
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
	list := make([]Item, 0, len(rows))
	for _, row := range rows {
		list = append(list, Item{
			ID:         row.ID,
			UserID:     row.UserID,
			Username:   row.Username,
			Success:    row.Success == 1,
			IP:         row.IP,
			UserAgent:  row.UserAgent,
			FailReason: row.FailReason,
			CreatedAt:  row.CreatedAt.Format(time.DateTime),
		})
	}
	return &response.PageResult[Item]{List: list, Total: total, Page: query.Page, PageSize: query.PageSize}, nil
}
