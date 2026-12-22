package menu

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	"admin-system/internal/platform/cache"
	"admin-system/internal/platform/permission"
	"admin-system/internal/shared/constants"
	apperrors "admin-system/internal/shared/errors"
)

const menuCacheTTL = 10 * time.Minute

type Service struct {
	repo       *Repository
	cache      *cache.Client
	permission *permission.Service
}

func NewService(repo *Repository, cacheClient *cache.Client, permissionService *permission.Service) *Service {
	return &Service{repo: repo, cache: cacheClient, permission: permissionService}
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

func (s *Service) AdminTree(ctx context.Context, principal auth.Principal) ([]AdminItem, error) {
	menus, err := s.repo.ListAll(ctx, principal.TenantID)
	if err != nil {
		return nil, err
	}
	return buildAdminTree(menus, 0), nil
}

func (s *Service) Create(ctx context.Context, principal auth.Principal, req SaveRequest) (*AdminItem, error) {
	if err := s.validate(ctx, principal.TenantID, 0, req); err != nil {
		return nil, err
	}
	menu := fromRequest(principal.TenantID, req)
	if err := s.repo.Create(ctx, menu); err != nil {
		return nil, err
	}
	_ = s.permission.InvalidateTenant(ctx, principal.TenantID)
	item := toAdminItem(*menu)
	return &item, nil
}

func (s *Service) Update(ctx context.Context, principal auth.Principal, id uint64, req SaveRequest) (*AdminItem, error) {
	menu, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		return nil, wrapNotFound(err)
	}
	if err := s.validate(ctx, principal.TenantID, id, req); err != nil {
		return nil, err
	}

	updated := fromRequest(principal.TenantID, req)
	menu.ParentID = updated.ParentID
	menu.MenuName = updated.MenuName
	menu.MenuType = updated.MenuType
	menu.RouteName = updated.RouteName
	menu.RoutePath = updated.RoutePath
	menu.Component = updated.Component
	menu.Permission = updated.Permission
	menu.Icon = updated.Icon
	menu.Sort = updated.Sort
	menu.Visible = updated.Visible
	menu.Status = updated.Status
	menu.KeepAlive = updated.KeepAlive
	menu.IsExternal = updated.IsExternal
	if err := s.repo.Save(ctx, menu); err != nil {
		return nil, err
	}
	_ = s.permission.InvalidateTenant(ctx, principal.TenantID)
	item := toAdminItem(*menu)
	return &item, nil
}

func (s *Service) Delete(ctx context.Context, principal auth.Principal, id uint64) error {
	if _, err := s.repo.FindByID(ctx, principal.TenantID, id); err != nil {
		return wrapNotFound(err)
	}
	count, err := s.repo.CountChildren(ctx, principal.TenantID, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return apperrors.Conflict("请先删除子菜单")
	}
	if err := s.repo.Delete(ctx, principal.TenantID, id); err != nil {
		return err
	}
	return s.permission.InvalidateTenant(ctx, principal.TenantID)
}

func (s *Service) Sort(ctx context.Context, principal auth.Principal, items []SortItem) error {
	if len(items) == 0 {
		return apperrors.ErrBadRequest
	}
	if err := s.repo.UpdateSort(ctx, principal.TenantID, items); err != nil {
		return err
	}
	return s.permission.InvalidateTenant(ctx, principal.TenantID)
}

func (s *Service) validate(ctx context.Context, tenantID, currentID uint64, req SaveRequest) error {
	if strings.TrimSpace(req.MenuName) == "" {
		return apperrors.BadRequest("菜单名称不能为空")
	}
	if req.MenuType < constants.MenuTypeDirectory || req.MenuType > constants.MenuTypeButton {
		return apperrors.BadRequest("菜单类型不正确")
	}
	if req.ParentID == 0 {
		return nil
	}
	if req.ParentID == currentID {
		return apperrors.BadRequest("上级菜单不能是自己")
	}
	if _, err := s.repo.FindByID(ctx, tenantID, req.ParentID); err != nil {
		return wrapNotFound(err)
	}
	return nil
}

func fromRequest(tenantID uint64, req SaveRequest) *Menu {
	visible := int8(1)
	if req.Visible != nil && !*req.Visible {
		visible = 0
	}
	status := constants.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	keepAlive := int8(0)
	if req.KeepAlive != nil && *req.KeepAlive {
		keepAlive = 1
	}
	external := int8(0)
	if req.External != nil && *req.External {
		external = 1
	}
	return &Menu{
		TenantID:   tenantID,
		ParentID:   req.ParentID,
		MenuName:   strings.TrimSpace(req.MenuName),
		MenuType:   req.MenuType,
		RouteName:  req.RouteName,
		RoutePath:  req.RoutePath,
		Component:  req.Component,
		Permission: req.Permission,
		Icon:       req.Icon,
		Sort:       req.Sort,
		Visible:    visible,
		Status:     status,
		KeepAlive:  keepAlive,
		IsExternal: external,
	}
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

func buildAdminTree(menus []Menu, parentID uint64) []AdminItem {
	items := make([]AdminItem, 0)
	for _, menu := range menus {
		if menu.ParentID != parentID {
			continue
		}
		item := toAdminItem(menu)
		item.Children = buildAdminTree(menus, menu.ID)
		items = append(items, item)
	}
	return items
}

func toAdminItem(menu Menu) AdminItem {
	return AdminItem{
		ID:         menu.ID,
		ParentID:   menu.ParentID,
		Name:       menu.MenuName,
		Type:       menu.MenuType,
		Path:       menu.RoutePath,
		RouteName:  menu.RouteName,
		Component:  menu.Component,
		Permission: menu.Permission,
		Icon:       menu.Icon,
		Sort:       menu.Sort,
		Visible:    menu.Visible == 1,
		Status:     menu.Status,
		KeepAlive:  menu.KeepAlive == 1,
		External:   menu.IsExternal == 1,
	}
}

func wrapNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperrors.NotFound("菜单不存在")
	}
	return err
}
