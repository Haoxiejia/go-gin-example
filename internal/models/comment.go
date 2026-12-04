package models

import "github.com/jinzhu/gorm"

type Comment struct {
	Model

	ArticleID int    `json:"article_id"`
	ParentID  int    `json:"parent_id"`
	UserName  string `json:"user_name"`
	Email     string `json:"email"`
	Content   string `json:"content"`
	State     int    `json:"state"`
	IP        string `json:"ip"`
}

func AddComment(c *Comment) error {
	return db.Create(c).Error
}

func GetComments(pageNum, pageSize int, maps interface{}) ([]Comment, error) {
	var comments []Comment
	query := db.Where(maps).Order("id desc")
	if pageSize > 0 && pageNum > 0 {
		query = query.Offset(pageNum).Limit(pageSize)
	}
	err := query.Find(&comments).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return comments, nil
}

func GetCommentTotal(maps interface{}) (int, error) {
	var count int
	if err := db.Model(&Comment{}).Where(maps).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func GetCommentByID(id int) (*Comment, error) {
	var c Comment
	err := db.Where("id = ? AND deleted_on = ?", id, 0).First(&c).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return &c, nil
}

func AuditComment(id, state int) error {
	return db.Model(&Comment{}).Where("id = ? AND deleted_on = ?", id, 0).
		Updates(map[string]interface{}{"state": state}).Error
}

func DeleteComment(id int) error {
	return db.Where("id = ?", id).Delete(&Comment{}).Error
}
