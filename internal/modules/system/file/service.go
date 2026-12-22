package file

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"

	"admin-system/internal/platform/auth"
	"admin-system/internal/platform/storage"
	apperrors "admin-system/internal/shared/errors"
	"admin-system/internal/shared/response"
	"admin-system/internal/shared/utils"
)

var allowedExt = map[string]struct{}{
	".jpg": {}, ".jpeg": {}, ".png": {}, ".gif": {}, ".webp": {},
	".pdf": {}, ".txt": {}, ".csv": {}, ".zip": {},
	".doc": {}, ".docx": {}, ".xls": {}, ".xlsx": {},
}

type Service struct {
	repo    *Repository
	store   storage.Store
	maxSize int64
}

func NewService(repo *Repository, store storage.Store, maxSize int64) *Service {
	if maxSize <= 0 {
		maxSize = 10 << 20
	}
	return &Service{repo: repo, store: store, maxSize: maxSize}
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

func (s *Service) Upload(ctx context.Context, principal auth.Principal, filename, contentType string, reader io.Reader, size int64) (*Item, error) {
	return s.save(ctx, principal, filename, contentType, reader, size, false)
}

func (s *Service) UploadImage(ctx context.Context, principal auth.Principal, filename, contentType string, reader io.Reader, size int64) (*Item, error) {
	return s.save(ctx, principal, filename, contentType, reader, size, true)
}

func (s *Service) save(ctx context.Context, principal auth.Principal, filename, contentType string, reader io.Reader, size int64, imageOnly bool) (*Item, error) {
	name := filepath.Base(strings.TrimSpace(filename))
	if name == "" || name == "." {
		return nil, apperrors.BadRequest("文件名不能为空")
	}
	ext := strings.ToLower(filepath.Ext(name))
	if _, ok := allowedExt[ext]; !ok {
		return nil, apperrors.BadRequest("不支持的文件类型")
	}
	if imageOnly && !isImageExt(ext) {
		return nil, apperrors.BadRequest("头像仅支持图片文件")
	}
	if size > s.maxSize {
		return nil, apperrors.BadRequest("文件超过大小限制")
	}
	data, err := io.ReadAll(io.LimitReader(reader, s.maxSize+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) == 0 {
		return nil, apperrors.BadRequest("文件内容为空")
	}
	if int64(len(data)) > s.maxSize {
		return nil, apperrors.BadRequest("文件超过大小限制")
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	now := time.Now()
	key := fmt.Sprintf("%d/%04d/%02d/%s%s", principal.TenantID, now.Year(), int(now.Month()), utils.NewID(), ext)
	if _, err := s.store.Put(ctx, key, data, contentType); err != nil {
		return nil, err
	}

	row := &File{
		TenantID:     principal.TenantID,
		OriginalName: name,
		StorageKey:   key,
		ContentType:  contentType,
		SizeBytes:    int64(len(data)),
		CreatedBy:    principal.UserID,
	}
	if err := s.repo.Create(ctx, row); err != nil {
		_ = s.store.Delete(ctx, key)
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (s *Service) Open(ctx context.Context, principal auth.Principal, id uint64) (*File, []byte, error) {
	row, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, apperrors.NotFound("文件不存在")
		}
		return nil, nil, err
	}
	data, _, err := s.store.Get(ctx, row.StorageKey)
	if err != nil {
		return nil, nil, apperrors.NotFound("文件不存在")
	}
	return row, data, nil
}

func (s *Service) Delete(ctx context.Context, principal auth.Principal, id uint64) error {
	row, err := s.repo.FindByID(ctx, principal.TenantID, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.NotFound("文件不存在")
		}
		return err
	}
	if err := s.repo.Delete(ctx, principal.TenantID, id); err != nil {
		return err
	}
	_ = s.store.Delete(ctx, row.StorageKey)
	return nil
}

func toItem(row File) Item {
	return Item{
		ID:           row.ID,
		OriginalName: row.OriginalName,
		ContentType:  row.ContentType,
		SizeBytes:    row.SizeBytes,
		CreatedBy:    row.CreatedBy,
		CreatedAt:    row.CreatedAt.Format(time.DateTime),
		URL:          fmt.Sprintf("/api/v1/admin/files/%d/content", row.ID),
	}
}

func isImageExt(ext string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		return true
	default:
		return false
	}
}
