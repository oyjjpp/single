package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/huaweicloud/huaweicloud-sdk-go-obs/obs"
)

// HuaweiStore stores objects in Huawei OBS.
type HuaweiStore struct {
	client *obs.ObsClient
	bucket string
	prefix string
}

func NewHuaweiStore(cfg HuaweiConfig) (*HuaweiStore, error) {
	if strings.TrimSpace(cfg.Endpoint) == "" || strings.TrimSpace(cfg.Bucket) == "" {
		return nil, fmt.Errorf("huawei obs endpoint and bucket are required")
	}
	if strings.TrimSpace(cfg.AccessKey) == "" || strings.TrimSpace(cfg.SecretKey) == "" {
		return nil, fmt.Errorf("huawei obs access key is required")
	}
	client, err := obs.New(cfg.AccessKey, cfg.SecretKey, cfg.Endpoint)
	if err != nil {
		return nil, err
	}
	return &HuaweiStore{client: client, bucket: cfg.Bucket, prefix: cfg.Prefix}, nil
}

func (s *HuaweiStore) Put(_ context.Context, key string, data []byte, contentType string) (Object, error) {
	input := &obs.PutObjectInput{}
	input.Bucket = s.bucket
	input.Key = objectKey(s.prefix, key)
	input.Body = bytes.NewReader(data)
	if contentType != "" {
		input.ContentType = contentType
	}
	if _, err := s.client.PutObject(input); err != nil {
		return Object{}, err
	}
	return Object{Key: key, ContentType: contentType, Size: int64(len(data))}, nil
}

func (s *HuaweiStore) Get(_ context.Context, key string) ([]byte, Object, error) {
	output, err := s.client.GetObject(&obs.GetObjectInput{
		GetObjectMetadataInput: obs.GetObjectMetadataInput{
			Bucket: s.bucket,
			Key:    objectKey(s.prefix, key),
		},
	})
	if err != nil {
		return nil, Object{}, err
	}
	defer output.Body.Close()
	data, err := io.ReadAll(output.Body)
	if err != nil {
		return nil, Object{}, err
	}
	return data, Object{Key: key, ContentType: output.ContentType, Size: int64(len(data))}, nil
}

func (s *HuaweiStore) Delete(_ context.Context, key string) error {
	_, err := s.client.DeleteObject(&obs.DeleteObjectInput{
		Bucket: s.bucket,
		Key:    objectKey(s.prefix, key),
	})
	return err
}
