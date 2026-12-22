package menu

import (
	"context"
	"encoding/json"
	"time"

	"admin-system/internal/platform/auth"
	"admin-system/internal/platform/cache"
	"admin-system/internal/shared/constants"
)

const menuCacheTTL = 10 * time.Minute

type Service struct {
	repo  *Repository
	cache *cache.Client
}

func NewService(repo *Repository, cacheClient *cache.Client) *Service {
	return &Service{repo: repo, cache: cacheClient}
}

func (s *Service) CurrentUserTree(ctx context.Context, principal auth.Principal) ([]Item, error) {
	cacheKey := cache.MenusKey(principal.TenantID, principal.UserID)
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
		var items []Item
		if json.Unmarshal([]byte(cached), &items) == nil {
			return items, nil
		}
	}

	var (
		menus []Menu
		err   error
	)
	if principal.IsSuper {
		menus, err = s.repo.ListEnabled(ctx, principal.TenantID)
	} else {
		menus, err = s.repo.ListEnabledByUser(ctx, principal.TenantID, principal.UserID)
	}
	if err != nil {
		return nil, err
	}

	tree := buildTree(filterNav(menus), 0)
	if payload, marshalErr := json.Marshal(tree); marshalErr == nil {
		_ = s.cache.Set(ctx, cacheKey, string(payload), menuCacheTTL)
	}
	return tree, nil
}

func filterNav(menus []Menu) []Menu {
	result := make([]Menu, 0, len(menus))
	for _, item := range menus {
		if item.MenuType == constants.MenuTypeButton {
			continue
		}
		if item.Visible != 1 {
			continue
		}
		result = append(result, item)
	}
	return result
}

func buildTree(menus []Menu, parentID uint64) []Item {
	items := make([]Item, 0)
	for _, menu := range menus {
		if menu.ParentID != parentID {
			continue
		}
		item := Item{
			ID:         menu.ID,
			Name:       menu.MenuName,
			Type:       menu.MenuType,
			Path:       menu.RoutePath,
			RouteName:  menu.RouteName,
			Component:  menu.Component,
			Permission: menu.Permission,
			Icon:       menu.Icon,
			Visible:    menu.Visible == 1,
			KeepAlive:  menu.KeepAlive == 1,
			External:   menu.IsExternal == 1,
			Children:   buildTree(menus, menu.ID),
		}
		items = append(items, item)
	}
	return items
}
