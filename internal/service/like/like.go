package like

import (
	"encoding/json"
	"fmt"

	"github.com/EDDYCJY/go-gin-example/internal/gredis"
	"github.com/EDDYCJY/go-gin-example/internal/logging"
	"github.com/EDDYCJY/go-gin-example/internal/models"
	"github.com/EDDYCJY/go-gin-example/internal/service/cache"
)

func countKey(articleID int) string {
	return fmt.Sprintf("%s_COUNT_%d", cache.CACHE_LIKE, articleID)
}

// GetCount 获取点赞数（缓存优先，miss 查库）
func GetCount(articleID int) (int, error) {
	key := countKey(articleID)
	if gredis.Exists(key) {
		data, err := gredis.Get(key)
		if err == nil {
			var count int
			if json.Unmarshal(data, &count) == nil {
				return count, nil
			}
		} else {
			logging.Info(err)
		}
	}

	count, err := models.CountArticleLikes(articleID)
	if err != nil {
		return 0, err
	}
	gredis.Set(key, count, 3600)
	return count, nil
}

// IsLiked 判断某 IP 是否已点赞
func IsLiked(articleID int, ip string) (bool, error) {
	return models.IsArticleLiked(articleID, ip)
}

// Like 点赞（幂等：重复点赞返回当前状态不报错）
func Like(articleID int, ip string) (bool, int, error) {
	// 先判断是否已赞，避免重复插入撞唯一键
	liked, err := IsLiked(articleID, ip)
	if err != nil {
		return false, 0, err
	}
	if !liked {
		if err := models.AddArticleLike(articleID, ip); err != nil {
			return false, 0, err
		}
	}
	_, _ = gredis.Delete(countKey(articleID))
	count, err := GetCount(articleID)
	return true, count, err
}

// Unlike 取消点赞（幂等）
func Unlike(articleID int, ip string) (bool, int, error) {
	if err := models.DeleteArticleLike(articleID, ip); err != nil {
		return false, 0, err
	}
	_, _ = gredis.Delete(countKey(articleID))
	count, err := GetCount(articleID)
	return false, count, err
}

// FillCounts 为一批文章填充点赞数
func FillCounts(articles []*models.Article) error {
	for _, article := range articles {
		count, err := GetCount(article.ID)
		if err != nil {
			return err
		}
		article.LikeCount = count
	}
	return nil
}

// FillOne 为单篇文章填充点赞数
func FillOne(article *models.Article) error {
	count, err := GetCount(article.ID)
	if err != nil {
		return err
	}
	article.LikeCount = count
	return nil
}
