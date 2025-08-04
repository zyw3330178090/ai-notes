# 播客功能说明

## 功能概述

播客功能允许用户为笔记自动生成语音播客，支持以下特性：

1. **自动生成**：笔记创建时自动生成播客
2. **智能缓存**：相同音色的播客会被缓存，避免重复生成
3. **异步处理**：播客生成在后台异步进行，不阻塞用户操作
4. **内容同步**：当笔记标题或内容更新时，自动重新生成播客

## 数据库字段

在 `notes` 表中新增了以下字段：

- `podcast_url`: 播客音频文件URL
- `podcast_voice`: 播客使用的音色
- `podcast_generated_at`: 播客生成时间

## API 接口

### 获取播客

```
POST /api/v1/tts/generate
```

**请求参数：**
- `note_id`: 笔记ID（必填）
- `voice`: 音色（可选，默认为 zh-CN-XiaoxiaoNeural）

**响应示例：**

播客已存在：
```json
{
  "data": {
    "status": "ready",
    "audio_path": "audio/tts_zh-CN-XiaoxiaoNeural_20231201_143022.mp3",
    "voice": "zh-CN-XiaoxiaoNeural"
  }
}
```

播客正在生成：
```json
{
  "data": {
    "status": "generating",
    "message": "播客正在生成中，请稍后重试",
    "voice": "zh-CN-XiaoxiaoNeural"
  }
}
```

## 工作流程

1. **笔记创建**：用户创建笔记时，系统自动在后台生成播客
2. **播客请求**：用户点击生成播客时，系统检查是否已有相同音色的播客
3. **缓存命中**：如果已有播客，直接返回音频文件路径
4. **重新生成**：如果音色不同或播客不存在，触发异步生成
5. **内容更新**：当笔记标题或内容更新时，删除旧播客并重新生成

## 技术实现

### 异步队列

使用 Go 的 channel 实现异步播客生成队列：

```go
type PodcastTask struct {
    NoteID uint
    UserID uint
    Voice  string
    Text   string
}
```

### 工作协程

系统启动 2 个工作协程处理播客生成任务，避免阻塞主线程。

### 文件管理

- 播客文件保存在 `uploads/audio/` 目录
- 文件名格式：`tts_{voice}_{timestamp}.mp3`
- 当笔记内容更新时，自动删除旧的播客文件

## 配置说明

播客功能使用 TTS 配置中的阿里云语音合成服务：

```yaml
tts:
  aliyun:
    base_url: "https://api.aliyun.com/tts"
    api_key: "your_api_key"
    model: "tts-1"
    voices:
      - name: "小冰"
        value: "zh-CN-XiaoxiaoNeural"
        description: "温柔女声"
```

## 使用建议

1. **音色选择**：建议使用默认音色 `zh-CN-XiaoxiaoNeural`，音质较好
2. **内容长度**：播客生成时间与文本长度成正比，建议控制笔记内容长度
3. **重试机制**：如果播客生成失败，可以稍后重试
4. **存储空间**：注意监控音频文件存储空间使用情况

## 错误处理

- 网络错误：自动重试 3 次
- 文件保存失败：记录错误日志
- 数据库更新失败：不影响播客文件生成
- 队列满：丢弃任务并记录警告

## 性能优化

1. **队列大小**：播客生成队列容量为 50 个任务
2. **工作协程**：使用 2 个工作协程处理任务
3. **文件缓存**：相同音色的播客会被缓存
4. **异步处理**：播客生成不阻塞用户操作 