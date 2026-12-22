package dict

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	"admin-system/internal/shared/constants"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListTypes(ctx context.Context, principal auth.Principal, query TypeListQuery) (*response.PageResult[TypeItem], error) {
	query.Page, query.PageSize = response.NormalizePage(query.Page, query.PageSize)
	rows, total, err := s.repo.ListTypes(ctx, principal.TenantID, query)
	if err != nil {
		return nil, err
	}
	list := make([]TypeItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, toTypeItem(row))
	}
	return &response.PageResult[TypeItem]{List: list, Total: total, Page: query.Page, PageSize: query.PageSize}, nil
}

func (s *Service) CreateType(ctx context.Context, principal auth.Principal, req TypeSaveRequest) (*TypeItem, error) {
	row, err := normalizeType(principal.TenantID, req)
	if err != nil {
		return nil, err
	}
	if _, findErr := s.repo.FindTypeByCode(ctx, principal.TenantID, row.DictType); findErr == nil {
		return nil, apperrors.Conflict("字典类型已存在")
	} else if !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return nil, findErr
	}
	if err := s.repo.CreateType(ctx, row); err != nil {
		return nil, err
	}
	item := toTypeItem(*row)
	return &item, nil
}

func (s *Service) UpdateType(ctx context.Context, principal auth.Principal, id uint64, req TypeSaveRequest) (*TypeItem, error) {
	existing, err := s.repo.FindTypeByID(ctx, principal.TenantID, id)
	if err != nil {
		return nil, wrapTypeNotFound(err)
	}
	row, err := normalizeType(principal.TenantID, req)
	if err != nil {
		return nil, err
	}
	if found, findErr := s.repo.FindTypeByCode(ctx, principal.TenantID, row.DictType); findErr == nil && found.ID != id {
		return nil, apperrors.Conflict("字典类型已存在")
	} else if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return nil, findErr
	}
	oldType := existing.DictType
	existing.DictName = row.DictName
	existing.DictType = row.DictType
	existing.Status = row.Status
	existing.Remark = row.Remark
	if err := s.repo.SaveType(ctx, existing); err != nil {
		return nil, err
	}
	if oldType != existing.DictType {
		if err := s.repo.RenameDataType(ctx, principal.TenantID, oldType, existing.DictType); err != nil {
			return nil, err
		}
	}
	item := toTypeItem(*existing)
	return &item, nil
}

func (s *Service) DeleteType(ctx context.Context, principal auth.Principal, id uint64) error {
	existing, err := s.repo.FindTypeByID(ctx, principal.TenantID, id)
	if err != nil {
		return wrapTypeNotFound(err)
	}
	count, err := s.repo.CountData(ctx, principal.TenantID, existing.DictType)
	if err != nil {
		return err
	}
	if count > 0 {
		return apperrors.Conflict("请先删除字典数据")
	}
	return s.repo.DeleteType(ctx, principal.TenantID, id)
}

func (s *Service) ListData(ctx context.Context, principal auth.Principal, typeID uint64) ([]DataItem, error) {
	dictType, err := s.repo.FindTypeByID(ctx, principal.TenantID, typeID)
	if err != nil {
		return nil, wrapTypeNotFound(err)
	}
	rows, err := s.repo.ListData(ctx, principal.TenantID, dictType.DictType)
	if err != nil {
		return nil, err
	}
	list := make([]DataItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, toDataItem(row))
	}
	return list, nil
}

func (s *Service) Options(ctx context.Context, principal auth.Principal, dictType string) ([]OptionItem, error) {
	dictType = strings.TrimSpace(dictType)
	if dictType == "" {
		return nil, apperrors.BadRequest("字典类型不能为空")
	}
	typeRow, err := s.repo.FindTypeByCode(ctx, principal.TenantID, dictType)
	if err != nil {
		return nil, wrapTypeNotFound(err)
	}
	if typeRow.Status != constants.StatusEnabled {
		return []OptionItem{}, nil
	}
	rows, err := s.repo.ListEnabledData(ctx, principal.TenantID, dictType)
	if err != nil {
		return nil, err
	}
	list := make([]OptionItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, OptionItem{Label: row.DictLabel, Value: row.DictValue})
	}
	return list, nil
}

func (s *Service) CreateData(ctx context.Context, principal auth.Principal, req DataSaveRequest) (*DataItem, error) {
	row, err := normalizeData(principal.TenantID, req)
	if err != nil {
		return nil, err
	}
	if _, findErr := s.repo.FindTypeByCode(ctx, principal.TenantID, row.DictType); findErr != nil {
		return nil, wrapTypeNotFound(findErr)
	}
	if err := s.repo.CreateData(ctx, row); err != nil {
		return nil, err
	}
	item := toDataItem(*row)
	return &item, nil
}

func (s *Service) UpdateData(ctx context.Context, principal auth.Principal, id uint64, req DataSaveRequest) (*DataItem, error) {
	existing, err := s.repo.FindDataByID(ctx, principal.TenantID, id)
	if err != nil {
		return nil, wrapDataNotFound(err)
	}
	row, err := normalizeData(principal.TenantID, req)
	if err != nil {
		return nil, err
	}
	if _, findErr := s.repo.FindTypeByCode(ctx, principal.TenantID, row.DictType); findErr != nil {
		return nil, wrapTypeNotFound(findErr)
	}
	existing.DictType = row.DictType
	existing.DictLabel = row.DictLabel
	existing.DictValue = row.DictValue
	existing.Sort = row.Sort
	existing.Status = row.Status
	existing.Remark = row.Remark
	if err := s.repo.SaveData(ctx, existing); err != nil {
		return nil, err
	}
	item := toDataItem(*existing)
	return &item, nil
}

func (s *Service) DeleteData(ctx context.Context, principal auth.Principal, id uint64) error {
	if _, err := s.repo.FindDataByID(ctx, principal.TenantID, id); err != nil {
		return wrapDataNotFound(err)
	}
	return s.repo.DeleteData(ctx, principal.TenantID, id)
}

func normalizeType(tenantID uint64, req TypeSaveRequest) (*Type, error) {
	name := strings.TrimSpace(req.DictName)
	code := strings.TrimSpace(req.DictType)
	if name == "" || code == "" {
		return nil, apperrors.BadRequest("字典名称和类型编码不能为空")
	}
	status := constants.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	return &Type{
		TenantID: tenantID,
		DictName: name,
		DictType: code,
		Status:   status,
		Remark:   strings.TrimSpace(req.Remark),
	}, nil
}

func normalizeData(tenantID uint64, req DataSaveRequest) (*Data, error) {
	dictType := strings.TrimSpace(req.DictType)
	label := strings.TrimSpace(req.DictLabel)
	value := strings.TrimSpace(req.DictValue)
	if dictType == "" || label == "" || value == "" {
		return nil, apperrors.BadRequest("字典类型、标签和值不能为空")
	}
	status := constants.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	return &Data{
		TenantID:  tenantID,
		DictType:  dictType,
		DictLabel: label,
		DictValue: value,
		Sort:      req.Sort,
		Status:    status,
		Remark:    strings.TrimSpace(req.Remark),
	}, nil
}

func toTypeItem(row Type) TypeItem {
	return TypeItem{
		ID:        row.ID,
		DictName:  row.DictName,
		DictType:  row.DictType,
		Status:    row.Status,
		Remark:    row.Remark,
		CreatedAt: row.CreatedAt.Format(time.DateTime),
	}
}

func toDataItem(row Data) DataItem {
	return DataItem{
		ID:        row.ID,
		DictType:  row.DictType,
		DictLabel: row.DictLabel,
		DictValue: row.DictValue,
		Sort:      row.Sort,
		Status:    row.Status,
		Remark:    row.Remark,
	}
}

func wrapTypeNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperrors.NotFound("字典类型不存在")
	}
	return err
}

func wrapDataNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperrors.NotFound("字典数据不存在")
	}
	return err
}
