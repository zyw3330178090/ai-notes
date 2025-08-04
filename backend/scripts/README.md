# 数据库迁移脚本说明

## 概述

本目录包含数据库迁移脚本，用于更新数据库表结构以支持新功能。

## 迁移脚本

### 1. create_tables.sql
- **用途**：创建所有数据库表
- **执行时机**：首次部署时
- **说明**：包含完整的表结构定义，包括播客相关字段

### 2. add_podcast_fields.sql
- **用途**：为现有notes表添加播客相关字段
- **执行时机**：已有数据库需要添加播客功能时
- **说明**：为现有notes表添加播客URL、音色、生成时间等字段

## 执行方法

### 方法一：使用MySQL命令行

```bash
# 连接到数据库
mysql -h localhost -u username -p database_name

# 执行迁移脚本
source /path/to/backend/scripts/sql/add_podcast_fields.sql;
```

### 方法二：使用脚本执行

```bash
# 进入scripts目录
cd backend/scripts

# 执行数据库初始化脚本
./init_database.sh
```

### 方法三：手动执行SQL

1. 连接到MySQL数据库
2. 选择目标数据库
3. 复制并执行 `add_podcast_fields.sql` 中的SQL语句

## 新增字段说明

### notes表新增字段

| 字段名 | 类型 | 说明 |
|--------|------|------|
| `summary` | text | 笔记摘要 |
| `podcast_url` | varchar(500) | 播客音频文件URL |
| `podcast_voice` | varchar(50) | 播客使用的音色 |
| `podcast_generated_at` | timestamp | 播客生成时间 |

## 注意事项

1. **备份数据**：执行迁移前请备份现有数据
2. **权限检查**：确保数据库用户有ALTER TABLE权限
3. **版本兼容**：确保MySQL版本支持新增的字段类型
4. **索引优化**：新增字段会自动创建索引以优化查询性能

## 回滚方案

如果需要回滚播客功能，可以执行以下SQL：

```sql
-- 删除播客相关字段
ALTER TABLE `notes` 
DROP COLUMN `podcast_url`,
DROP COLUMN `podcast_voice`,
DROP COLUMN `podcast_generated_at`;

-- 删除相关索引
DROP INDEX `idx_podcast_url` ON `notes`;
```

## 验证迁移

执行迁移后，可以通过以下SQL验证字段是否正确添加：

```sql
-- 查看notes表结构
DESCRIBE notes;

-- 检查播客相关字段
SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, COLUMN_DEFAULT, COLUMN_COMMENT
FROM INFORMATION_SCHEMA.COLUMNS 
WHERE TABLE_SCHEMA = 'your_database_name' 
AND TABLE_NAME = 'notes' 
AND COLUMN_NAME LIKE 'podcast%';
``` 