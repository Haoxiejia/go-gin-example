package v1

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/EDDYCJY/go-gin-example/internal/errcode"
	"github.com/EDDYCJY/go-gin-example/internal/logging"
	"github.com/EDDYCJY/go-gin-example/internal/models"
	"github.com/EDDYCJY/go-gin-example/internal/service/comment"
	"github.com/EDDYCJY/go-gin-example/internal/setting"
	"github.com/EDDYCJY/go-gin-example/internal/web"
)

type submitCommentForm struct {
	ArticleID int    `form:"article_id" valid:"Required;Min(1)"`
	ParentID  int    `form:"parent_id"`
	UserName  string `form:"user_name" valid:"Required;MaxSize(100)"`
	Email     string `form:"email" valid:"MaxSize(100)"`
	Content   string `form:"content" valid:"Required;MaxSize(1000)"`
}

// @Summary Submit a comment (pending review)
// @Produce  json
// @Param article_id formData int true "ArticleID"
// @Param parent_id formData int false "ParentID"
// @Param user_name formData string true "UserName"
// @Param email formData string false "Email"
// @Param content formData string true "Content"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/comments [post]
func SubmitComment(c *gin.Context) {
	appG := web.Gin{C: c}
	var form submitCommentForm
	httpCode, errCode := web.BindAndValid(c, &form)
	if errCode != errcode.SUCCESS {
		appG.Response(httpCode, errCode, nil)
		return
	}

	ip := c.ClientIP()
	svc := comment.Comment{
		ArticleID: form.ArticleID,
		ParentID:  form.ParentID,
		UserName:  form.UserName,
		Email:     form.Email,
		Content:   form.Content,
		IP:        ip,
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

// @Summary Get approved comments for an article
// @Produce  json
// @Param article_id query int true "ArticleID"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/comments [get]
func GetApprovedComments(c *gin.Context) {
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

// @Summary Get all comments (admin, with state filter)
// @Produce  json
// @Param state query int false "State"
// @Param page query int false "Page"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/comments/all [get]
func GetAllComments(c *gin.Context) {
	appG := web.Gin{C: c}
	state := -1
	if arg := c.Query("state"); arg != "" {
		state, _ = strconv.Atoi(arg)
	}
	maps := map[string]interface{}{"deleted_on": 0}
	if state >= 0 && state <= 2 {
		maps["state"] = state
	}
	comments, err := models.GetComments(web.GetPage(c), setting.AppSetting.PageSize, maps)
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_ADD_COMMENT_FAIL, nil)
		return
	}
	total, err := models.GetCommentTotal(maps)
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_ADD_COMMENT_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{"lists": comments, "total": total})
}

// @Summary Audit a comment
// @Produce  json
// @Param id path int true "ID"
// @Param state formData int true "State(1=approve,2=spam)"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/comments/{id}/audit [put]
func AuditComment(c *gin.Context) {
	appG := web.Gin{C: c}
	id, _ := strconv.Atoi(c.Param("id"))
	state, _ := strconv.Atoi(c.PostForm("state"))
	if id < 1 || (state != 1 && state != 2) {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	svc := comment.Comment{ID: id}
	m, err := models.GetCommentByID(id)
	if err != nil || m.ID == 0 {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_COMMENT, nil)
		return
	}
	if err := svc.Audit(state); err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_AUDIT_COMMENT_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}

// @Summary Delete a comment
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/comments/{id} [delete]
func DeleteComment(c *gin.Context) {
	appG := web.Gin{C: c}
	id, _ := strconv.Atoi(c.Param("id"))
	if id < 1 {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	svc := comment.Comment{ID: id}
	m, err := models.GetCommentByID(id)
	if err != nil || m.ID == 0 {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_COMMENT, nil)
		return
	}
	if err := svc.Delete(); err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_DELETE_COMMENT_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}
