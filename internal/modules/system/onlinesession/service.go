package onlinesession

import (
	"context"
	"sort"
	"strings"

	"admin-system/internal/platform/auth"
	"admin-system/internal/platform/session"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

type Service struct {
	repo     *Repository
	sessions *session.Store
}

func NewService(repo *Repository, sessions *session.Store) *Service {
	return &Service{repo: repo, sessions: sessions}
}

func (s *Service) List(ctx context.Context, principal auth.Principal, query ListQuery) (*response.PageResult[Item], error) {
	query.Page, query.PageSize = response.NormalizePage(query.Page, query.PageSize)
	rows, err := s.sessions.ListByTenant(ctx, principal.TenantID)
	if err != nil {
		return nil, err
	}

	missing := make([]uint64, 0)
	seen := map[uint64]struct{}{}
	for _, row := range rows {
		if row.Username == "" {
			if _, ok := seen[row.UserID]; !ok {
				seen[row.UserID] = struct{}{}
				missing = append(missing, row.UserID)
			}
		}
	}
	usernames, err := s.repo.UsernamesByIDs(ctx, principal.TenantID, missing)
	if err != nil {
		return nil, err
	}

	keyword := strings.ToLower(strings.TrimSpace(query.Keyword))
	filtered := make([]Item, 0, len(rows))
	for _, row := range rows {
		username := row.Username
		if username == "" {
			username = usernames[row.UserID]
		}
		item := Item{
			SessionID: row.SessionID,
			UserID:    row.UserID,
			Username:  username,
			IP:        row.IP,
			UserAgent: row.UserAgent,
			LoginAt:   row.LoginAt,
			ExpiresIn: row.ExpiresIn,
			Current:   row.UserID == principal.UserID && row.SessionID == principal.SessionID,
		}
		if keyword != "" {
			haystack := strings.ToLower(item.Username + " " + item.IP + " " + item.UserAgent)
			if !strings.Contains(haystack, keyword) {
				continue
			}
		}
		filtered = append(filtered, item)
	}

	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].LoginAt == filtered[j].LoginAt {
			return filtered[i].SessionID > filtered[j].SessionID
		}
		return filtered[i].LoginAt > filtered[j].LoginAt
	})

	total := int64(len(filtered))
	start := (query.Page - 1) * query.PageSize
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + query.PageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	return &response.PageResult[Item]{
		List:     filtered[start:end],
		Total:    total,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

func (s *Service) Kick(ctx context.Context, principal auth.Principal, userID uint64, sessionID string) error {
	if userID == 0 || strings.TrimSpace(sessionID) == "" {
		return apperrors.BadRequest("会话参数不正确")
	}
	if _, err := s.sessions.Get(ctx, principal.TenantID, userID, sessionID); err != nil {
		return apperrors.NotFound("会话不存在")
	}
	return s.sessions.Delete(ctx, principal.TenantID, userID, sessionID)
}
