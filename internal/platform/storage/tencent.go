package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/tencentyun/cos-go-sdk-v5"
)

// TencentStore stores objects in Tencent COS.
type TencentStore struct {
	client *cos.Client
	prefix string
}

func NewTencentStore(cfg TencentConfig) (*TencentStore, error) {
	if strings.TrimSpace(cfg.BucketURL) == "" {
		return nil, fmt.Errorf("tencent cos bucket url is required")
	}
	if strings.TrimSpace(cfg.SecretID) == "" || strings.TrimSpace(cfg.SecretKey) == "" {
		return nil, fmt.Errorf("tencent cos secret is required")
	}
	bucketURL, err := url.Parse(cfg.BucketURL)
	if err != nil {
		return nil, err
	}
	client := cos.NewClient(&cos.BaseURL{BucketURL: bucketURL}, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  cfg.SecretID,
			SecretKey: cfg.SecretKey,
		},
	})
	return &TencentStore{client: client, prefix: cfg.Prefix}, nil
}

func (s *TencentStore) Put(ctx context.Context, key string, data []byte, contentType string) (Object, error) {
	opt := &cos.ObjectPutOptions{}
	if contentType != "" {
		opt.ObjectPutHeaderOptions = &cos.ObjectPutHeaderOptions{ContentType: contentType}
	}
	if _, err := s.client.Object.Put(ctx, objectKey(s.prefix, key), bytes.NewReader(data), opt); err != nil {
		return Object{}, err
	}
	return Object{Key: key, ContentType: contentType, Size: int64(len(data))}, nil
}

func (s *TencentStore) Get(ctx context.Context, key string) ([]byte, Object, error) {
	resp, err := s.client.Object.Get(ctx, objectKey(s.prefix, key), nil)
	if err != nil {
		return nil, Object{}, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, Object{}, err
	}
	contentType := ""
	if resp.Header != nil {
		contentType = resp.Header.Get("Content-Type")
	}
	return data, Object{Key: key, ContentType: contentType, Size: int64(len(data))}, nil
}

func (s *TencentStore) Delete(ctx context.Context, key string) error {
	_, err := s.client.Object.Delete(ctx, objectKey(s.prefix, key))
	return err
}
