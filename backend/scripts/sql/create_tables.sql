-- 数据库表结构创建脚本
-- 用于创建AI笔记应用的所有数据表

-- 设置字符集
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- 用户表
CREATE TABLE IF NOT EXISTS `users` (
  `id` int NOT NULL AUTO_INCREMENT,
  `openid` varchar(100) NOT NULL COMMENT '微信openid',
  `username` varchar(50) DEFAULT NULL COMMENT '用户名',
  `avatar` varchar(500) DEFAULT NULL COMMENT '头像URL',
  `ai_background` varchar(20) DEFAULT 'white' COMMENT 'AI页面背景选择',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_openid` (`openid`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户表';

-- 分类表
CREATE TABLE IF NOT EXISTS `categories` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` int NOT NULL COMMENT '用户ID',
  `name` varchar(100) NOT NULL COMMENT '分类名称',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_created_at` (`created_at`),
  CONSTRAINT `fk_categories_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='分类表';

-- 笔记表
CREATE TABLE IF NOT EXISTS `notes` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` int NOT NULL COMMENT '用户ID',
  `category_id` int DEFAULT NULL COMMENT '分类ID',
  `title` varchar(200) NOT NULL COMMENT '笔记标题',
  `content` longtext COMMENT '笔记内容',
  `summary` text COMMENT '笔记摘要',
  `podcast_url` varchar(500) DEFAULT NULL COMMENT '播客音频文件URL',
  `podcast_voice` varchar(50) DEFAULT NULL COMMENT '播客使用的音色',
  `podcast_generated_at` timestamp NULL DEFAULT NULL COMMENT '播客生成时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间（软删除）',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_category_id` (`category_id`),
  KEY `idx_deleted_at` (`deleted_at`),
  KEY `idx_created_at` (`created_at`),
  KEY `idx_updated_at` (`updated_at`),
  KEY `idx_podcast_url` (`podcast_url`),
  FULLTEXT KEY `ft_title_content` (`title`,`content`) WITH PARSER ngram,
  CONSTRAINT `fk_notes_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_notes_category_id` FOREIGN KEY (`category_id`) REFERENCES `categories` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='笔记表';

-- 向量表
CREATE TABLE IF NOT EXISTS `vectors` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `note_id` bigint unsigned NOT NULL COMMENT '笔记ID',
  `content_vector` json COMMENT '内容向量化字段，用于RAG检索',
  `title_vector` json COMMENT '标题向量化字段，用于RAG检索',
  `vector_updated_at` datetime(3) NULL DEFAULT NULL COMMENT '向量更新时间',
  `vector_status` varchar(20) DEFAULT 'pending' COMMENT '向量状态：pending/processing/completed/failed',
  `created_at` datetime(3) NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_note_id` (`note_id`),
  KEY `idx_vector_status` (`vector_status`),
  KEY `idx_vector_updated_at` (`vector_updated_at`),
  KEY `idx_created_at` (`created_at`),
  KEY `idx_updated_at` (`updated_at`),
  CONSTRAINT `fk_vectors_note_id` FOREIGN KEY (`note_id`) REFERENCES `notes` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='向量表';

-- 思维导图表
CREATE TABLE IF NOT EXISTS `mindmaps` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `note_id` bigint unsigned NOT NULL COMMENT '关联的笔记ID',
  `data` longtext COLLATE utf8mb4_unicode_ci COMMENT '思维导图JSON数据',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_note_id` (`note_id`),
  KEY `idx_mindmaps_note_id` (`note_id`),
  CONSTRAINT `fk_mindmap_note` FOREIGN KEY (`note_id`) REFERENCES `notes` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='思维导图表';

-- 播客表
CREATE TABLE IF NOT EXISTS `podcasts` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `note_id` bigint unsigned NOT NULL,
  `voice` varchar(50) NOT NULL,
  `audio_path` varchar(500) NOT NULL,
  `status` enum('pending','processing','completed','failed') DEFAULT 'pending',
  `generated_at` datetime(3) DEFAULT NULL COMMENT '生成时间',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_podcasts_note_id` (`note_id`),
  KEY `idx_podcasts_voice` (`voice`),
  KEY `idx_podcasts_status` (`status`),
  CONSTRAINT `fk_notes_podcasts` FOREIGN KEY (`note_id`) REFERENCES `notes` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=65 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='播客表';


-- AI会话表
CREATE TABLE IF NOT EXISTS `chat_sessions` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` int NOT NULL COMMENT '用户ID',
  `title` varchar(200) DEFAULT '新对话' COMMENT '会话标题',
  `note_id` int DEFAULT NULL COMMENT '关联笔记ID',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_note_id` (`note_id`),
  KEY `idx_created_at` (`created_at`),
  KEY `idx_updated_at` (`updated_at`),
  CONSTRAINT `fk_chat_sessions_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_chat_sessions_note_id` FOREIGN KEY (`note_id`) REFERENCES `notes` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='AI会话表';

-- AI消息表
CREATE TABLE IF NOT EXISTS `chat_messages` (
  `id` int NOT NULL AUTO_INCREMENT,
  `session_id` int NOT NULL COMMENT '会话ID',
  `role` enum('user','assistant','system') NOT NULL COMMENT '消息角色',
  `content` longtext NOT NULL COMMENT '消息内容',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_session_id` (`session_id`),
  KEY `idx_role` (`role`),
  KEY `idx_created_at` (`created_at`),
  CONSTRAINT `fk_chat_messages_session_id` FOREIGN KEY (`session_id`) REFERENCES `chat_sessions` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='AI消息表';

-- 文件上传记录表
CREATE TABLE IF NOT EXISTS `file_uploads` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` int NOT NULL COMMENT '用户ID',
  `filename` varchar(255) NOT NULL COMMENT '文件名',
  `original_name` varchar(255) NOT NULL COMMENT '原始文件名',
  `file_path` varchar(500) NOT NULL COMMENT '文件路径',
  `file_size` bigint NOT NULL COMMENT '文件大小（字节）',
  `mime_type` varchar(100) NOT NULL COMMENT 'MIME类型',
  `upload_type` enum('avatar','note_attachment','other') DEFAULT 'other' COMMENT '上传类型',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_upload_type` (`upload_type`),
  KEY `idx_created_at` (`created_at`),
  CONSTRAINT `fk_file_uploads_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='文件上传记录表';

-- 系统配置表
CREATE TABLE IF NOT EXISTS `system_configs` (
  `id` int NOT NULL AUTO_INCREMENT,
  `config_key` varchar(100) NOT NULL COMMENT '配置键',
  `config_value` text COMMENT '配置值',
  `description` varchar(500) DEFAULT NULL COMMENT '配置描述',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_config_key` (`config_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统配置表';

-- 插入默认系统配置
INSERT IGNORE INTO `system_configs` (`config_key`, `config_value`, `description`) VALUES
('app_name', 'AI笔记助手', '应用名称'),
('app_version', '1.0.0', '应用版本'),
('max_file_size', '10485760', '最大文件上传大小（字节）'),
('allowed_file_types', 'jpg,jpeg,png,gif,pdf,txt,doc,docx', '允许上传的文件类型'),
('ai_model', 'gpt-3.5-turbo', '默认AI模型'),
('max_notes_per_user', '1000', '每个用户最大笔记数量'),
('max_sessions_per_user', '100', '每个用户最大会话数量');

-- 创建视图：笔记统计
CREATE OR REPLACE VIEW `note_statistics` AS
SELECT 
  c.id as category_id,
  c.name as category_name,
  c.user_id,
  COUNT(n.id) as note_count,
  MAX(n.updated_at) as last_updated
FROM categories c
LEFT JOIN notes n ON c.id = n.category_id AND n.deleted_at IS NULL
GROUP BY c.id, c.name, c.user_id;

-- 创建视图：会话统计
CREATE OR REPLACE VIEW `session_statistics` AS
SELECT 
  cs.id as session_id,
  cs.title,
  cs.user_id,
  COUNT(cm.id) as message_count,
  MAX(cm.created_at) as last_message_time
FROM chat_sessions cs
LEFT JOIN chat_messages cm ON cs.id = cm.session_id
GROUP BY cs.id, cs.title, cs.user_id;

-- 设置外键检查
SET FOREIGN_KEY_CHECKS = 1;

-- 创建索引优化查询性能
CREATE INDEX `idx_notes_user_category` ON `notes` (`user_id`, `category_id`);
CREATE INDEX `idx_notes_user_deleted` ON `notes` (`user_id`, `deleted_at`);
CREATE INDEX `idx_chat_sessions_user_updated` ON `chat_sessions` (`user_id`, `updated_at`);
CREATE INDEX `idx_chat_messages_session_created` ON `chat_messages` (`session_id`, `created_at`);

-- 显示创建结果
SELECT 'Database tables created successfully!' as result; 