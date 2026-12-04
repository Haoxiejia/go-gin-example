package models

import "time"

// ArticleView 浏览明细
type ArticleView struct {
	ID        int    `json:"id"`
	ArticleID int    `json:"article_id"`
	IP        string `json:"ip"`
	UA        string `json:"ua"`
	ViewedOn  int    `json:"viewed_on"`
}

func AddArticleView(articleID int, ip, ua string) error {
	return db.Create(&ArticleView{
		ArticleID: articleID, IP: ip, UA: ua, ViewedOn: int(time.Now().Unix()),
	}).Error
}

// ArticleStat 聚合统计
type ArticleStat struct {
	ArticleID int `json:"article_id"`
	PV        int `json:"pv"`
	UV        int `json:"uv"`
	UpdatedOn int `json:"updated_on"`
}

func IncrArticleStat(articleID int) error {
	now := int(time.Now().Unix())
	return db.Exec(
		"INSERT INTO blog_article_stat (article_id, pv, uv, updated_on) VALUES (?, 1, 1, ?) "+
			"ON DUPLICATE KEY UPDATE pv = pv + 1, updated_on = ?",
		articleID, now, now,
	).Error
}

func GetArticleStat(articleID int) (ArticleStat, error) {
	var stat ArticleStat
	err := db.Where("article_id = ?", articleID).First(&stat).Error
	return stat, err
}

// GetTopArticles 按 PV 排行
func GetTopArticles(limit int) ([]ArticleStat, error) {
	var stats []ArticleStat
	err := db.Order("pv desc").Limit(limit).Find(&stats).Error
	return stats, err
}

// OverviewCounts 概览数字
func OverviewCounts() (articles, comments, views int, err error) {
	if err = db.Model(&Article{}).Where("deleted_on = ?", 0).Count(&articles).Error; err != nil {
		return
	}
	if err = db.Model(&Comment{}).Where("deleted_on = ?", 0).Count(&comments).Error; err != nil {
		return
	}
	err = db.Model(&ArticleStat{}).Select("COALESCE(SUM(pv),0)").Row().Scan(&views)
	return
}
