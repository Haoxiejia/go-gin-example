-- 阶段1迁移：分类 + 多标签
-- 执行方式：docker exec -i gin-example-mysql mysql -uroot -prootroot blog < 本文件
-- 可重复执行（IF NOT EXISTS / 判断列是否存在）

-- 1. 分类表
CREATE TABLE IF NOT EXISTS `blog_category` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL DEFAULT '' COMMENT '分类名称',
  `sort` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '排序值，越小越靠前',
  `state` tinyint(3) unsigned NOT NULL DEFAULT '1' COMMENT '0禁用 1启用',
  `created_on` int(10) unsigned DEFAULT '0',
  `modified_on` int(10) unsigned DEFAULT '0',
  `deleted_on` int(10) unsigned DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COMMENT='文章分类';

-- 2. 文章-标签多对多关联表
CREATE TABLE IF NOT EXISTS `blog_article_tag` (
  `article_id` int(10) unsigned NOT NULL,
  `tag_id` int(10) unsigned NOT NULL,
  PRIMARY KEY (`article_id`, `tag_id`),
  KEY `idx_tag` (`tag_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COMMENT='文章与标签关联';

-- 3. 文章表增加 category_id（MySQL 不支持 ADD COLUMN IF NOT EXISTS，用存储过程判断）
SET @col_exists = (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = 'blog' AND TABLE_NAME = 'blog_article' AND COLUMN_NAME = 'category_id'
);
SET @sql = IF(@col_exists = 0,
  'ALTER TABLE `blog_article` ADD COLUMN `category_id` int(10) unsigned NOT NULL DEFAULT 0 COMMENT "分类ID" AFTER `tag_id`',
  'SELECT 1'
);
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 4. 把已有文章的 tag_id 回填到关联表，保证旧数据不丢标签
INSERT IGNORE INTO `blog_article_tag` (`article_id`, `tag_id`)
  SELECT `id`, `tag_id` FROM `blog_article` WHERE `tag_id` > 0 AND `deleted_on` = 0;
