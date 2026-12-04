package stats

import (
	"encoding/json"

	"github.com/EDDYCJY/go-gin-example/internal/gredis"
	"github.com/EDDYCJY/go-gin-example/internal/logging"
	"github.com/EDDYCJY/go-gin-example/internal/models"
	"github.com/EDDYCJY/go-gin-example/internal/service/cache"
)

// RecordView 记录一次阅读：写明细 + 增加聚合计数。
// 生产环境可先用 Redis INCR 缓冲再定时落库；学习项目直接写库更简单可靠。
func RecordView(articleID int, ip, ua string) error {
	if err := models.AddArticleView(articleID, ip, ua); err != nil {
		return err
	}
	if err := models.IncrArticleStat(articleID); err != nil {
		return err
	}
	// 清掉统计缓存，让仪表盘及时反映
	_ = gredis.LikeDeletes(cache.CACHE_STATS)
	return nil
}

type Overview struct {
	Articles int `json:"articles"`
	Comments int `json:"comments"`
	Views    int `json:"views"`
}

const overviewKey = cache.CACHE_STATS + "_OVERVIEW"

func GetOverview() (Overview, error) {
	if gredis.Exists(overviewKey) {
		data, err := gredis.Get(overviewKey)
		if err == nil {
			var cached Overview
			if json.Unmarshal(data, &cached) == nil {
				return cached, nil
			}
		} else {
			logging.Info(err)
		}
	}

	a, c, v, err := models.OverviewCounts()
	if err != nil {
		return Overview{}, err
	}
	result := Overview{Articles: a, Comments: c, Views: v}
	gredis.Set(overviewKey, result, 300)
	return result, nil
}

type RankItem struct {
	ArticleID int    `json:"article_id"`
	Title     string `json:"title"`
	PV        int    `json:"pv"`
	UV        int    `json:"uv"`
}

func GetTopArticles(limit int) ([]RankItem, error) {
	stats, err := models.GetTopArticles(limit)
	if err != nil {
		return nil, err
	}
	items := make([]RankItem, 0, len(stats))
	for _, s := range stats {
		article, err := models.GetArticle(s.ArticleID)
		title := ""
		if err == nil && article != nil {
			title = article.Title
		}
		items = append(items, RankItem{
			ArticleID: s.ArticleID, Title: title, PV: s.PV, UV: s.UV,
		})
	}
	return items, nil
}
