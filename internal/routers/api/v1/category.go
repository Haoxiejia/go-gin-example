package v1

import (
	"net/http"

	"github.com/astaxie/beego/validation"
	"github.com/gin-gonic/gin"
	"github.com/unknwon/com"

	"github.com/EDDYCJY/go-gin-example/internal/errcode"
	"github.com/EDDYCJY/go-gin-example/internal/service/category"
	"github.com/EDDYCJY/go-gin-example/internal/setting"
	"github.com/EDDYCJY/go-gin-example/internal/web"
)

type categoryForm struct {
	Name  string `form:"name" valid:"Required;MaxSize(100)"`
	Sort  int    `form:"sort" valid:"Range(0,999999)"`
	State int    `form:"state" valid:"Range(0,1)"`
}

// @Summary Get multiple categories
// @Produce  json
// @Param name query string false "Name"
// @Param state query int false "State"
// @Param page query int false "Page"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/categories [get]
func GetCategories(c *gin.Context) {
	appG := web.Gin{C: c}
	name := c.Query("name")
	state := -1
	if arg := c.Query("state"); arg != "" {
		state = com.StrTo(arg).MustInt()
	}

	categoryService := category.Category{
		Name:     name,
		State:    state,
		PageNum:  web.GetPage(c),
		PageSize: setting.AppSetting.PageSize,
	}
	categories, err := categoryService.GetAll()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_GET_CATEGORIES_FAIL, nil)
		return
	}
	count, err := categoryService.Count()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_COUNT_CATEGORY_FAIL, nil)
		return
	}

	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]interface{}{
		"lists": categories,
		"total": count,
	})
}

// @Summary Add a category
// @Produce  json
// @Param name formData string true "Name"
// @Param sort formData int false "Sort"
// @Param state formData int false "State"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/categories [post]
func AddCategory(c *gin.Context) {
	appG := web.Gin{C: c}
	var form categoryForm
	httpCode, errCode := web.BindAndValid(c, &form)
	if errCode != errcode.SUCCESS {
		appG.Response(httpCode, errCode, nil)
		return
	}

	categoryService := category.Category{Name: form.Name, Sort: form.Sort, State: form.State}
	exists, err := categoryService.ExistByName()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_EXIST_CATEGORY_FAIL, nil)
		return
	}
	if exists {
		appG.Response(http.StatusOK, errcode.ERROR_EXIST_CATEGORY, nil)
		return
	}
	if err := categoryService.Add(); err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_ADD_CATEGORY_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}

// @Summary Update a category
// @Produce  json
// @Param id path int true "ID"
// @Param name formData string true "Name"
// @Param sort formData int false "Sort"
// @Param state formData int false "State"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/categories/{id} [put]
func EditCategory(c *gin.Context) {
	appG := web.Gin{C: c}
	id := com.StrTo(c.Param("id")).MustInt()
	valid := validation.Validation{}
	valid.Min(id, 1, "id").Message("ID必须大于0")
	if valid.HasErrors() {
		web.MarkErrors(valid.Errors)
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}

	var form categoryForm
	httpCode, errCode := web.BindAndValid(c, &form)
	if errCode != errcode.SUCCESS {
		appG.Response(httpCode, errCode, nil)
		return
	}

	categoryService := category.Category{ID: id, Name: form.Name, Sort: form.Sort, State: form.State}
	exists, err := categoryService.ExistByID()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_EXIST_CATEGORY_FAIL, nil)
		return
	}
	if !exists {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_CATEGORY, nil)
		return
	}
	if err := categoryService.Edit(); err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_EDIT_CATEGORY_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}

// @Summary Delete a category
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /api/v1/categories/{id} [delete]
func DeleteCategory(c *gin.Context) {
	appG := web.Gin{C: c}
	id := com.StrTo(c.Param("id")).MustInt()
	valid := validation.Validation{}
	valid.Min(id, 1, "id").Message("ID必须大于0")
	if valid.HasErrors() {
		web.MarkErrors(valid.Errors)
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}

	categoryService := category.Category{ID: id}
	exists, err := categoryService.ExistByID()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_EXIST_CATEGORY_FAIL, nil)
		return
	}
	if !exists {
		appG.Response(http.StatusOK, errcode.ERROR_NOT_EXIST_CATEGORY, nil)
		return
	}
	if err := categoryService.Delete(); err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_DELETE_CATEGORY_FAIL, nil)
		return
	}
	appG.Response(http.StatusOK, errcode.SUCCESS, nil)
}
