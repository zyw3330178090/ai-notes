# AI智能笔记本

一个基于微信小程序的AI智能笔记本应用，支持笔记管理、AI功能、内容采集等功能。

## 功能特性

1. 笔记管理：创建、编辑、删除、分类笔记
2. AI摘要生成：自动为笔记内容生成简明摘要
3. 思维导图：支持将笔记内容自动生成思维导图
4. 内容采集：可采集微信公众号、哔哩哔哩等平台的链接内容
5. AI对话：可与AI助手进行自然语言交流
6. 用户管理：支持用户注册、登录、个人信息维护
7. 文件上传：支持图片、音频等文件上传和管理
8. 全文搜索：支持中文分词搜索，快速定位笔记内容

## 技术栈

### 前端
- 微信小程序
- JavaScript
- WXML/WXSS

### 后端
- Go
- Gin框架
- MySQL数据库
- JWT认证

## 项目结构

```
zhengyewei/
├── backend/          # 后端代码
│   ├── cmd/         # 主程序入口
│   ├── internal/    # 内部包
│   │   ├── api/     # API处理器
│   │   ├── config/  # 配置管理
│   │   ├── model/   # 数据模型
│   │   └── service/ # 业务逻辑
│   ├── pkg/         # 公共包
│   ├── configs/     # 配置文件
│   ├── sql/         # 数据库建表语句
│   └── scripts/     # 数据库初始化脚本
└── frontend/        # 前端代码
    ├── pages/       # 页面文件
    ├── assets/      # 静态资源
    └── utils/       # 工具函数
```

## 快速开始

### 数据库初始化
```bash
cd backend
./scripts/init_database.sh [数据库密码]
```

### 后端启动
```bash
cd backend
go mod tidy
go run cmd/main/main.go
```

### 前端启动
使用微信开发者工具打开 `frontend` 目录

## 配置说明

在 `backend/configs/config.yaml` 中配置：
- 数据库连接信息
- JWT密钥
- 微信小程序配置
- AI服务配置

## 数据库设计

### 表结构
- `users` - 用户信息表
- `categories` - 分类表
- `notes` - 笔记表
- `audio_settings` - 音频设置表

### 索引优化
所有表都包含经过优化的索引，提升查询性能：
- 用户相关查询索引
- 分类相关查询索引
- 时间排序索引
- 全文搜索索引（支持中文分词）

详细说明请参考：`backend/README_INDEX_OPTIMIZATION.md`

## 主要功能

### 笔记管理
- 支持创建、编辑、删除笔记
- 笔记分类管理
- 笔记搜索功能（支持中文全文搜索）

### AI功能
- 自动生成笔记摘要
- 思维导图生成
- AI对话助手
- 文本润色

### 内容采集
- 微信公众号文章采集
- B站视频内容采集
- 自动提取标题、内容、作者等信息

### 用户系统
- 微信登录
- 个人信息管理
- 头像上传

## 开发说明

项目采用前后端分离架构，后端提供RESTful API，前端通过HTTP请求与后端交互。

### API接口
- `POST /api/v1/wechat/login` - 微信登录
- `GET /api/v1/notes` - 获取笔记列表
- `POST /api/v1/notes` - 创建笔记
- `PUT /api/v1/notes/:id` - 更新笔记
- `DELETE /api/v1/notes/:id` - 删除笔记
- `POST /api/v1/notes/from-url` - 从URL创建笔记
- `POST /api/v1/ai/summary` - 生成摘要
- `POST /api/v1/ai/chat` - AI对话
- `POST /api/v1/ai/polish` - 文本润色
- `POST /api/v1/mindmap` - 生成思维导图

## 许可证

MIT License
