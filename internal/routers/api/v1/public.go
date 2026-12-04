package v1

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/EDDYCJY/go-gin-example/internal/errcode"
	"github.com/EDDYCJY/go-gin-example/internal/logging"
	"github.com/EDDYCJY/go-gin-example/internal/service/article"
	"github.com/EDDYCJY/go-gin-example/internal/service/category"
	"github.com/EDDYCJY/go-gin-example/internal/service/comment"
	"github.com/EDDYCJY/go-gin-example/internal/service/like"
	"github.com/EDDYCJY/go-gin-example/internal/service/stats"
	"github.com/EDDYCJY/go-gin-example/internal/service/tag"
	"github.com/EDDYCJY/go-gin-example/internal/setting"
	"github.com/EDDYCJY/go-gin-example/internal/web"
)

// 公开接口：不挂 JWT。读者前台使用。
// 只暴露已发布(state=1)内容；评论只暴露已通过(state=1)。

// @Summary Public: list published articles
// @Produce  json
// @Param page query int false "Page"
// @Param tag_id query int false "TagID"
// @Param category_id query int false "CategoryID"
// @Success 200 {object} web.Response
// @Router /api/public/articles [get]
func PublicGetArticles(c *gin.Context) {
	appG := web.Gin{C: c}
	tagID, categoryID := -1, -1
	if arg := c.Query("tag_id"); arg != "" {
		tagID, _ = strconv.Atoi(arg)
	}
	if arg := c.Query("category_id"); arg != "" {
		categoryID, _ = strconv.Atoi(arg)
	}

	svc := article.Article{
		TagID:      tagID,
		CategoryID: categoryID,
		State:      1, // 强制只看已发布
		PageNum:    web.GetPage(c),
		PageSize:   setting.AppSetting.PageSize,
	}
	total, err := svc.Count()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_COUNT_ARTICLE_FAIL, nil)
		return
	}
	articles, err := svc.GetAll()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_GET_ARTICLES_FAIL, nil)
		return
	}
	if err := like.FillCounts(articles); err != nil {
		logging.Warn(err)
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{
		"lists": articles, "total": total,
	})
}

// @Summary Public: article detail
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Router /api/public/articles/{id} [get]
func PublicGetArticle(c *gin.Context) {
	appG := web.Gin{C: c}
	id, _ := strconv.Atoi(c.Param("id"))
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
	a, err := svc.Get()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_GET_ARTICLE_FAIL, nil)
		return
	}
	if a.State != 1 { // 未发布的不对外展示
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_ARTICLE, nil)
		return
	}
	if err := like.FillOne(a); err != nil {
		logging.Warn(err)
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, a)
}

// @Summary Public: record article view
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Router /api/public/articles/{id}/view [post]
func PublicRecordView(c *gin.Context) {
	appG := web.Gin{C: c}
	id, _ := strconv.Atoi(c.Param("id"))
	if id < 1 {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	if err := stats.RecordView(id, c.ClientIP(), c.GetHeader("User-Agent")); err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}

// @Summary Public: like status
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Router /api/public/articles/{id}/like [get]
func PublicLikeStatus(c *gin.Context) {
	appG := web.Gin{C: c}
	id, _ := strconv.Atoi(c.Param("id"))
	if id < 1 {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	liked, err := like.IsLiked(id, c.ClientIP())
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_LIKE_STATUS_FAIL, nil)
		return
	}
	count, err := like.GetCount(id)
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_LIKE_STATUS_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{"liked": liked, "count": count})
}

// @Summary Public: like an article
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Router /api/public/articles/{id}/like [post]
func PublicLike(c *gin.Context) {
	appG := web.Gin{C: c}
	id, _ := strconv.Atoi(c.Param("id"))
	if id < 1 {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	liked, count, err := like.Like(id, c.ClientIP())
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_LIKE_DB_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{"liked": liked, "count": count})
}

// @Summary Public: unlike an article
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Router /api/public/articles/{id}/like [delete]
func PublicUnlike(c *gin.Context) {
	appG := web.Gin{C: c}
	id, _ := strconv.Atoi(c.Param("id"))
	if id < 1 {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	liked, count, err := like.Unlike(id, c.ClientIP())
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_UNLIKE_DB_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{"liked": liked, "count": count})
}

// @Summary Public: list tags
// @Produce  json
// @Success 200 {object} web.Response
// @Router /api/public/tags [get]
func PublicGetTags(c *gin.Context) {
	appG := web.Gin{C: c}
	svc := tag.Tag{State: 1, PageNum: 0, PageSize: 1000}
	tags, err := svc.GetAll()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_GET_TAGS_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{"lists": tags})
}

// @Summary Public: list categories
// @Produce  json
// @Success 200 {object} web.Response
// @Router /api/public/categories [get]
func PublicGetCategories(c *gin.Context) {
	appG := web.Gin{C: c}
	svc := category.Category{State: 1, PageNum: 0, PageSize: 1000}
	categories, err := svc.GetAll()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_GET_CATEGORIES_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{"lists": categories})
}

// @Summary Public: approved comments of an article
// @Produce  json
// @Param article_id query int true "ArticleID"
// @Success 200 {object} web.Response
// @Router /api/public/comments [get]
func PublicGetComments(c *gin.Context) {
	appG := web.Gin{C: c}
	articleID, _ := strconv.Atoi(c.Query("article_id"))
	if articleID < 1 {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	comments, err := comment.GetApproved(articleID)
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_ADD_COMMENT_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{"lists": comments})
}

// @Summary Public: submit a comment (pending review)
// @Produce  json
// @Param article_id formData int true "ArticleID"
// @Param user_name formData string true "UserName"
// @Param email formData string false "Email"
// @Param content formData string true "Content"
// @Param parent_id formData int false "ParentID"
// @Success 200 {object} web.Response
// @Router /api/public/comments [post]
func PublicSubmitComment(c *gin.Context) {
	appG := web.Gin{C: c}
	form := submitCommentForm{} // 与后台提交表单字段一致，复用校验规则
	httpCode, errCode := web.BindAndValid(c, &form)
	if errCode != errcode.SUCCESS {
		appG.Response(httpCode, errCode, nil)
		return
	}
	svc := comment.Comment{
		ArticleID: form.ArticleID,
		ParentID:  form.ParentID,
		UserName:  form.UserName,
		Email:     form.Email,
		Content:   form.Content,
		IP:        c.ClientIP(),
	}
	if err := svc.Submit(); err != nil {
		switch err {
		case comment.ErrRateLimited:
			appG.Response(http.StatusOK, errcode.ERROR_COMMENT_RATE_LIMIT, nil)
		case comment.ErrSensitive:
			appG.Response(http.StatusOK, errcode.ERROR_COMMENT_SENSITIVE, nil)
		default:
			logging.Warn(err)
			appG.Response(http.StatusInternalServerError, errcode.ERROR_ADD_COMMENT_FAIL, nil)
		}
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}
