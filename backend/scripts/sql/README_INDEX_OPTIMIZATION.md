# 数据库索引优化报告

## 概述
为提升查询性能，在常用查询条件上建立了索引。以下是各表的索引优化详情：

## 索引详情

### 1. users表
- **现有索引**：
  - `PRIMARY KEY (id)` - 主键索引
  - `UNIQUE KEY uni_users_openid (openid)` - openid唯一索引
- **优化说明**：已有合适的索引，无需额外优化

### 2. categories表
- **新增索引**：
  - `idx_categories_user_id (user_id)` - 用户分类查询索引
- **优化效果**：
  - 加速查询用户的所有分类
  - 支持分类列表的分页查询

### 3. notes表
- **现有索引**：
  - `PRIMARY KEY (id)` - 主键索引
  - `fk_notes_category (category_id)` - 外键索引
  - `ft_title_content (title, content)` - 全文索引（ngram解析器）
- **新增索引**：
  - `idx_notes_user_id (user_id)` - 用户笔记查询索引
  - `idx_notes_user_updated (user_id, updated_at DESC)` - 用户笔记时间排序索引
  - `idx_notes_user_category (user_id, category_id)` - 用户分类笔记查询索引
  - `idx_notes_source_type (source_type)` - 来源类型查询索引
  - `idx_notes_audio_status (audio_status)` - 音频状态查询索引
  - `idx_notes_publish_time (publish_time)` - 发布时间查询索引
- **优化效果**：
  - 加速用户笔记列表查询
  - 优化按时间排序的笔记查询
  - 提升分类内笔记查询性能
  - 支持按来源类型筛选笔记
  - 优化音频状态相关查询
  - 支持按发布时间查询

### 4. audio_settings表
- **现有索引**：
  - `PRIMARY KEY (id)` - 主键索引
  - `idx_audio_settings_note_id (note_id)` - 笔记音频设置查询索引
- **优化说明**：已有合适的索引，无需额外优化

## 查询性能提升

### 主要查询场景优化

1. **用户笔记列表查询**
   ```sql
   SELECT * FROM notes WHERE user_id = ? ORDER BY updated_at DESC
   ```
   - 使用索引：`idx_notes_user_updated`
   - 性能提升：从全表扫描优化为索引查询

2. **分类笔记查询**
   ```sql
   SELECT * FROM notes WHERE user_id = ? AND category_id = ?
   ```
   - 使用索引：`idx_notes_user_category`
   - 性能提升：复合索引覆盖查询条件

3. **用户分类列表查询**
   ```sql
   SELECT * FROM categories WHERE user_id = ?
   ```
   - 使用索引：`idx_categories_user_id`
   - 性能提升：避免全表扫描

4. **全文搜索**
   ```sql
   SELECT * FROM notes WHERE MATCH(title, content) AGAINST(? IN NATURAL LANGUAGE MODE)
   ```
   - 使用索引：`ft_title_content`（ngram解析器）
   - 性能提升：支持中文分词搜索

5. **来源类型筛选**
   ```sql
   SELECT * FROM notes WHERE user_id = ? AND source_type = ?
   ```
   - 使用索引：`idx_notes_user_id` + `idx_notes_source_type`
   - 性能提升：支持多条件组合查询

## 索引维护建议

1. **定期分析**：使用 `ANALYZE TABLE` 更新索引统计信息
2. **监控查询**：使用 `EXPLAIN` 分析慢查询
3. **避免过度索引**：索引会占用存储空间并影响写入性能
4. **考虑删除率**：高删除率的表需要定期重建索引

## 注意事项

1. **写入性能**：索引会略微影响INSERT/UPDATE/DELETE性能
2. **存储空间**：索引会占用额外的存储空间
3. **维护成本**：需要定期维护索引统计信息

## 验证索引效果

可以使用以下命令验证索引使用情况：

```sql
-- 查看查询执行计划
EXPLAIN SELECT * FROM notes WHERE user_id = 1 ORDER BY updated_at DESC;

-- 查看索引使用统计
SHOW INDEX FROM notes;

-- 分析表统计信息
ANALYZE TABLE notes;
``` 