-- 阶段6迁移：文章点赞
-- 执行方式：docker exec -i gin-example-mysql mysql -uroot -prootroot blog < 本文件
-- 不设 deleted_on：取消点赞为物理删除（便于重新点赞不撞唯一键）
CREATE TABLE IF NOT EXISTS `blog_article_like` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `article_id` int(10) unsigned NOT NULL COMMENT '文章ID',
  `ip` varchar(50) NOT NULL DEFAULT '' COMMENT '访客IP（匿名点赞去重）',
  `created_on` int(10) unsigned DEFAULT '0' COMMENT '点赞时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_article_ip` (`article_id`, `ip`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COMMENT='文章点赞';
