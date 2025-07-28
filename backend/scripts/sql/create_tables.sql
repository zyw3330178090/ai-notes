-- 数据库建表语句
-- 创建时间：2025-07-28
-- 数据库：ainotes

-- ==================== users表 ====================
CREATE TABLE `users` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `openid` varchar(50) NOT NULL,
  `username` varchar(50) DEFAULT NULL,
  `avatar` varchar(255) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uni_users_openid` (`openid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ==================== categories表 ====================
CREATE TABLE `categories` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(50) NOT NULL,
  `user_id` bigint unsigned NOT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_categories_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ==================== notes表 ====================
CREATE TABLE `notes` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(255) NOT NULL,
  `content` text,
  `user_id` bigint unsigned NOT NULL,
  `category_id` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `source_type` varchar(20) DEFAULT NULL COMMENT '来源类型：manual/wechat/bilibili/douyin',
  `source_url` text COMMENT '原始链接',
  `source_author` varchar(100) DEFAULT NULL COMMENT '原作者',
  `source_platform` varchar(50) DEFAULT NULL COMMENT '来源平台',
  `publish_time` datetime(3) DEFAULT NULL COMMENT '原内容发布时间',
  `audio_url` text COMMENT '播客音频URL',
  `audio_duration` bigint DEFAULT NULL COMMENT '音频时长(秒)',
  `audio_status` varchar(20) DEFAULT 'pending' COMMENT '音频状态：pending/processing/completed/failed',
  `audio_error` text COMMENT '音频生成错误信息',
  PRIMARY KEY (`id`),
  KEY `fk_notes_category` (`category_id`),
  KEY `idx_notes_user_id` (`user_id`),
  KEY `idx_notes_user_updated` (`user_id`, `updated_at` DESC),
  KEY `idx_notes_user_category` (`user_id`, `category_id`),
  KEY `idx_notes_source_type` (`source_type`),
  KEY `idx_notes_audio_status` (`audio_status`),
  KEY `idx_notes_publish_time` (`publish_time`),
  FULLTEXT KEY `ft_title_content` (`title`, `content`) /*!50100 WITH PARSER `ngram` */,
  CONSTRAINT `fk_notes_category` FOREIGN KEY (`category_id`) REFERENCES `categories` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ==================== audio_settings表 ====================
CREATE TABLE `audio_settings` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `note_id` bigint unsigned NOT NULL,
  `voice_type` varchar(50) NOT NULL,
  `speed` double DEFAULT '1',
  `volume` double DEFAULT '1',
  `background_music` text,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_audio_settings_note_id` (`note_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci; 