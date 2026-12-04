package storage

import (
	"errors"
	"io"
	"os"

	"github.com/EDDYCJY/go-gin-example/internal/setting"
)

// Storage 存储抽象：业务代码只依赖此接口，切换本地/对象存储不影响上层。
type Storage interface {
	// Save 保存文件，返回 objectKey（用于删除/迁移）和可访问的 URL
	Save(r io.Reader, name string) (objectKey string, url string, err error)
	// Delete 按 objectKey 删除文件
	Delete(objectKey string) error
	// Type 返回存储类型标识（写入媒体库记录）
	Type() string
}

// ErrNotConfigured 表示某种存储后端尚未配置/实现
var ErrNotConfigured = errors.New("storage backend not configured")

// Current 返回当前配置的存储实现
func Current() (Storage, error) {
	storageType := os.Getenv("STORAGE_TYPE")
	if storageType == "" {
		storageType = "local"
	}

	switch storageType {
	case "local":
		return NewLocalStorage(), nil
	case "s3":
		return NewS3Storage(), nil
	default:
		return nil, errors.New("unknown STORAGE_TYPE: " + storageType)
	}
}

// FullURL 把本地相对路径拼成完整访问 URL（对象存储 URL 原样返回）
func FullURL(objectKey string, storageType string) string {
	if storageType == "local" {
		return setting.AppSetting.PrefixUrl + "/" + objectKey
	}
	return objectKey
}
