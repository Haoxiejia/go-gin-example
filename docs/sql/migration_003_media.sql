-- 阶段3迁移：媒体库
CREATE TABLE IF NOT EXISTS `blog_media` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `filename` varchar(255) NOT NULL DEFAULT '' COMMENT '存储文件名',
  `original_name` varchar(255) NOT NULL DEFAULT '' COMMENT '原始文件名',
  `storage_type` varchar(20) NOT NULL DEFAULT 'local' COMMENT '存储类型 local/s3',
  `object_key` varchar(500) NOT NULL DEFAULT '' COMMENT '存储对象键',
  `url` varchar(500) NOT NULL DEFAULT '' COMMENT '访问URL',
  `thumb_url` varchar(500) NOT NULL DEFAULT '' COMMENT '缩略图URL',
  `mime` varchar(100) NOT NULL DEFAULT '' COMMENT 'MIME类型',
  `size` int(10) unsigned NOT NULL DEFAULT '0' COMMENT '字节数',
  `created_by` varchar(100) NOT NULL DEFAULT '',
  `created_on` int(10) unsigned DEFAULT '0',
  `modified_on` int(10) unsigned DEFAULT '0',
  `deleted_on` int(10) unsigned DEFAULT '0',
  PRIMARY KEY (`id`),
  KEY `idx_storage` (`storage_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COMMENT='媒体库';
