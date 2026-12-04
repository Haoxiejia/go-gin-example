package models

import (
	"time"

	"github.com/jinzhu/gorm"
)

// ArticleLike 文章点赞记录。
// 刻意不嵌入 Model：软删除回调会把 DELETE 改成 UPDATE deleted_on，导致唯一键冲突（重新点赞会失败）。
type ArticleLike struct {
	ID        int    `json:"id"`
	ArticleID int    `json:"article_id"`
	IP        string `json:"ip"`
	CreatedOn int    `json:"created_on"`
}

func AddArticleLike(articleID int, ip string) error {
	return db.Create(&ArticleLike{
		ArticleID: articleID,
		IP:        ip,
		CreatedOn: int(time.Now().Unix()),
	}).Error
}

func DeleteArticleLike(articleID int, ip string) error {
	return db.Where("article_id = ? AND ip = ?", articleID, ip).Delete(&ArticleLike{}).Error
}

func IsArticleLiked(articleID int, ip string) (bool, error) {
	var like ArticleLike
	err := db.Where("article_id = ? AND ip = ?", articleID, ip).First(&like).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	return like.ID > 0, nil
}

func CountArticleLikes(articleID int) (int, error) {
	var count int
	err := db.Model(&ArticleLike{}).Where("article_id = ?", articleID).Count(&count).Error
	return count, err
}
