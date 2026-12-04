package models

import "github.com/jinzhu/gorm"

type Media struct {
	Model

	Filename     string `json:"filename"`
	OriginalName string `json:"original_name"`
	StorageType  string `json:"storage_type"`
	ObjectKey    string `json:"object_key"`
	URL          string `json:"url"`
	ThumbURL     string `json:"thumb_url"`
	Mime         string `json:"mime"`
	Size         int    `json:"size"`
	CreatedBy    string `json:"created_by"`
}

func AddMedia(m *Media) error {
	return db.Create(m).Error
}

func GetMedia(pageNum, pageSize int, maps interface{}) ([]Media, error) {
	var medias []Media
	query := db.Where(maps).Order("id desc")
	if pageSize > 0 && pageNum > 0 {
		query = query.Offset(pageNum).Limit(pageSize)
	}
	err := query.Find(&medias).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return medias, nil
}

func GetMediaTotal(maps interface{}) (int, error) {
	var count int
	if err := db.Model(&Media{}).Where(maps).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func GetMediaByID(id int) (*Media, error) {
	var m Media
	err := db.Where("id = ? AND deleted_on = ?", id, 0).First(&m).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return &m, nil
}

func DeleteMedia(id int) error {
	return db.Where("id = ?", id).Delete(&Media{}).Error
}
