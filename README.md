# AI Notes - 智能笔记应用

一个基于AI的智能笔记应用，支持微信小程序前端和Go后端，提供智能笔记管理、AI对话、语音合成等功能。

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

### 🎵 语音功能
- **TTS语音合成**：将笔记内容转换为语音
- **多音色支持**：支持多种语音音色选择
- **音频管理**：生成的音频文件管理

### 🧠 智能搜索
- **RAG检索**：基于向量数据库的智能检索
- **语义搜索**：支持语义相似度搜索
- **全文搜索**：基于MySQL全文索引的快速搜索

### 🗺️ 思维导图
- **自动生成**：基于笔记内容自动生成思维导图
- **可视化展示**：直观的思维导图展示

## 🛠️ 技术栈

### 后端 (Go)
- **框架**：Gin Web框架
- **数据库**：MySQL 8.0
- **ORM**：GORM
- **AI服务**：阿里云通义千问、阿里云TTS
- **向量数据库**：支持向量检索
- **认证**：JWT认证
- **文件上传**：支持图片和音频上传

### 前端 (微信小程序)
- **框架**：原生微信小程序
- **UI组件**：自定义组件
- **图表**：ECharts图表库
- **网络请求**：封装HTTP请求

## 📁 项目结构

```
zhengyewei/
├── backend/                 # Go后端
│   ├── cmd/main/           # 主程序入口
│   ├── configs/            # 配置文件
│   ├── internal/           # 内部包
│   │   ├── api/           # API处理器
│   │   ├── config/        # 配置管理
│   │   ├── model/         # 数据模型
│   │   └── service/       # 业务逻辑
│   ├── pkg/               # 公共包
│   │   ├── database/      # 数据库连接
│   │   └── middleware/    # 中间件
│   ├── scripts/           # 数据库脚本
│   └── uploads/           # 上传文件目录
├── frontend/              # 微信小程序前端
│   ├── pages/            # 页面文件
│   ├── assets/           # 静态资源
│   ├── utils/            # 工具函数
│   └── static/           # 静态文件
└── README.md
```

## 🗄️ 数据库设计

### 核心表结构
- `users` - 用户表
- `categories` - 分类表
- `notes` - 笔记表
- `vectors` - 向量表（存储笔记的向量化数据）
- `chat_sessions` - AI会话表
- `chat_messages` - AI消息表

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
./init_database.sh

# 如果是从旧版本升级，需要执行向量表迁移
mysql -u root -p ai_notes < scripts/sql/migrate_vectors.sql
mysql -u root -p ai_notes < scripts/sql/cleanup_notes_vectors.sql
```

4. **配置环境**
```bash
# 复制配置文件
cp configs/config.yaml.example configs/config.yaml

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
- 修改`utils/request.ts`中的API地址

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
- `POST /api/v1/rag/query` - 智能检索
- `GET /api/v1/rag/search` - 搜索笔记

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
