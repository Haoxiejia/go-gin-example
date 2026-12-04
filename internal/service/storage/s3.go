package storage

import "io"

// S3Storage 兼容 S3 协议的对象存储骨架（MinIO / AWS S3 / 阿里云 OSS）。
// 本版本未实现：切换 STORAGE_TYPE=s3 时会返回 ErrNotConfigured。
// 后续接入时只需用同一个 SDK（如 aws-sdk-go）实现 Save/Delete，业务代码无需改动。
type S3Storage struct{}

func NewS3Storage() *S3Storage { return &S3Storage{} }

func (s *S3Storage) Type() string { return "s3" }

func (s *S3Storage) Save(r io.Reader, name string) (string, string, error) {
	return "", "", ErrNotConfigured
}

func (s *S3Storage) Delete(objectKey string) error {
	return ErrNotConfigured
}
