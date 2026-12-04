package media

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"path"
	"strings"

	"github.com/EDDYCJY/go-gin-example/internal/models"
	"github.com/EDDYCJY/go-gin-example/internal/pkg/util"
	"github.com/EDDYCJY/go-gin-example/internal/service/storage"
	"github.com/EDDYCJY/go-gin-example/internal/setting"
)

const thumbMax = 240

type Media struct {
	ID           int
	OriginalName string
	File         multipart.File
	Size         int
	CreatedBy    string
}

// Upload 保存文件到当前存储，生成缩略图，并写入媒体库记录
func (m *Media) Upload() (*models.Media, error) {
	store, err := storage.Current()
	if err != nil {
		return nil, err
	}

	ext := strings.ToLower(path.Ext(m.OriginalName))
	base := util.EncodeMD5(fmt.Sprintf("%s%d", m.OriginalName, m.Size))
	filename := base + ext

	// 读取全部内容（图片不大，5MB 上限），用于保存 + 生成缩略图
	data, err := io.ReadAll(m.File)
	if err != nil {
		return nil, err
	}

	objectKey, url, err := store.Save(bytes.NewReader(data), filename)
	if err != nil {
		return nil, err
	}

	// 缩略图（本地存储时额外生成）
	thumbURL := ""
	if store.Type() == "local" {
		thumbName := "thumb_" + filename
		thumbData, terr := makeThumbnail(data, ext, thumbMax)
		if terr == nil {
			thumbKey, turl, terr := store.Save(bytes.NewReader(thumbData), thumbName)
			if terr == nil {
				_ = thumbKey
				thumbURL = turl
			}
		}
	}

	record := &models.Media{
		Filename:     filename,
		OriginalName: m.OriginalName,
		StorageType:  store.Type(),
		ObjectKey:    objectKey,
		URL:          url,
		ThumbURL:     thumbURL,
		Mime:         mimeType(ext),
		Size:         m.Size,
		CreatedBy:    m.CreatedBy,
	}
	if err := models.AddMedia(record); err != nil {
		// 落库失败则删掉已存文件，保持一致
		_ = store.Delete(objectKey)
		if thumbURL != "" {
			_ = store.Delete(strings.TrimPrefix(strings.TrimPrefix(thumbURL, setting.AppSetting.PrefixUrl+"/"), ""))
		}
		return nil, err
	}
	return record, nil
}

func mimeType(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	default:
		return "application/octet-stream"
	}
}

// makeThumbnail 用标准库做最近邻缩放，避免引入新依赖
func makeThumbnail(data []byte, ext string, maxSize int) ([]byte, error) {
	var src image.Image
	var err error
	if ext == ".png" {
		src, err = png.Decode(bytes.NewReader(data))
	} else {
		src, err = jpeg.Decode(bytes.NewReader(data))
	}
	if err != nil {
		return nil, err
	}

	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	scale := 1
	if w > maxSize || h > maxSize {
		if w > h {
			scale = w / maxSize
		} else {
			scale = h / maxSize
		}
		if scale < 1 {
			scale = 1
		}
	}
	nw, nh := w/scale, h/scale
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		for x := 0; x < nw; x++ {
			dst.Set(x, y, src.At(x*scale+bounds.Min.X, y*scale+bounds.Min.Y))
		}
	}

	var buf bytes.Buffer
	if ext == ".png" {
		err = png.Encode(&buf, dst)
	} else {
		err = jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 80})
	}
	return buf.Bytes(), err
}
