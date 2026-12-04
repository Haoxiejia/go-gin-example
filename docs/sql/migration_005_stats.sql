-- 阶段5迁移：阅读统计
CREATE TABLE IF NOT EXISTS `blog_article_view` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `article_id` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '文章ID',
  `ip` varchar(50) NOT NULL DEFAULT '' COMMENT '访客IP',
  `ua` varchar(255) NOT NULL DEFAULT '' COMMENT 'User-Agent',
  `viewed_on` int(10) unsigned DEFAULT '0' COMMENT '浏览时间',
  PRIMARY KEY (`id`),
  KEY `idx_article` (`article_id`),
  KEY `idx_time` (`viewed_on`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COMMENT='文章浏览明细（可定期清理）';

CREATE TABLE IF NOT EXISTS `blog_article_stat` (
  `article_id` int(10) unsigned NOT NULL,
  `pv` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '浏览量',
  `uv` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '独立访客数',
  `updated_on` int(10) unsigned DEFAULT '0',
  PRIMARY KEY (`article_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COMMENT='文章阅读聚合统计';
