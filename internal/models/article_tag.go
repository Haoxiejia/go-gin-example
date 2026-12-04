package models

// ArticleTag 文章与标签的多对多关联（手动维护）
// 注意：这里刻意用 db.Table("blog_article_tag") + 原生 SQL，
// 因为 gorm 的 DefaultTableNameHandler 会给 TableName() 返回值再加 blog_ 前缀，
// 导致表名变成 blog_blog_article_tag。显式写全表名最可靠。
type ArticleTag struct {
	ArticleID int `json:"article_id"`
	TagID     int `json:"tag_id"`
}

const articleTagTable = "blog_article_tag"

// GetTagIDsByArticleID 查询某篇文章关联的所有标签 ID
func GetTagIDsByArticleID(articleID int) ([]int, error) {
	var ids []int
	err := db.Table(articleTagTable).Where("article_id = ?", articleID).Pluck("tag_id", &ids).Error
	return ids, err
}

// ReplaceArticleTags 重置文章的标签关联：先删旧再插新（事务）
func ReplaceArticleTags(articleID int, tagIDs []int) error {
	tx := db.Begin()
	if err := tx.Error; err != nil {
		return err
	}

	if err := tx.Exec("DELETE FROM "+articleTagTable+" WHERE article_id = ?", articleID).Error; err != nil {
		tx.Rollback()
		return err
	}

	for _, tagID := range tagIDs {
		if err := tx.Exec("INSERT INTO "+articleTagTable+" (article_id, tag_id) VALUES (?, ?)", articleID, tagID).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

// DeleteArticleTags 删除某篇文章的所有标签关联
func DeleteArticleTags(articleID int) error {
	return db.Exec("DELETE FROM "+articleTagTable+" WHERE article_id = ?", articleID).Error
}

// GetTagIDsByArticleIDs 批量查询多篇文章的标签关联，返回 articleID -> []tagID
func GetTagIDsByArticleIDs(articleIDs []int) (map[int][]int, error) {
	result := make(map[int][]int)
	if len(articleIDs) == 0 {
		return result, nil
	}
	var rows []ArticleTag
	if err := db.Table(articleTagTable).Where("article_id IN (?)", articleIDs).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ArticleID] = append(result[row.ArticleID], row.TagID)
	}
	return result, nil
}

// GetTagsByIDs 按 ID 批量查询标签（只取未删除的）
func GetTagsByIDs(ids []int) ([]Tag, error) {
	var tags []Tag
	if len(ids) == 0 {
		return tags, nil
	}
	err := db.Where("id IN (?) AND deleted_on = ?", ids, 0).Find(&tags).Error
	return tags, err
}

// FillArticleTags 为一批文章填充多标签字段，避免 N+1 查询
func FillArticleTags(articles []*Article) error {
	if len(articles) == 0 {
		return nil
	}

	ids := make([]int, 0, len(articles))
	for _, article := range articles {
		ids = append(ids, article.ID)
	}

	articleTagMap, err := GetTagIDsByArticleIDs(ids)
	if err != nil {
		return err
	}

	allTagIDs := make([]int, 0)
	for _, tagIDs := range articleTagMap {
		allTagIDs = append(allTagIDs, tagIDs...)
	}
	tags, err := GetTagsByIDs(allTagIDs)
	if err != nil {
		return err
	}
	tagMap := make(map[int]Tag, len(tags))
	for _, tag := range tags {
		tagMap[tag.ID] = tag
	}

	for _, article := range articles {
		tagIDs := articleTagMap[article.ID]
		article.Tags = make([]Tag, 0, len(tagIDs))
		for _, tagID := range tagIDs {
			if tag, ok := tagMap[tagID]; ok {
				article.Tags = append(article.Tags, tag)
			}
		}
	}

	return nil
}
