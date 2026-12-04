package article

import (
	"log"
	"time"

	"github.com/EDDYCJY/go-gin-example/internal/models"
)

// StartScheduledPublisher 启动定时发布 goroutine：每分钟扫描到点的定时文章并发布。
// 单实例足够；多实例部署时需加分布式锁（如 Redis SETNX）避免重复执行。
func StartScheduledPublisher() {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()

		// 启动时先跑一次，避免刚启动就错过到点的文章
		publishDue()

		for range ticker.C {
			publishDue()
		}
	}()
}

func publishDue() {
	articles, err := models.GetDueScheduledArticles(int(time.Now().Unix()))
	if err != nil {
		log.Printf("[scheduler] 查询定时文章失败: %v", err)
		return
	}
	for _, a := range articles {
		if err := models.PublishScheduledArticle(a.ID); err != nil {
			log.Printf("[scheduler] 发布文章 %d 失败: %v", a.ID, err)
			continue
		}
		// 清掉该文章相关的列表缓存，避免读到旧的"定时"状态
		svc := Article{ID: a.ID}
		svc.invalidateCache()
		log.Printf("[scheduler] 文章 %d 已定时发布", a.ID)
	}
}
