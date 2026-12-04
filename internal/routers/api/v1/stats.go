package v1

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/EDDYCJY/go-gin-example/internal/errcode"
	"github.com/EDDYCJY/go-gin-example/internal/models"
	"github.com/EDDYCJY/go-gin-example/internal/service/stats"
	"github.com/EDDYCJY/go-gin-example/internal/web"
)

// @Summary Record an article view
// @Produce  json
// @Param id path int true "ArticleID"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/articles/view/{id} [post]
func RecordView(c *gin.Context) {
	appG := web.Gin{C: c}
	id, _ := strconv.Atoi(c.Param("id"))
	if id < 1 {
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}
	exists, err := models.ExistArticleByID(id)
	if err != nil || !exists {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_ARTICLE, nil)
		return
	}
	if err := stats.RecordView(id, c.ClientIP(), c.GetHeader("User-Agent")); err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}

// @Summary Get dashboard overview
// @Produce  json
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/stats/overview [get]
func GetStatsOverview(c *gin.Context) {
	appG := web.Gin{C: c}
	overview, err := stats.GetOverview()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, overview)
}

// @Summary Get top articles by PV
// @Produce  json
// @Param limit query int false "Limit"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/stats/articles [get]
func GetTopArticles(c *gin.Context) {
	appG := web.Gin{C: c}
	limit := 10
	if arg := c.Query("limit"); arg != "" {
		if n, err := strconv.Atoi(arg); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	items, err := stats.GetTopArticles(limit)
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{"lists": items})
}
