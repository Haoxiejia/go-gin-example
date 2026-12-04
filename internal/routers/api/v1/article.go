package v1

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/astaxie/beego/validation"
	"github.com/boombuler/barcode/qr"
	"github.com/gin-gonic/gin"
	"github.com/unknwon/com"

	"github.com/EDDYCJY/go-gin-example/internal/errcode"
	"github.com/EDDYCJY/go-gin-example/internal/service/article"
	"github.com/EDDYCJY/go-gin-example/internal/service/qrcode"
	"github.com/EDDYCJY/go-gin-example/internal/service/tag"
	"github.com/EDDYCJY/go-gin-example/internal/setting"
	"github.com/EDDYCJY/go-gin-example/internal/web"
)

// @Summary Get a single article
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/articles/{id} [get]
func GetArticle(c *gin.Context) {
	appG := web.Gin{C: c}
	id := com.StrTo(c.Param("id")).MustInt()
	valid := validation.Validation{}
	valid.Min(id, 1, "id")

	if valid.HasErrors() {
		web.MarkErrors(valid.Errors)
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}

	articleService := article.Article{ID: id}
	exists, err := articleService.ExistByID()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_CHECK_EXIST_ARTICLE_FAIL, nil)
		return
	}
	if !exists {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_ARTICLE, nil)
		return
	}

	article, err := articleService.Get()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_GET_ARTICLE_FAIL, nil)
		return
	}

	appG.Response(http.StatusOK, errcode.SUCCESS, article)
}

// @Summary Get multiple articles
// @Produce  json
// @Param tag_id query int false "TagID"
// @Param state query int false "State"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/articles [get]
func GetArticles(c *gin.Context) {
	appG := web.Gin{C: c}
	valid := validation.Validation{}

	state := -1
	if arg := c.Query("state"); arg != "" {
		state = com.StrTo(arg).MustInt()
		valid.Range(state, 0, 4, "state")
	}

	tagId := -1
	if arg := c.Query("tag_id"); arg != "" {
		tagId = com.StrTo(arg).MustInt()
		valid.Min(tagId, 1, "tag_id")
	}

	categoryId := -1
	if arg := c.Query("category_id"); arg != "" {
		categoryId = com.StrTo(arg).MustInt()
		valid.Min(categoryId, 0, "category_id")
	}

	if valid.HasErrors() {
		web.MarkErrors(valid.Errors)
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}

	articleService := article.Article{
		TagID:      tagId,
		CategoryID: categoryId,
		State:      state,
		PageNum:    web.GetPage(c),
		PageSize:   setting.AppSetting.PageSize,
	}

	total, err := articleService.Count()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_COUNT_ARTICLE_FAIL, nil)
		return
	}

	articles, err := articleService.GetAll()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_GET_ARTICLES_FAIL, nil)
		return
	}

	data := make(map[string]interface{})
	data["lists"] = articles
	data["total"] = total

	appG.Response(http.StatusOK, errcode.SUCCESS, data)
}

// parseTagIDs 解析逗号分隔的 tag_ids 字符串，如 "1,2,3" -> []int{1,2,3}
func parseTagIDs(s string) []int {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var ids []int
	seen := make(map[int]bool)
	for _, part := range strings.Split(s, ",") {
		id, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids
}

// validateTagIDs 校验标签 ID 都存在（未删除）
func validateTagIDs(ids []int) bool {
	for _, id := range ids {
		tagService := tag.Tag{ID: id}
		exists, err := tagService.ExistByID()
		if err != nil || !exists {
			return false
		}
	}
	return true
}

// validateArticleState 校验文章状态：0草稿/1发布/2待审/3归档/4定时
func validateArticleState(state int) bool {
	return state >= 0 && state <= 4
}

// checkPublishParams 校验状态与定时时间的组合：state=4 必须提供未来时间
func checkPublishParams(state, scheduledAt int) bool {
	if !validateArticleState(state) {
		return false
	}
	if state == 4 {
		return scheduledAt > int(time.Now().Unix())
	}
	return true
}

type AddArticleForm struct {
	TagID         int    `form:"tag_id"`
	CategoryID    int    `form:"category_id"`
	TagIDs        string `form:"tag_ids"`
	Title         string `form:"title" valid:"Required;MaxSize(100)"`
	Desc          string `form:"desc" valid:"Required;MaxSize(255)"`
	Content       string `form:"content" valid:"Required;MaxSize(65535)"`
	CreatedBy     string `form:"created_by" valid:"Required;MaxSize(100)"`
	CoverImageUrl string `form:"cover_image_url" valid:"Required;MaxSize(255)"`
	State         int    `form:"state"`
	ScheduledAt   int    `form:"scheduled_at"`
}

// @Summary Add article
// @Produce  json
// @Param tag_ids formData string false "标签ID列表，逗号分隔，如 1,2,3"
// @Param tag_id formData int false "主标签ID（兼容旧客户端，未传 tag_ids 时使用）"
// @Param category_id formData int false "分类ID"
// @Param title formData string true "Title"
// @Param desc formData string true "Desc"
// @Param content formData string true "Content"
// @Param created_by formData string true "CreatedBy"
// @Param cover_image_url formData string true "CoverImageUrl"
// @Param state formData int false "State"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/articles [post]
func AddArticle(c *gin.Context) {
	var (
		appG = web.Gin{C: c}
		form AddArticleForm
	)

	httpCode, errCode := web.BindAndValid(c, &form)
	if errCode != errcode.SUCCESS {
		appG.Response(httpCode, errCode, nil)
		return
	}
	if !checkPublishParams(form.State, form.ScheduledAt) {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}

	tagIDs := parseTagIDs(form.TagIDs)
	if len(tagIDs) == 0 && form.TagID > 0 {
		tagIDs = []int{form.TagID}
	}
	if len(tagIDs) == 0 {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	if !validateTagIDs(tagIDs) {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_TAG, nil)
		return
	}

	articleService := article.Article{
		TagID:         tagIDs[0],
		CategoryID:    form.CategoryID,
		TagIDs:        tagIDs,
		Title:         form.Title,
		Desc:          form.Desc,
		Content:       form.Content,
		CoverImageUrl: form.CoverImageUrl,
		State:         form.State,
		ScheduledAt:   form.ScheduledAt,
		CreatedBy:     form.CreatedBy,
	}
	if err := articleService.Add(); err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_ADD_ARTICLE_FAIL, nil)
		return
	}

	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}

type EditArticleForm struct {
	ID            int    `form:"id" valid:"Required;Min(1)"`
	TagID         int    `form:"tag_id"`
	CategoryID    int    `form:"category_id"`
	TagIDs        string `form:"tag_ids"`
	Title         string `form:"title" valid:"Required;MaxSize(100)"`
	Desc          string `form:"desc" valid:"Required;MaxSize(255)"`
	Content       string `form:"content" valid:"Required;MaxSize(65535)"`
	ModifiedBy    string `form:"modified_by" valid:"Required;MaxSize(100)"`
	CoverImageUrl string `form:"cover_image_url" valid:"Required;MaxSize(255)"`
	State         int    `form:"state"`
	ScheduledAt   int    `form:"scheduled_at"`
}

// @Summary Update article
// @Produce  json
// @Param id path int true "ID"
// @Param tag_ids formData string false "标签ID列表，逗号分隔，如 1,2,3；传空则保留原标签"
// @Param tag_id formData int false "主标签ID"
// @Param category_id formData int false "分类ID"
// @Param title formData string true "Title"
// @Param desc formData string true "Desc"
// @Param content formData string true "Content"
// @Param modified_by formData string true "ModifiedBy"
// @Param cover_image_url formData string true "CoverImageUrl"
// @Param state formData int false "State"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/articles/{id} [put]
func EditArticle(c *gin.Context) {
	var (
		appG = web.Gin{C: c}
		form = EditArticleForm{ID: com.StrTo(c.Param("id")).MustInt()}
	)

	httpCode, errCode := web.BindAndValid(c, &form)
	if errCode != errcode.SUCCESS {
		appG.Response(httpCode, errCode, nil)
		return
	}
	if !checkPublishParams(form.State, form.ScheduledAt) {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}

	tagIDs := parseTagIDs(form.TagIDs)
	if len(tagIDs) > 0 && !validateTagIDs(tagIDs) {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_TAG, nil)
		return
	}
	primaryTagID := form.TagID
	if len(tagIDs) > 0 {
		primaryTagID = tagIDs[0]
	}

	articleService := article.Article{
		ID:            form.ID,
		TagID:         primaryTagID,
		CategoryID:    form.CategoryID,
		TagIDs:        tagIDs,
		Title:         form.Title,
		Desc:          form.Desc,
		Content:       form.Content,
		CoverImageUrl: form.CoverImageUrl,
		ModifiedBy:    form.ModifiedBy,
		State:         form.State,
		ScheduledAt:   form.ScheduledAt,
	}
	exists, err := articleService.ExistByID()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_CHECK_EXIST_ARTICLE_FAIL, nil)
		return
	}
	if !exists {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_ARTICLE, nil)
		return
	}

	err = articleService.Edit()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_EDIT_ARTICLE_FAIL, nil)
		return
	}

	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}

// @Summary Delete article
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/articles/{id} [delete]
func DeleteArticle(c *gin.Context) {
	appG := web.Gin{C: c}
	valid := validation.Validation{}
	id := com.StrTo(c.Param("id")).MustInt()
	valid.Min(id, 1, "id").Message("ID必须大于0")

	if valid.HasErrors() {
		web.MarkErrors(valid.Errors)
		appG.Response(http.StatusOK, errcode.INVALID_PARAMS, nil)
		return
	}

	articleService := article.Article{ID: id}
	exists, err := articleService.ExistByID()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_CHECK_EXIST_ARTICLE_FAIL, nil)
		return
	}
	if !exists {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_ARTICLE, nil)
		return
	}

	err = articleService.Delete()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_DELETE_ARTICLE_FAIL, nil)
		return
	}

	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}

const (
	QRCODE_URL = "https://github.com/EDDYCJY/blog#gin%E7%B3%BB%E5%88%97%E7%9B%AE%E5%BD%95"
)

func GenerateArticlePoster(c *gin.Context) {
	appG := web.Gin{C: c}
	articleModel := &article.Article{}
	qr := qrcode.NewQrCode(QRCODE_URL, 300, 300, qr.M, qr.Auto)
	posterName := article.GetPosterFlag() + "-" + qrcode.GetQrCodeFileName(qr.URL) + qr.GetQrCodeExt()
	articlePoster := article.NewArticlePoster(posterName, articleModel, qr)
	articlePosterBgService := article.NewArticlePosterBg(
		"bg.jpg",
		articlePoster,
		&article.Rect{
			X0: 0,
			Y0: 0,
			X1: 550,
			Y1: 700,
		},
		&article.Pt{
			X: 125,
			Y: 298,
		},
	)

	_, filePath, err := articlePosterBgService.Generate()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_GEN_ARTICLE_POSTER_FAIL, nil)
		return
	}

	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]string{
		"poster_url":      qrcode.GetQrCodeFullUrl(posterName),
		"poster_save_url": filePath + posterName,
	})
}

// @Summary Publish an article (set state to 1)
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/articles/{id}/publish [put]
func PublishArticle(c *gin.Context) {
	appG := web.Gin{C: c}
	id := com.StrTo(c.Param("id")).MustInt()
	if id < 1 {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	svc := article.Article{ID: id}
	exists, err := svc.ExistByID()
	if err != nil || !exists {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_ARTICLE, nil)
		return
	}
	if err := svc.SetState(1); err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_EDIT_ARTICLE_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}

// @Summary Archive an article (set state to 3)
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/articles/{id}/archive [put]
func ArchiveArticle(c *gin.Context) {
	appG := web.Gin{C: c}
	id := com.StrTo(c.Param("id")).MustInt()
	if id < 1 {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	svc := article.Article{ID: id}
	exists, err := svc.ExistByID()
	if err != nil || !exists {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_ARTICLE, nil)
		return
	}
	if err := svc.SetState(3); err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_EDIT_ARTICLE_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}
