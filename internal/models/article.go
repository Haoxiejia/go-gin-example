package models

import (
	"github.com/jinzhu/gorm"
)

type Article struct {
	Model

	TagID      int      `json:"tag_id" gorm:"index"`
	CategoryID int      `json:"category_id" gorm:"index"`
	Tag        Tag      `json:"tag"`
	Category   Category `json:"category"`

	// Tags 多标签，由 service 层手动填充（gorm:"-" 让 gorm 不参与自动关联）
	Tags          []Tag  `json:"tags" gorm:"-"`
	Title         string `json:"title"`
	Desc          string `json:"desc"`
	Content       string `json:"content"`
	CoverImageUrl string `json:"cover_image_url"`
	CreatedBy     string `json:"created_by"`
	ModifiedBy    string `json:"modified_by"`
	State         int    `json:"state"`
	ScheduledAt   int    `json:"scheduled_at"`

	// LikeCount 点赞数，不落库，由 handler 按需填充（避免文章缓存存到过期计数）
	LikeCount int `json:"like_count" gorm:"-"`
}

// ExistArticleByID checks if an article exists based on ID
func ExistArticleByID(id int) (bool, error) {
	var article Article
	err := db.Select("id").Where("id = ? AND deleted_on = ? ", id, 0).First(&article).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return false, err
	}

	if article.ID > 0 {
		return true, nil
	}

	return false, nil
}

// GetArticleTotal gets the total number of articles based on the constraints
func GetArticleTotal(maps interface{}) (int, error) {
	var count int
	if err := db.Model(&Article{}).Where(maps).Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}

// GetArticles gets a list of articles based on paging constraints
func GetArticles(pageNum int, pageSize int, maps interface{}) ([]*Article, error) {
	var articles []*Article
	err := db.Preload("Tag").Preload("Category").Where(maps).Offset(pageNum).Limit(pageSize).Find(&articles).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	return articles, nil
}

// GetArticle Get a single article based on ID
func GetArticle(id int) (*Article, error) {
	var article Article
	err := db.Where("id = ? AND deleted_on = ? ", id, 0).First(&article).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	err = db.Model(&article).Related(&article.Tag).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// 关联分类（category_id 为 0 时 gorm 不会填充，保持零值即可）
	if article.CategoryID > 0 {
		err = db.Model(&article).Related(&article.Category).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}

	// 填充多标签
	tagIDs, err := GetTagIDsByArticleID(article.ID)
	if err != nil {
		return nil, err
	}
	if len(tagIDs) > 0 {
		var tags []Tag
		if err := db.Where("id IN (?) AND deleted_on = ?", tagIDs, 0).Find(&tags).Error; err != nil {
			return nil, err
		}
		article.Tags = tags
	}

	return &article, nil
}

// EditArticle modify a single article
func EditArticle(id int, data interface{}) error {
	if err := db.Model(&Article{}).Where("id = ? AND deleted_on = ? ", id, 0).Updates(data).Error; err != nil {
		return err
	}

	return nil
}

// AddArticle add a single article, returns the new article ID
func AddArticle(data map[string]interface{}) (int, error) {
	categoryID := 0
	if v, ok := data["category_id"]; ok {
		categoryID = v.(int)
	}
	scheduledAt := 0
	if v, ok := data["scheduled_at"]; ok {
		scheduledAt = v.(int)
	}

	article := Article{
		TagID:         data["tag_id"].(int),
		CategoryID:    categoryID,
		Title:         data["title"].(string),
		Desc:          data["desc"].(string),
		Content:       data["content"].(string),
		CreatedBy:     data["created_by"].(string),
		State:         data["state"].(int),
		ScheduledAt:   scheduledAt,
		CoverImageUrl: data["cover_image_url"].(string),
	}
	if err := db.Create(&article).Error; err != nil {
		return 0, err
	}

	return article.ID, nil
}

// DeleteArticle delete a single article
func DeleteArticle(id int) error {
	if err := db.Where("id = ?", id).Delete(Article{}).Error; err != nil {
		return err
	}

	return nil
}

// GetDueScheduledArticles 查询到点该自动发布的定时文章（state=4 且 scheduled_at<=now，未删除）
func GetDueScheduledArticles(now int) ([]*Article, error) {
	var articles []*Article
	err := db.Where("state = ? AND scheduled_at > 0 AND scheduled_at <= ? AND deleted_on = ?", 4, now, 0).Find(&articles).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return articles, nil
}

// PublishScheduledArticle 把定时文章转为已发布（state=1）
func PublishScheduledArticle(id int) error {
	return db.Model(&Article{}).Where("id = ? AND state = ? AND deleted_on = ?", id, 4, 0).
		Updates(map[string]interface{}{"state": 1, "scheduled_at": 0}).Error
}

// SetArticleState 直接设置文章状态（用于发布/归档快捷操作）
func SetArticleState(id, state int) error {
	return db.Model(&Article{}).Where("id = ? AND deleted_on = ?", id, 0).
		Updates(map[string]interface{}{"state": state, "scheduled_at": 0}).Error
}

// CleanAllArticle clear all article
func CleanAllArticle() error {
	if err := db.Unscoped().Where("deleted_on != ? ", 0).Delete(&Article{}).Error; err != nil {
		return err
	}

	return nil
}
