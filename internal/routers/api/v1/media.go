package v1

import (
	"net/http"
	"path"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/EDDYCJY/go-gin-example/internal/errcode"
	"github.com/EDDYCJY/go-gin-example/internal/logging"
	"github.com/EDDYCJY/go-gin-example/internal/models"
	"github.com/EDDYCJY/go-gin-example/internal/service/media"
	"github.com/EDDYCJY/go-gin-example/internal/service/storage"
	"github.com/EDDYCJY/go-gin-example/internal/service/upload"
	"github.com/EDDYCJY/go-gin-example/internal/setting"
	"github.com/EDDYCJY/go-gin-example/internal/web"
)

// @Summary Upload a media file
// @Produce  json
// @Param image formData file true "Image File"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/media/upload [post]
func UploadMedia(c *gin.Context) {
	appG := web.Gin{C: c}
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		logging.Warn(err)
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	defer file.Close()

	name := header.Filename
	if !upload.CheckImageExt(name) {
		appG.Response(http.StatusOK, errcode.ERROR_UPLOAD_CHECK_IMAGE_FORMAT, nil)
		return
	}
	if header.Size > int64(setting.AppSetting.ImageMaxSize)*1024*1024 {
		appG.Response(http.StatusOK, errcode.ERROR_UPLOAD_CHECK_IMAGE_FORMAT, nil)
		return
	}

	svc := media.Media{OriginalName: name, File: file, Size: int(header.Size), CreatedBy: "admin"}
	record, err := svc.Upload()
	if err != nil {
		logging.Warn(err)
		appG.Response(http.StatusInternalServerError, errcode.ERROR_UPLOAD_MEDIA_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{
		"id":         record.ID,
		"url":        record.URL,
		"thumb_url":  record.ThumbURL,
		"object_key": record.ObjectKey,
	})
}

// @Summary Get media list
// @Produce  json
// @Param page query int false "Page"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/media [get]
func GetMedia(c *gin.Context) {
	appG := web.Gin{C: c}
	pageNum := web.GetPage(c)
	medias, err := models.GetMedia(pageNum, setting.AppSetting.PageSize, map[string]interface{}{"deleted_on": 0})
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_GET_MEDIA_FAIL, nil)
		return
	}
	total, err := models.GetMediaTotal(map[string]interface{}{"deleted_on": 0})
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_GET_MEDIA_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{
		"lists": medias,
		"total": total,
	})
}

// @Summary Delete a media file
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/media/{id} [delete]
func DeleteMedia(c *gin.Context) {
	appG := web.Gin{C: c}
	id, _ := strconv.Atoi(c.Param("id"))
	if id < 1 {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	record, err := models.GetMediaByID(id)
	if err != nil || record.ID == 0 {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_MEDIA, nil)
		return
	}

	// 删除存储文件（失败只记日志，仍软删除记录）
	store, err := storage.Current()
	if err == nil {
		if err := store.Delete(record.ObjectKey); err != nil {
			logging.Warn(err)
		}
		if record.ThumbURL != "" {
			// 缩略图文件名是 "thumb_"+Filename，与原图同目录
			thumbKey := path.Join(path.Dir(record.ObjectKey), "thumb_"+record.Filename)
			_ = store.Delete(thumbKey)
		}
	}

	if err := models.DeleteMedia(id); err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_DELETE_MEDIA_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}
