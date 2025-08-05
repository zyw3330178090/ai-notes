-- 创建播客表
CREATE TABLE IF NOT EXISTS `podcasts` (
  `id` int NOT NULL AUTO_INCREMENT,
  `note_id` int NOT NULL COMMENT '笔记ID',
  `voice` varchar(50) NOT NULL COMMENT '音色（Ethan/Serena）',
  `audio_path` varchar(500) NOT NULL COMMENT '音频文件路径',
  `status` enum('pending','processing','completed','failed') DEFAULT 'pending' COMMENT '生成状态',
  `generated_at` timestamp NULL DEFAULT NULL COMMENT '生成时间',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_note_id` (`note_id`),
  KEY `idx_voice` (`voice`),
  KEY `idx_status` (`status`),
  UNIQUE KEY `uk_note_voice` (`note_id`, `voice`),
  CONSTRAINT `fk_podcasts_note_id` FOREIGN KEY (`note_id`) REFERENCES `notes` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='播客表';

-- 迁移现有播客数据
INSERT INTO `podcasts` (`note_id`, `voice`, `audio_path`, `status`, `generated_at`, `created_at`, `updated_at`)
SELECT 
  `id` as `note_id`,
  COALESCE(`podcast_voice`, 'Ethan') as `voice`,
  COALESCE(`podcast_url`, '') as `audio_path`,
  CASE 
    WHEN `podcast_url` IS NOT NULL AND `podcast_url` != '' THEN 'completed'
    ELSE 'pending'
  END as `status`,
  `podcast_generated_at` as `generated_at`,
  `created_at`,
  `updated_at`
FROM `notes` 
WHERE `podcast_url` IS NOT NULL OR `podcast_voice` IS NOT NULL;

-- 从notes表中移除播客相关字段
ALTER TABLE `notes` 
DROP COLUMN `podcast_url`,
DROP COLUMN `podcast_voice`, 
DROP COLUMN `podcast_generated_at`; 