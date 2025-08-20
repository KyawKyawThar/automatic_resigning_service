package storage

import (
	"io"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

type OssServiceImpl struct {
	client *oss.Client
}

func NewOssService(endpoint, accessKeyID, accessKeySecret string) (StorageService, error) {
	client, err := oss.New(endpoint, accessKeyID, accessKeySecret)
	if err != nil {
		return nil, err
	}

	return &OssServiceImpl{
		client: client,
	}, nil
}

func (s *OssServiceImpl) Upload(bucketName, key string, body io.Reader) (string, error) {
	bucket, err := s.client.Bucket(bucketName)
	if err != nil {
		return "", err
	}

	if err := bucket.PutObject(key, body); err != nil {
		return "", err
	}

	url, err := bucket.SignURL(key, oss.HTTPGet, 60*60*24)
	if err != nil {
		return "", err
	}
	return url, nil
}

// Download downloads a file from OSS.
func (s *OssServiceImpl) Download(bucketName, key string) (io.ReadCloser, error) {
	bucket, err := s.client.Bucket(bucketName)
	if err != nil {
		return nil, err
	}

	body, err := bucket.GetObject(key)
	if err != nil {
		return nil, err
	}

	return body, nil
}
