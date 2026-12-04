-- 阶段4迁移：评论 + 审核
CREATE TABLE IF NOT EXISTS `blog_comment` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `article_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '文章ID',
  `parent_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '父评论ID，0为顶层',
  `user_name` varchar(100) NOT NULL DEFAULT '' COMMENT '昵称',
  `email` varchar(100) NOT NULL DEFAULT '' COMMENT '邮箱',
  `content` varchar(1000) NOT NULL DEFAULT '' COMMENT '评论内容',
  `state` tinyint(3) unsigned NOT NULL DEFAULT '0' COMMENT '0待审 1通过 2垃圾',
  `ip` varchar(50) NOT NULL DEFAULT '' COMMENT '提交IP',
  `created_on` int(10) unsigned DEFAULT '0',
  `modified_on` int(10) unsigned DEFAULT '0',
  `deleted_on` int(10) unsigned DEFAULT '0',
  PRIMARY KEY (`id`),
  KEY `idx_article` (`article_id`),
  KEY `idx_state` (`state`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COMMENT='文章评论';
