package user

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	platformauth "admin-system/internal/platform/auth"
	"admin-system/internal/platform/permission"
	"admin-system/internal/platform/session"
	"admin-system/internal/shared/constants"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

type Service struct {
	repo       *Repository
	permission *permission.Service
	sessions   *session.Store
}

func NewService(repo *Repository, permissionService *permission.Service, sessions *session.Store) *Service {
	return &Service{repo: repo, permission: permissionService, sessions: sessions}
}

func (s *Service) List(ctx context.Context, principal platformauth.Principal, query ListQuery) (*response.PageResult[Item], error) {
	query.Page, query.PageSize = response.NormalizePage(query.Page, query.PageSize)
	scope, err := s.permission.ResolveDataScope(ctx, principal)
	if err != nil {
		return nil, err
	}
	users, total, err := s.repo.List(ctx, query, scope)
	if err != nil {
		return nil, err
	}

	ids := make([]uint64, 0, len(users))
	for _, item := range users {
		ids = append(ids, item.ID)
	}
	roleMap, err := s.repo.ListRolesByUserIDs(ctx, principal.TenantID, ids)
	if err != nil {
		return nil, err
	}

	list := make([]Item, 0, len(users))
	for _, item := range users {
		list = append(list, toItem(item, roleMap[item.ID]))
	}
	return &response.PageResult[Item]{List: list, Total: total, Page: query.Page, PageSize: query.PageSize}, nil
}

func (s *Service) ExportCSV(ctx context.Context, principal platformauth.Principal, query ListQuery) ([]byte, error) {
	scope, err := s.permission.ResolveDataScope(ctx, principal)
	if err != nil {
		return nil, err
	}
	users, err := s.repo.ListAll(ctx, query, scope, 5000)
	if err != nil {
		return nil, err
	}
	ids := make([]uint64, 0, len(users))
	for _, item := range users {
		ids = append(ids, item.ID)
	}
	roleMap, err := s.repo.ListRolesByUserIDs(ctx, principal.TenantID, ids)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(&buf)
	_ = writer.Write([]string{"username", "nickname", "mobile", "email", "deptId", "status", "roles", "createdAt"})
	for _, user := range users {
		item := toItem(user, roleMap[user.ID])
		_ = writer.Write([]string{
			item.Username,
			item.Nickname,
			item.Mobile,
			item.Email,
			strconv.FormatUint(item.DeptID, 10),
			strconv.Itoa(int(item.Status)),
			strings.Join(item.RoleNames, "|"),
			item.CreatedAt,
		})
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Service) ImportTemplate() []byte {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(&buf)
	_ = writer.Write([]string{"username", "password", "nickname", "mobile", "email", "deptId", "status"})
	_ = writer.Write([]string{"demo", "Passw0rd", "演示用户", "", "", "1", "1"})
	writer.Flush()
	return buf.Bytes()
}

type ImportResult struct {
	Success int      `json:"success"`
	Failed  int      `json:"failed"`
	Errors  []string `json:"errors"`
}

func (s *Service) ImportCSV(ctx context.Context, principal platformauth.Principal, reader io.Reader) (*ImportResult, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, apperrors.BadRequest("CSV 解析失败")
	}
	if len(records) == 0 {
		return nil, apperrors.BadRequest("CSV 内容为空")
	}
	start := 0
	if looksLikeHeader(records[0]) {
		start = 1
	}
	if len(records)-start > 1000 {
		return nil, apperrors.BadRequest("单次最多导入 1000 行")
	}

	result := &ImportResult{Errors: make([]string, 0)}
	for i := start; i < len(records); i++ {
		row := records[i]
		line := i + 1
		if isEmptyRow(row) {
			continue
		}
		req, parseErr := parseImportRow(row)
		if parseErr != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第 %d 行：%s", line, parseErr.Error()))
			continue
		}
		if _, createErr := s.Create(ctx, principal, req); createErr != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第 %d 行：%s", line, createErr.Error()))
			continue
		}
		result.Success++
	}
	return result, nil
}

func looksLikeHeader(row []string) bool {
	if len(row) == 0 {
		return false
	}
	return strings.EqualFold(strings.TrimPrefix(strings.TrimSpace(row[0]), "\ufeff"), "username")
}

func isEmptyRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func parseImportRow(row []string) (SaveRequest, error) {
	cell := func(idx int) string {
		if idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}
	username := cell(0)
	password := cell(1)
	if username == "" || password == "" {
		return SaveRequest{}, fmt.Errorf("用户名和密码不能为空")
	}
	var deptID uint64
	if raw := cell(5); raw != "" {
		parsed, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return SaveRequest{}, fmt.Errorf("部门 ID 不正确")
		}
		deptID = parsed
	}
	status := constants.StatusEnabled
	if raw := cell(6); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || (parsed != 0 && parsed != 1) {
			return SaveRequest{}, fmt.Errorf("状态只能是 0 或 1")
		}
		value := int8(parsed)
		return SaveRequest{
			Username: username,
			Password: password,
			Nickname: cell(2),
			Mobile:   cell(3),
			Email:    cell(4),
			DeptID:   deptID,
			Status:   &value,
		}, nil
	}
	return SaveRequest{
		Username: username,
		Password: password,
		Nickname: cell(2),
		Mobile:   cell(3),
		Email:    cell(4),
		DeptID:   deptID,
		Status:   &status,
	}, nil
}

func (s *Service) Detail(ctx context.Context, principal platformauth.Principal, id uint64) (*Item, error) {
	user, err := s.visibleUser(ctx, principal, id)
	if err != nil {
		return nil, err
	}
	roleMap, err := s.repo.ListRolesByUserIDs(ctx, principal.TenantID, []uint64{id})
	if err != nil {
		return nil, err
	}
	item := toItem(*user, roleMap[id])
	return &item, nil
}

func (s *Service) Create(ctx context.Context, principal platformauth.Principal, req SaveRequest) (*Item, error) {
	if err := validateSave(req, true); err != nil {
		return nil, err
	}
	if _, err := s.repo.FindByUsername(ctx, principal.TenantID, req.Username); err == nil {
		return nil, apperrors.Conflict("用户名已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err := s.ensureDeptAndRoles(ctx, principal, req.DeptID, req.RoleIDs); err != nil {
		return nil, err
	}

	hashed, err := platformauth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	status := constants.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	user := &AdminUser{
		TenantID: principal.TenantID,
		DeptID:   req.DeptID,
		Username: strings.TrimSpace(req.Username),
		Password: hashed,
		Nickname: defaultNickname(req),
		Mobile:   req.Mobile,
		Email:    req.Email,
		Status:   status,
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	if err := s.repo.ReplaceRoles(ctx, principal.TenantID, user.ID, uniqueIDs(req.RoleIDs)); err != nil {
		return nil, err
	}
	return s.Detail(ctx, principal, user.ID)
}

func (s *Service) Update(ctx context.Context, principal platformauth.Principal, id uint64, req SaveRequest) (*Item, error) {
	user, err := s.visibleUser(ctx, principal, id)
	if err != nil {
		return nil, err
	}
	if err := validateSave(req, false); err != nil {
		return nil, err
	}
	if user.IsSuper == 1 && !principal.IsSuper {
		return nil, apperrors.Forbidden("不能修改超级管理员")
	}
	if err := s.ensureDeptAndRoles(ctx, principal, req.DeptID, req.RoleIDs); err != nil {
		return nil, err
	}

	user.Nickname = defaultNickname(req)
	user.Mobile = req.Mobile
	user.Email = req.Email
	user.DeptID = req.DeptID
	if req.Status != nil {
		if user.ID == principal.UserID && *req.Status != constants.StatusEnabled {
			return nil, apperrors.BadRequest("不能禁用当前登录账号")
		}
		user.Status = *req.Status
	}
	passwordChanged := false
	if strings.TrimSpace(req.Password) != "" {
		hashed, hashErr := platformauth.HashPassword(req.Password)
		if hashErr != nil {
			return nil, hashErr
		}
		user.Password = hashed
		passwordChanged = true
	}
	if err := s.repo.Save(ctx, user); err != nil {
		return nil, err
	}
	if req.RoleIDs != nil {
		if err := s.repo.ReplaceRoles(ctx, principal.TenantID, user.ID, uniqueIDs(req.RoleIDs)); err != nil {
			return nil, err
		}
	}
	if passwordChanged {
		_ = s.sessions.RevokeUser(ctx, principal.TenantID, user.ID)
	}
	if req.Status != nil && *req.Status != constants.StatusEnabled {
		_ = s.sessions.RevokeUser(ctx, principal.TenantID, user.ID)
	}
	_ = s.permission.InvalidateUser(ctx, principal.TenantID, user.ID)
	return s.Detail(ctx, principal, user.ID)
}

func (s *Service) UpdateStatus(ctx context.Context, principal platformauth.Principal, id uint64, status int8) error {
	user, err := s.visibleUser(ctx, principal, id)
	if err != nil {
		return err
	}
	if user.ID == principal.UserID && status != constants.StatusEnabled {
		return apperrors.BadRequest("不能禁用当前登录账号")
	}
	if user.IsSuper == 1 && !principal.IsSuper {
		return apperrors.Forbidden("不能修改超级管理员")
	}
	user.Status = status
	if err := s.repo.Save(ctx, user); err != nil {
		return err
	}
	if status != constants.StatusEnabled {
		_ = s.sessions.RevokeUser(ctx, principal.TenantID, user.ID)
	}
	return s.permission.InvalidateUser(ctx, principal.TenantID, user.ID)
}

func (s *Service) ResetPassword(ctx context.Context, principal platformauth.Principal, id uint64, password string) error {
	user, err := s.visibleUser(ctx, principal, id)
	if err != nil {
		return err
	}
	if user.IsSuper == 1 && !principal.IsSuper {
		return apperrors.Forbidden("不能重置超级管理员密码")
	}
	if len(strings.TrimSpace(password)) < 6 {
		return apperrors.BadRequest("密码至少 6 位")
	}
	hashed, err := platformauth.HashPassword(password)
	if err != nil {
		return err
	}
	user.Password = hashed
	if err := s.repo.Save(ctx, user); err != nil {
		return err
	}
	_ = s.sessions.RevokeUser(ctx, principal.TenantID, user.ID)
	return s.permission.InvalidateUser(ctx, principal.TenantID, user.ID)
}

func (s *Service) AssignRoles(ctx context.Context, principal platformauth.Principal, id uint64, roleIDs []uint64) error {
	user, err := s.visibleUser(ctx, principal, id)
	if err != nil {
		return err
	}
	if user.IsSuper == 1 && !principal.IsSuper {
		return apperrors.Forbidden("不能修改超级管理员")
	}
	if err := s.ensureDeptAndRoles(ctx, principal, 0, roleIDs); err != nil {
		return err
	}
	if err := s.repo.ReplaceRoles(ctx, principal.TenantID, id, uniqueIDs(roleIDs)); err != nil {
		return err
	}
	return s.permission.InvalidateUser(ctx, principal.TenantID, id)
}

func (s *Service) Delete(ctx context.Context, principal platformauth.Principal, id uint64) error {
	user, err := s.visibleUser(ctx, principal, id)
	if err != nil {
		return err
	}
	if user.ID == principal.UserID {
		return apperrors.BadRequest("不能删除当前登录账号")
	}
	if user.IsSuper == 1 {
		return apperrors.Forbidden("不能删除超级管理员")
	}
	if err := s.repo.ReplaceRoles(ctx, principal.TenantID, id, nil); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, principal.TenantID, id); err != nil {
		return err
	}
	_ = s.sessions.RevokeUser(ctx, principal.TenantID, id)
	return s.permission.InvalidateUser(ctx, principal.TenantID, id)
}

func (s *Service) visibleUser(ctx context.Context, principal platformauth.Principal, id uint64) (*AdminUser, error) {
	user, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		return nil, wrapNotFound(err, "用户不存在")
	}
	scope, err := s.permission.ResolveDataScope(ctx, principal)
	if err != nil {
		return nil, err
	}
	if !scope.Allows(user.DeptID, user.ID) {
		return nil, apperrors.NotFound("用户不存在")
	}
	return user, nil
}

func (s *Service) ensureDeptAndRoles(ctx context.Context, principal platformauth.Principal, deptID uint64, roleIDs []uint64) error {
	scope, err := s.permission.ResolveDataScope(ctx, principal)
	if err != nil {
		return err
	}
	if deptID != 0 && scope.Type != permission.ScopeAll && !scope.Allows(deptID, 0) {
		return apperrors.Forbidden("不能操作该部门的数据")
	}
	tenantID := principal.TenantID
	ok, err := s.repo.DeptExists(ctx, tenantID, deptID)
	if err != nil {
		return err
	}
	if !ok {
		return apperrors.BadRequest("部门不存在")
	}
	ids := uniqueIDs(roleIDs)
	count, err := s.repo.CountRoles(ctx, tenantID, ids)
	if err != nil {
		return err
	}
	if int(count) != len(ids) {
		return apperrors.BadRequest("存在无效角色")
	}
	return nil
}

func validateSave(req SaveRequest, creating bool) error {
	if creating && strings.TrimSpace(req.Username) == "" {
		return apperrors.BadRequest("用户名不能为空")
	}
	if creating && len(req.Password) < 6 {
		return apperrors.BadRequest("密码至少 6 位")
	}
	if !creating && req.Password != "" && len(req.Password) < 6 {
		return apperrors.BadRequest("密码至少 6 位")
	}
	return nil
}

func defaultNickname(req SaveRequest) string {
	if strings.TrimSpace(req.Nickname) != "" {
		return strings.TrimSpace(req.Nickname)
	}
	return strings.TrimSpace(req.Username)
}

func toItem(user AdminUser, roles []Role) Item {
	roleIDs := make([]uint64, 0, len(roles))
	roleNames := make([]string, 0, len(roles))
	for _, role := range roles {
		roleIDs = append(roleIDs, role.ID)
		roleNames = append(roleNames, role.RoleName)
	}
	return Item{
		ID:        user.ID,
		Username:  user.Username,
		Nickname:  user.Nickname,
		Mobile:    user.Mobile,
		Email:     user.Email,
		DeptID:    user.DeptID,
		Status:    user.Status,
		IsSuper:   user.IsSuper == 1,
		RoleIDs:   roleIDs,
		RoleNames: roleNames,
		CreatedAt: user.CreatedAt.Format(time.DateTime),
	}
}

func uniqueIDs(ids []uint64) []uint64 {
	seen := make(map[uint64]struct{}, len(ids))
	result := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func wrapNotFound(err error, message string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperrors.NotFound(message)
	}
	return err
}
