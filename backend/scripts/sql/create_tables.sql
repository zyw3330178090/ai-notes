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
  `is_deleted` tinyint(1) DEFAULT 0 COMMENT '逻辑删除标记：0-未删除，1-已删除',
  `source_type` varchar(20) DEFAULT NULL COMMENT '来源类型：manual/wechat/bilibili',
  `source_url` text COMMENT '原始链接或OSS地址',
  `content_vector` JSON DEFAULT NULL COMMENT '内容向量化字段，用于RAG检索',
  `title_vector` JSON DEFAULT NULL COMMENT '标题向量化字段，用于RAG检索',
  `vector_updated_at` datetime(3) DEFAULT NULL COMMENT '向量更新时间',
  PRIMARY KEY (`id`),
  KEY `fk_notes_category` (`category_id`),
  KEY `idx_notes_user_id` (`user_id`),
  KEY `idx_notes_user_updated` (`user_id`, `updated_at` DESC),
  KEY `idx_notes_user_category` (`user_id`, `category_id`),
  KEY `idx_notes_source_type` (`source_type`),
  KEY `idx_notes_vector_updated` (`vector_updated_at`),
  KEY `idx_notes_is_deleted` (`is_deleted`),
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

-- ==================== 向量索引（需要MySQL 8.0.30+支持）====================
-- 注意：以下索引需要在MySQL 8.0.30+版本中执行
-- 如果使用阿里云RDS，可以使用以下SQL创建向量索引

-- 为content_vector字段创建向量索引
-- CREATE INDEX idx_notes_content_vector ON notes USING VECTOR (content_vector) WITH (dimension = 1536, distance_metric = 'cosine');

-- 为title_vector字段创建向量索引  
-- CREATE INDEX idx_notes_title_vector ON notes USING VECTOR (title_vector) WITH (dimension = 1536, distance_metric = 'cosine'); 