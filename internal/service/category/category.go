package category

import (
	"encoding/json"

	"github.com/EDDYCJY/go-gin-example/internal/gredis"
	"github.com/EDDYCJY/go-gin-example/internal/logging"
	"github.com/EDDYCJY/go-gin-example/internal/models"
	"github.com/EDDYCJY/go-gin-example/internal/service/cache"
)

type Category struct {
	ID    int
	Name  string
	Sort  int
	State int

	PageNum  int
	PageSize int
}

func (c *Category) ExistByName() (bool, error) {
	return models.ExistCategoryByName(c.Name)
}

func (c *Category) ExistByID() (bool, error) {
	return models.ExistCategoryByID(c.ID)
}

func (c *Category) Add() error {
	if err := models.AddCategory(c.Name, c.Sort, c.State); err != nil {
		return err
	}
	c.invalidateCache()
	return nil
}

func (c *Category) Edit() error {
	data := map[string]interface{}{"name": c.Name, "sort": c.Sort}
	if c.State >= 0 {
		data["state"] = c.State
	}
	if err := models.EditCategory(c.ID, data); err != nil {
		return err
	}
	c.invalidateCache()
	return nil
}

func (c *Category) Delete() error {
	if err := models.DeleteCategory(c.ID); err != nil {
		return err
	}
	c.invalidateCache()
	return nil
}

// invalidateCache 写操作后清掉分类列表缓存，失败只记日志不影响写操作
func (c *Category) invalidateCache() {
	if err := gredis.LikeDeletes(cache.CACHE_CATEGORY + "_LIST"); err != nil {
		logging.Warn(err)
	}
}

func (c *Category) GetAll() ([]models.Category, error) {
	cacheKey := cache.Category{Name: c.Name, State: c.State, PageNum: c.PageNum, PageSize: c.PageSize}
	key := cacheKey.GetCategoriesKey()
	if gredis.Exists(key) {
		data, err := gredis.Get(key)
		if err != nil {
			logging.Info(err)
		} else {
			var cached []models.Category
			if jsonErr := json.Unmarshal(data, &cached); jsonErr == nil {
				return cached, nil
			}
		}
	}

	categories, err := models.GetCategories(c.PageNum, c.PageSize, c.getMaps())
	if err != nil {
		return nil, err
	}
	gredis.Set(key, categories, 3600)
	return categories, nil
}

func (c *Category) Count() (int, error) {
	return models.GetCategoryTotal(c.getMaps())
}

func (c *Category) getMaps() map[string]interface{} {
	maps := map[string]interface{}{"deleted_on": 0}
	if c.Name != "" {
		maps["name"] = c.Name
	}
	if c.State >= 0 {
		maps["state"] = c.State
	}
	return maps
}
