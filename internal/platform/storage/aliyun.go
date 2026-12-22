package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// AliyunStore stores objects in Aliyun OSS.
type AliyunStore struct {
	bucket *oss.Bucket
	prefix string
}

func NewAliyunStore(cfg AliyunConfig) (*AliyunStore, error) {
	if strings.TrimSpace(cfg.Endpoint) == "" || strings.TrimSpace(cfg.Bucket) == "" {
		return nil, fmt.Errorf("aliyun oss endpoint and bucket are required")
	}
	if strings.TrimSpace(cfg.AccessKeyID) == "" || strings.TrimSpace(cfg.AccessKeySecret) == "" {
		return nil, fmt.Errorf("aliyun oss access key is required")
	}
	client, err := oss.New(cfg.Endpoint, cfg.AccessKeyID, cfg.AccessKeySecret)
	if err != nil {
		return nil, err
	}
	bucket, err := client.Bucket(cfg.Bucket)
	if err != nil {
		return nil, err
	}
	return &AliyunStore{bucket: bucket, prefix: cfg.Prefix}, nil
}

func (s *AliyunStore) Put(_ context.Context, key string, data []byte, contentType string) (Object, error) {
	options := []oss.Option{}
	if contentType != "" {
		options = append(options, oss.ContentType(contentType))
	}
	if err := s.bucket.PutObject(objectKey(s.prefix, key), bytes.NewReader(data), options...); err != nil {
		return Object{}, err
	}
	return Object{Key: key, ContentType: contentType, Size: int64(len(data))}, nil
}

func (s *AliyunStore) Get(_ context.Context, key string) ([]byte, Object, error) {
	body, err := s.bucket.GetObject(objectKey(s.prefix, key))
	if err != nil {
		return nil, Object{}, err
	}
	defer body.Close()
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, Object{}, err
	}
	return data, Object{Key: key, Size: int64(len(data))}, nil
}

func (s *AliyunStore) Delete(_ context.Context, key string) error {
	return s.bucket.DeleteObject(objectKey(s.prefix, key))
}
