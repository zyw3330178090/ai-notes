# 异步向量处理功能

## 概述

为了提高用户体验和系统性能，笔记的向量生成现在采用异步处理方式。这意味着当用户创建或更新笔记时，系统会立即返回响应，而向量生成在后台进行。

## 功能特性

### 1. 异步处理
- 笔记创建、更新、恢复时，向量生成在后台异步进行
- 不会阻塞用户操作，提高响应速度
- 支持多工作协程并发处理

### 2. 状态跟踪
- 每个笔记都有向量状态字段：`pending`、`processing`、`completed`、`failed`
- 可以实时查询笔记的向量生成状态
- 支持监控队列处理状态

### 3. 错误处理和重试
- 自动重试机制（最多3次）
- 失败时记录详细错误信息
- 支持手动重新生成向量

### 4. 队列管理
- 缓冲队列容量：100个任务
- 3个工作协程并发处理
- 队列满时自动丢弃任务并记录警告

## API接口

### 1. 获取笔记向量状态
```
GET /api/v1/notes/{id}/vector-status
```

响应示例：
```json
{
  "message": "查询成功",
  "data": {
    "note_id": 123,
    "title": "示例笔记",
    "vector_status": "completed",
    "vector_updated_at": "2024-01-01T12:00:00Z",
    "has_content_vector": true,
    "has_title_vector": true
  }
}
```

### 2. 获取队列状态
```
GET /api/v1/notes/vector-queue-status
```

响应示例：
```json
{
  "message": "查询成功",
  "data": {
    "queue_length": 5,
    "queue_capacity": 100,
    "active_workers": 3,
    "queue_utilization": 5.0
  }
}
```

### 3. 手动更新向量
```
POST /api/v1/rag/vectors/{id}
```

### 4. 批量更新缺失向量
```
POST /api/v1/rag/vectors/missing
```

## 向量状态说明

- `pending`: 等待处理
- `processing`: 正在处理中
- `completed`: 处理完成
- `failed`: 处理失败

## 数据库变更

需要执行以下SQL来添加向量状态字段：

```sql
-- 添加向量状态字段
ALTER TABLE notes ADD COLUMN vector_status VARCHAR(20) DEFAULT 'pending' COMMENT '向量状态：pending/processing/completed/failed';

-- 更新现有笔记的向量状态
UPDATE notes SET vector_status = 'completed' WHERE content_vector IS NOT NULL AND title_vector IS NOT NULL AND JSON_LENGTH(content_vector) > 0 AND JSON_LENGTH(title_vector) > 0;
UPDATE notes SET vector_status = 'pending' WHERE content_vector IS NULL OR title_vector IS NULL OR JSON_LENGTH(content_vector) = 0 OR JSON_LENGTH(title_vector) = 0;
```

## 监控和调试

### 日志输出
系统会输出详细的处理日志，包括：
- 任务开始和完成时间
- 重试次数和错误信息
- 队列状态变化

### 性能监控
可以通过以下方式监控性能：
1. 查询队列状态API
2. 查看系统日志
3. 监控向量生成成功率

## 最佳实践

1. **定期检查失败状态**：定期查询 `vector_status = 'failed'` 的笔记，手动重新生成向量
2. **监控队列负载**：当队列利用率超过80%时，考虑增加工作协程数量
3. **错误处理**：对于重要的笔记，建议在向量生成失败后手动重试

## 故障排除

### 常见问题

1. **向量生成失败**
   - 检查网络连接
   - 验证API密钥
   - 查看错误日志

2. **队列积压**
   - 检查工作协程是否正常运行
   - 考虑增加工作协程数量
   - 检查向量生成API的响应时间

3. **状态不一致**
   - 手动调用更新向量API
   - 检查数据库连接
   - 重启服务 