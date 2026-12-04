package models

import "github.com/jinzhu/gorm"

// Category 文章分类
type Category struct {
	Model

	Name  string `json:"name"`
	Sort  int    `json:"sort"`
	State int    `json:"state"`
}

// ExistCategoryByName 判断同名分类是否已存在（未删除的）
func ExistCategoryByName(name string) (bool, error) {
	var category Category
	err := db.Select("id").Where("name = ? AND deleted_on = ?", name, 0).First(&category).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return false, err
	}
	return category.ID > 0, nil
}

// ExistCategoryByID 判断分类是否存在（未删除的）
func ExistCategoryByID(id int) (bool, error) {
	var category Category
	err := db.Select("id").Where("id = ? AND deleted_on = ?", id, 0).First(&category).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return false, err
	}
	return category.ID > 0, nil
}

// AddCategory 新增分类
func AddCategory(name string, sort, state int) error {
	return db.Create(&Category{Name: name, Sort: sort, State: state}).Error
}

// GetCategories 分页获取分类列表
func GetCategories(pageNum, pageSize int, maps interface{}) ([]Category, error) {
	var categories []Category
	query := db.Where(maps).Order("sort asc, id asc")
	if pageSize > 0 && pageNum > 0 {
		query = query.Offset(pageNum).Limit(pageSize)
	}
	err := query.Find(&categories).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return categories, nil
}

// GetCategoryTotal 统计分类数量
func GetCategoryTotal(maps interface{}) (int, error) {
	var count int
	if err := db.Model(&Category{}).Where(maps).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// GetCategory 获取单个分类
func GetCategory(id int) (*Category, error) {
	var category Category
	err := db.Where("id = ? AND deleted_on = ?", id, 0).First(&category).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return &category, nil
}

// EditCategory 修改分类
func EditCategory(id int, data interface{}) error {
	return db.Model(&Category{}).Where("id = ? AND deleted_on = ?", id, 0).Updates(data).Error
}

// DeleteCategory 软删除分类
func DeleteCategory(id int) error {
	return db.Where("id = ?", id).Delete(&Category{}).Error
}
