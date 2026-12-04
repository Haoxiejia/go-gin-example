package comment

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/EDDYCJY/go-gin-example/internal/gredis"
	"github.com/EDDYCJY/go-gin-example/internal/logging"
	"github.com/EDDYCJY/go-gin-example/internal/models"
	"github.com/EDDYCJY/go-gin-example/internal/service/cache"
)

// 敏感词表（学习项目用硬编码，生产可挪到配置/DB）
var sensitiveWords = []string{"垃圾", "广告", "fuck"}

var (
	ErrRateLimited = errors.New("评论太频繁，请稍后再试")
	ErrSensitive   = errors.New("评论包含敏感词")
)

type Comment struct {
	ID        int
	ArticleID int
	ParentID  int
	UserName  string
	Email     string
	Content   string
	State     int
	IP        string
}

// Submit 提交评论（state=0 待审），含限流与敏感词过滤
func (c *Comment) Submit() error {
	// 先做敏感词过滤：被拒的内容不应消耗限流配额
	lower := strings.ToLower(c.Content)
	for _, w := range sensitiveWords {
		if strings.Contains(lower, strings.ToLower(w)) {
			return ErrSensitive
		}
	}

	// 同 IP 60 秒限流：SETNX
	key := fmt.Sprintf("COMMENT_RATE_%s", c.IP)
	locked, err := gredis.SetNX(key, 1, 60)
	if err != nil {
		logging.Warn(err)
	} else if !locked {
		return ErrRateLimited
	}

	record := &models.Comment{
		ArticleID: c.ArticleID,
		ParentID:  c.ParentID,
		UserName:  c.UserName,
		Email:     c.Email,
		Content:   c.Content,
		State:     0,
		IP:        c.IP,
	}
	if err := models.AddComment(record); err != nil {
		return err
	}
	c.invalidateCache()
	return nil
}

// Audit 审核评论（state: 1通过 / 2垃圾）
func (c *Comment) Audit(state int) error {
	if err := models.AuditComment(c.ID, state); err != nil {
		return err
	}
	c.invalidateCache()
	return nil
}

// Delete 删除评论
func (c *Comment) Delete() error {
	if err := models.DeleteComment(c.ID); err != nil {
		return err
	}
	c.invalidateCache()
	return nil
}

func (c *Comment) invalidateCache() {
	if err := gredis.LikeDeletes(cache.CACHE_COMMENT + "_LIST"); err != nil {
		logging.Warn(err)
	}
}

// GetApproved 获取某篇文章已通过的评论（前台展示用）
func GetApproved(articleID int) ([]models.Comment, error) {
	key := fmt.Sprintf("%s_LIST_ARTICLE_%d_APPROVED", cache.CACHE_COMMENT, articleID)
	if gredis.Exists(key) {
		data, err := gredis.Get(key)
		if err == nil {
			var cached []models.Comment
			if json.Unmarshal(data, &cached) == nil {
				return cached, nil
			}
		}
	}

	comments, err := models.GetComments(0, 0, map[string]interface{}{
		"article_id": articleID, "state": 1, "deleted_on": 0,
	})
	if err != nil {
		return nil, err
	}
	gredis.Set(key, comments, 600)
	return comments, nil
}
