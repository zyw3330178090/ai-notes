# AI Notes - 智能笔记应用

一个基于AI的智能笔记应用，支持微信小程序前端和Go后端，提供智能笔记管理、AI对话、语音合成、思维导图等功能。采用RAG（检索增强生成）技术，为用户提供智能化的笔记管理和知识检索体验。

## 🚀 功能特性

### 📝 笔记管理
- **智能笔记创建**：支持从URL自动抓取内容创建笔记
- **分类管理**：支持笔记分类和标签管理
- **富文本编辑**：支持Markdown格式的富文本编辑
- **回收站**：支持笔记删除和恢复功能

### 🤖 AI功能
- **智能摘要**：自动生成笔记摘要
- **AI对话**：基于笔记内容的智能对话
- **文本润色**：AI辅助文本优化
- **OCR识别**：图片文字识别
- **语音转文字**：音频转文字功能
- **个性化背景**：支持多种AI对话背景主题（纯白风、科幻风、可爱风、暗黑风）

### 🎵 语音功能
- **TTS语音合成**：将笔记内容转换为语音
- **多音色支持**：支持多种语音音色选择（男声/女声）
- **长文本分段**：智能处理长文本，自动分段生成
- **音频管理**：生成的音频文件管理和播放控制
- **状态管理**：完善的音色状态管理，确保音频生成稳定性

### 🧠 智能搜索
- **RAG检索**：基于向量数据库的智能检索，支持语义相似度计算
- **智能权重**：根据查询内容动态调整标题和内容权重
- **相似度阈值**：优化的相似度阈值，提升检索精度
- **全文搜索**：基于MySQL全文索引的快速搜索
- **混合检索**：向量检索与全文检索相结合，提供更全面的搜索结果

### 🗺️ 思维导图
- **自动生成**：基于笔记内容自动生成思维导图
- **多层级支持**：支持5层节点结构，满足复杂知识组织需求
- **弯曲连接线**：美观的连接线设计，提升可视化效果
- **交互优化**：流畅的拖拽、展开/收起操作体验

## 🛠️ 技术栈

### 后端 (Go)
- **框架**：Gin Web框架
- **数据库**：MySQL 8.0
- **ORM**：GORM
- **AI服务**：阿里云通义千问、阿里云TTS
- **向量存储**：独立的向量表结构，优化存储和检索性能
- **RAG技术**：检索增强生成，基于向量相似度的智能问答
- **认证**：JWT认证
- **文件上传**：支持图片和音频上传
- **中间件**：CORS、JWT验证等中间件

### 前端 (微信小程序)
- **框架**：原生微信小程序
- **UI组件**：自定义组件和页面
- **图表**：ECharts图表库（思维导图可视化）
- **网络请求**：封装HTTP请求和错误处理
- **状态管理**：页面状态管理和数据缓存
- **交互优化**：流畅的用户交互体验

## 📁 项目结构

```
zhengyewei/
├── backend/                 # Go后端
│   ├── cmd/
│   │   └── main/
│   │       └── main.go     # 主程序入口
│   ├── configs/            # 配置文件
│   │   ├── config_prod.yaml
│   │   ├── config.yaml
│   │   └── config.yaml.backup
│   ├── internal/           # 内部包
│   │   ├── api/           # API处理器
│   │   │   ├── ai.go
│   │   │   ├── category.go
│   │   │   ├── chat_session.go
│   │   │   ├── mindmap.go
│   │   │   ├── note.go
│   │   │   ├── podcast.go
│   │   │   ├── rag.go
│   │   │   ├── tts.go
│   │   │   ├── upload.go
│   │   │   └── user.go
│   │   ├── config/        # 配置管理
│   │   │   └── config.go
│   │   ├── model/         # 数据模型
│   │   │   ├── category.go
│   │   │   ├── chat.go
│   │   │   ├── mindmap.go
│   │   │   ├── note.go
│   │   │   ├── podcast.go
│   │   │   ├── user.go
│   │   │   └── vector.go
│   │   └── service/       # 业务逻辑
│   │       ├── ai.go
│   │       ├── category.go
│   │       ├── chat_session.go
│   │       ├── content_fetcher.go
│   │       ├── mindmap.go
│   │       ├── nickname_generator.go
│   │       ├── note.go
│   │       ├── podcast.go
│   │       ├── rag.go
│   │       ├── tts.go
│   │       ├── upload.go
│   │       ├── user.go
│   │       └── wechat_fetcher.go
│   ├── pkg/               # 公共包
│   │   ├── database/      # 数据库连接
│   │   │   └── mysql.go
│   │   └── middleware/    # 中间件
│   │       ├── cors.go
│   │       └── jwt.go
│   ├── scripts/           # 数据库脚本
│   │   ├── README.md
│   │   └── sql/
│   │       └── create_tables.sql
│   ├── uploads/           # 上传文件目录
│   │   ├── audio/         # 音频文件
│   │   ├── temp/          # 临时文件
│   │   └── user_1/        # 用户上传文件
│   ├── go.mod
│   └── go.sum
├── frontend/              # 微信小程序前端
│   ├── pages/            # 页面文件
│   │   ├── ai/           # AI对话页面
│   │   ├── editor/       # 编辑器页面
│   │   ├── index/        # 首页
│   │   ├── login/        # 登录页面
│   │   ├── mindmap/      # 思维导图页面
│   │   ├── profile/      # 个人资料页面
│   │   ├── sessions/     # 会话列表页面
│   │   └── trash/        # 回收站页面
│   ├── assets/           # 静态资源
│   │   └── images/       # 图片资源
│   ├── app.js           # 小程序入口文件
│   ├── app.json         # 小程序配置文件
│   ├── app.wxss         # 全局样式文件
│   ├── package.json     # 依赖配置
│   └── project.config.json # 项目配置文件
└── README.md
```

## 🗄️ 数据库设计

### 核心表结构
- `users` - 用户表（包含ai_background字段，存储用户AI背景偏好）
- `categories` - 分类表
- `notes` - 笔记表（存储笔记基本信息和内容）
- `vectors` - 向量表（独立存储笔记的标题和内容向量化数据）
- `chat_sessions` - AI会话表
- `chat_messages` - AI消息表
- `podcasts` - 播客表（存储TTS生成的音频信息）

### 索引优化
- 全文索引：支持中文分词搜索
- 复合索引：优化查询性能
- 外键约束：保证数据完整性

## 🚀 快速开始

### 环境要求
- Go 1.19+
- MySQL 8.0+
- 微信开发者工具

### 后端部署

1. **克隆项目**
```bash
git clone <repository-url>
cd zhengyewei/backend
```

2. **安装依赖**
```bash
go mod download
```

3. **配置数据库**
```bash
# 创建数据库
mysql -u root -p -e "CREATE DATABASE ai_notes CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 初始化数据库表
cd scripts
mysql -u root -p ai_notes < sql/create_tables.sql
```

4. **配置环境**
```bash
# 复制配置文件
cp configs/config.yaml configs/config.yaml.backup

# 编辑配置文件
vim configs/config.yaml
```

5. **启动服务**
```bash
go run cmd/main/main.go
```

### 前端部署

1. **安装依赖**
```bash
cd frontend
npm install
```

2. **配置微信小程序**
- 在微信开发者工具中导入项目
- 配置AppID和服务器域名
- 修改API地址配置

3. **编译运行**
- 在微信开发者工具中编译运行

## 📖 API文档

### 认证
所有API（除登录注册外）都需要JWT认证，在请求头中添加：
```
Authorization: Bearer <token>
```

### 主要接口

#### 用户管理
- `POST /api/v1/auth/register` - 用户注册
- `POST /api/v1/auth/login` - 用户登录
- `PUT /api/v1/user/ai-background` - 更新AI背景设置

#### 笔记管理
- `GET /api/v1/notes` - 获取笔记列表
- `POST /api/v1/notes` - 创建笔记
- `GET /api/v1/notes/:id` - 获取笔记详情
- `PUT /api/v1/notes/:id` - 更新笔记
- `DELETE /api/v1/notes/:id` - 删除笔记

#### AI功能
- `POST /api/v1/ai/summary` - 生成笔记摘要
- `POST /api/v1/ai/chat` - AI对话
- `POST /api/v1/ai/polish` - 文本润色
- `POST /api/v1/ai/ocr` - OCR识别

#### 语音功能
- `GET /api/v1/tts/voices` - 获取音色列表
- `POST /api/v1/tts/generate` - 生成语音

#### RAG检索
- `POST /api/v1/rag/query` - 智能检索（基于向量相似度）
- `POST /api/v1/rag/query/stream` - 流式智能检索
- `GET /api/v1/rag/search` - 搜索笔记
- `POST /api/v1/rag/update-vectors` - 更新笔记向量

#### 思维导图
- `POST /api/v1/mindmap/generate` - 生成思维导图
- `GET /api/v1/mindmap/:id` - 获取思维导图数据

#### 播客功能
- `POST /api/v1/podcast/generate` - 生成播客
- `GET /api/v1/podcast/list` - 获取播客列表
- `GET /api/v1/podcast/:id` - 获取播客详情

## 🔧 配置说明

### 数据库配置
```yaml
database:
  host: localhost
  port: 3306
  username: root
  password: your_password
  database: ai_notes
```

### AI服务配置
```yaml
ai:
  aliyun:
    api_key: your_api_key
    base_url: https://dashscope.aliyuncs.com/api/v1
```

### TTS配置
```yaml
tts:
  aliyun:
    api_key: your_api_key
    base_url: https://dashscope.aliyuncs.com/api/v1
    model: qwen-turbo
```

## 🤝 贡献指南

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 📞 联系方式

如有问题或建议，请通过以下方式联系：
- 提交 Issue
- 发送邮件至：[your-email@example.com]

---

⭐ 如果这个项目对你有帮助，请给它一个星标！
