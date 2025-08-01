-- 为notes表添加summary字段
-- 用于存储笔记摘要，避免重复生成

ALTER TABLE `notes` 
ADD COLUMN `summary` TEXT COMMENT '笔记摘要' AFTER `content`;

-- 为summary字段添加索引，提高查询性能
CREATE INDEX `idx_summary` ON `notes` (`summary`(100)); 