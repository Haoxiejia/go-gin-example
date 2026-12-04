-- 阶段2迁移：草稿/发布状态流
-- 执行方式：docker exec -i gin-example-mysql mysql -uroot -prootroot blog < 本文件
-- state 语义扩展（列本身是 tinyint，无需改结构）：
--   0 草稿  1 发布  2 待审  3 归档  4 定时发布

-- 增加定时发布时间字段（Unix 秒，0 表示非定时）
SET @col_exists = (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = 'blog' AND TABLE_NAME = 'blog_article' AND COLUMN_NAME = 'scheduled_at'
);
SET @sql = IF(@col_exists = 0,
  'ALTER TABLE `blog_article` ADD COLUMN `scheduled_at` int(10) unsigned NOT NULL DEFAULT 0 COMMENT "定时发布时间(Unix秒)" AFTER `state`',
  'SELECT 1'
);
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
