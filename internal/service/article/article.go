package article

import (
	"encoding/json"

	"github.com/EDDYCJY/go-gin-example/internal/gredis"
	"github.com/EDDYCJY/go-gin-example/internal/logging"
	"github.com/EDDYCJY/go-gin-example/internal/models"
	"github.com/EDDYCJY/go-gin-example/internal/service/cache"
)

type Article struct {
	ID            int
	TagID         int
	CategoryID    int
	TagIDs        []int
	Title         string
	Desc          string
	Content       string
	CoverImageUrl string
	State         int
	ScheduledAt   int
	CreatedBy     string
	ModifiedBy    string

	PageNum  int
	PageSize int
}

func (a *Article) Add() error {
	article := map[string]interface{}{
		"tag_id":          a.TagID,
		"category_id":     a.CategoryID,
		"title":           a.Title,
		"desc":            a.Desc,
		"content":         a.Content,
		"created_by":      a.CreatedBy,
		"cover_image_url": a.CoverImageUrl,
		"state":           a.State,
		"scheduled_at":    a.ScheduledAt,
	}

	articleID, err := models.AddArticle(article)
	if err != nil {
		return err
	}

	// 多标签关联：未传 tag_ids 时退化为使用主标签 tag_id
	tagIDs := a.TagIDs
	if len(tagIDs) == 0 && a.TagID > 0 {
		tagIDs = []int{a.TagID}
	}
	if len(tagIDs) > 0 {
		// 主标签取第一个，保证按 tag_id 筛选仍可用（tag_id 列是单值索引）
		if err := models.EditArticle(articleID, map[string]interface{}{"tag_id": tagIDs[0]}); err != nil {
			return err
		}
		if err := models.ReplaceArticleTags(articleID, tagIDs); err != nil {
			return err
		}
	}

	a.invalidateCache()
	return nil
}

func (a *Article) Edit() error {
	if err := models.EditArticle(a.ID, map[string]interface{}{
		"tag_id":          a.TagID,
		"category_id":     a.CategoryID,
		"title":           a.Title,
		"desc":            a.Desc,
		"content":         a.Content,
		"cover_image_url": a.CoverImageUrl,
		"state":           a.State,
		"scheduled_at":    a.ScheduledAt,
		"modified_by":     a.ModifiedBy,
	}); err != nil {
		return err
	}

	// 传了 tag_ids 才替换关联；未传时保留原关联
	if len(a.TagIDs) > 0 {
		if err := models.ReplaceArticleTags(a.ID, a.TagIDs); err != nil {
			return err
		}
	}

	a.invalidateCache()
	return nil
}

func (a *Article) Get() (*models.Article, error) {
	var cacheArticle *models.Article

	cache := cache.Article{ID: a.ID}
	key := cache.GetArticleKey()
	if gredis.Exists(key) {
		data, err := gredis.Get(key)
		if err != nil {
			logging.Info(err)
		} else {
			json.Unmarshal(data, &cacheArticle)
			return cacheArticle, nil
		}
	}

	article, err := models.GetArticle(a.ID)
	if err != nil {
		return nil, err
	}

	gredis.Set(key, article, 3600)
	return article, nil
}

func (a *Article) GetAll() ([]*models.Article, error) {
	var (
		articles, cacheArticles []*models.Article
	)

	cache := cache.Article{
		TagID:      a.TagID,
		CategoryID: a.CategoryID,
		State:      a.State,

		PageNum:  a.PageNum,
		PageSize: a.PageSize,
	}
	key := cache.GetArticlesKey()
	if gredis.Exists(key) {
		data, err := gredis.Get(key)
		if err != nil {
			logging.Info(err)
		} else {
			json.Unmarshal(data, &cacheArticles)
			return cacheArticles, nil
		}
	}

	articles, err := models.GetArticles(a.PageNum, a.PageSize, a.getMaps())
	if err != nil {
		return nil, err
	}

	// 批量填充多标签，避免 N+1
	if err := models.FillArticleTags(articles); err != nil {
		return nil, err
	}

	gredis.Set(key, articles, 3600)
	return articles, nil
}

func (a *Article) Delete() error {
	if err := models.DeleteArticle(a.ID); err != nil {
		return err
	}
	if err := models.DeleteArticleTags(a.ID); err != nil {
		return err
	}

	a.invalidateCache()
	return nil
}

// invalidateCache 写操作后清掉文章列表缓存与当前文章的详情缓存，
// 避免读到 1 小时内的旧数据。缓存失效失败不影响写操作本身，只记日志。
func (a *Article) invalidateCache() {
	if err := gredis.LikeDeletes(cache.CACHE_ARTICLE + "_LIST"); err != nil {
		logging.Warn(err)
	}
	if a.ID > 0 {
		if _, err := gredis.Delete((&cache.Article{ID: a.ID}).GetArticleKey()); err != nil {
			logging.Warn(err)
		}
	}
}

func (a *Article) ExistByID() (bool, error) {
	return models.ExistArticleByID(a.ID)
}

// SetState 改变文章状态并清缓存
func (a *Article) SetState(state int) error {
	if err := models.SetArticleState(a.ID, state); err != nil {
		return err
	}
	a.invalidateCache()
	return nil
}

func (a *Article) Count() (int, error) {
	return models.GetArticleTotal(a.getMaps())
}

func (a *Article) getMaps() map[string]interface{} {
	maps := make(map[string]interface{})
	maps["deleted_on"] = 0
	if a.State != -1 {
		maps["state"] = a.State
	}
	if a.TagID != -1 {
		maps["tag_id"] = a.TagID
	}
	if a.CategoryID != -1 {
		maps["category_id"] = a.CategoryID
	}

	return maps
}
