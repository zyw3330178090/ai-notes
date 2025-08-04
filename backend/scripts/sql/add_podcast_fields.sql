-- 为notes表添加播客相关字段的迁移脚本

-- 添加播客相关字段
ALTER TABLE `notes` 
ADD COLUMN `summary` text COMMENT '笔记摘要' AFTER `content`,
ADD COLUMN `podcast_url` varchar(500) DEFAULT NULL COMMENT '播客音频文件URL' AFTER `summary`,
ADD COLUMN `podcast_voice` varchar(50) DEFAULT NULL COMMENT '播客使用的音色' AFTER `podcast_url`,
ADD COLUMN `podcast_generated_at` timestamp NULL DEFAULT NULL COMMENT '播客生成时间' AFTER `podcast_voice`;

-- 添加索引
CREATE INDEX `idx_podcast_url` ON `notes` (`podcast_url`);

-- 显示迁移结果
SELECT 'Podcast fields added to notes table successfully!' as result; 