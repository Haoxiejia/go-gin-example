package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/EDDYCJY/go-gin-example/internal/setting"
)

// LocalStorage 把文件存到本地 runtime/upload/images 目录
type LocalStorage struct{}

func NewLocalStorage() *LocalStorage { return &LocalStorage{} }

func (s *LocalStorage) Type() string { return "local" }

func (s *LocalStorage) Save(r io.Reader, name string) (string, string, error) {
	dir := filepath.Clean(setting.AppSetting.RuntimeRootPath + setting.AppSetting.ImageSavePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", "", err
	}

	// 用文件名直接作为 objectKey（路径相对 runtime/）
	objectKey := setting.AppSetting.ImageSavePath + name
	fullPath := filepath.Join(dir, name)

	f, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return "", "", err
	}
	defer f.Close()

	if _, err := io.Copy(f, r); err != nil {
		return "", "", fmt.Errorf("write file err: %v", err)
	}

	return objectKey, FullURL(objectKey, s.Type()), nil
}

func (s *LocalStorage) Delete(objectKey string) error {
	// objectKey 形如 upload/images/xxx.jpg，拼回 runtime 下的真实路径
	fullPath := filepath.Join(setting.AppSetting.RuntimeRootPath, objectKey)
	return os.Remove(fullPath)
}
