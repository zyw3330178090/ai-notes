<<<<<<< HEAD
# zhengyewei

=======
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
>>>>>>> dev


## Getting started

To make it easy for you to get started with GitLab, here's a list of recommended next steps.

Already a pro? Just edit this README.md and make it your own. Want to make it easy? [Use the template at the bottom](#editing-this-readme)!

## Add your files

- [ ] [Create](https://docs.gitlab.com/ee/user/project/repository/web_editor.html#create-a-file) or [upload](https://docs.gitlab.com/ee/user/project/repository/web_editor.html#upload-a-file) files
- [ ] [Add files using the command line](https://docs.gitlab.com/ee/gitlab-basics/add-file.html#add-a-file-using-the-command-line) or push an existing Git repository with the following command:

```
<<<<<<< HEAD
cd existing_repo
git remote add origin https://git.17zjh.com/summercamp202507/zhongcheng/zhengyewei.git
git branch -M main
git push -uf origin main
```

## Integrate with your tools

- [ ] [Set up project integrations](https://git.17zjh.com/summercamp202507/zhongcheng/zhengyewei/-/settings/integrations)

## Collaborate with your team

- [ ] [Invite team members and collaborators](https://docs.gitlab.com/ee/user/project/members/)
- [ ] [Create a new merge request](https://docs.gitlab.com/ee/user/project/merge_requests/creating_merge_requests.html)
- [ ] [Automatically close issues from merge requests](https://docs.gitlab.com/ee/user/project/issues/managing_issues.html#closing-issues-automatically)
- [ ] [Enable merge request approvals](https://docs.gitlab.com/ee/user/project/merge_requests/approvals/)
- [ ] [Automatically merge when pipeline succeeds](https://docs.gitlab.com/ee/user/project/merge_requests/merge_when_pipeline_succeeds.html)

## Test and Deploy

Use the built-in continuous integration in GitLab.

- [ ] [Get started with GitLab CI/CD](https://docs.gitlab.com/ee/ci/quick_start/index.html)
- [ ] [Analyze your code for known vulnerabilities with Static Application Security Testing(SAST)](https://docs.gitlab.com/ee/user/application_security/sast/)
- [ ] [Deploy to Kubernetes, Amazon EC2, or Amazon ECS using Auto Deploy](https://docs.gitlab.com/ee/topics/autodevops/requirements.html)
- [ ] [Use pull-based deployments for improved Kubernetes management](https://docs.gitlab.com/ee/user/clusters/agent/)
- [ ] [Set up protected environments](https://docs.gitlab.com/ee/ci/environments/protected_environments.html)

***

# Editing this README

When you're ready to make this README your own, just edit this file and use the handy template below (or feel free to structure it however you want - this is just a starting point!).  Thank you to [makeareadme.com](https://www.makeareadme.com/) for this template.

## Suggestions for a good README
Every project is different, so consider which of these sections apply to yours. The sections used in the template are suggestions for most open source projects. Also keep in mind that while a README can be too long and detailed, too long is better than too short. If you think your README is too long, consider utilizing another form of documentation rather than cutting out information.

## Name
Choose a self-explaining name for your project.

## Description
Let people know what your project can do specifically. Provide context and add a link to any reference visitors might be unfamiliar with. A list of Features or a Background subsection can also be added here. If there are alternatives to your project, this is a good place to list differentiating factors.
=======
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
>>>>>>> dev

## Badges
On some READMEs, you may see small images that convey metadata, such as whether or not all the tests are passing for the project. You can use Shields to add some to your README. Many services also have instructions for adding a badge.

<<<<<<< HEAD
## Visuals
Depending on what you are making, it can be a good idea to include screenshots or even a video (you'll frequently see GIFs rather than actual videos). Tools like ttygif can help, but check out Asciinema for a more sophisticated method.

## Installation
Within a particular ecosystem, there may be a common way of installing things, such as using Yarn, NuGet, or Homebrew. However, consider the possibility that whoever is reading your README is a novice and would like more guidance. Listing specific steps helps remove ambiguity and gets people to using your project as quickly as possible. If it only runs in a specific context like a particular programming language version or operating system or has dependencies that have to be installed manually, also add a Requirements subsection.

## Usage
Use examples liberally, and show the expected output if you can. It's helpful to have inline the smallest example of usage that you can demonstrate, while providing links to more sophisticated examples if they are too long to reasonably include in the README.

## Support
Tell people where they can go to for help. It can be any combination of an issue tracker, a chat room, an email address, etc.

## Roadmap
If you have ideas for releases in the future, it is a good idea to list them in the README.

## Contributing
State if you are open to contributions and what your requirements are for accepting them.

For people who want to make changes to your project, it's helpful to have some documentation on how to get started. Perhaps there is a script that they should run or some environment variables that they need to set. Make these steps explicit. These instructions could also be useful to your future self.

You can also document commands to lint the code or run tests. These steps help to ensure high code quality and reduce the likelihood that the changes inadvertently break something. Having instructions for running tests is especially helpful if it requires external setup, such as starting a Selenium server for testing in a browser.

## Authors and acknowledgment
Show your appreciation to those who have contributed to the project.

## License
For open source projects, say how it is licensed.

## Project status
If you have run out of energy or time for your project, put a note at the top of the README saying that development has slowed down or stopped completely. Someone may choose to fork your project or volunteer to step in as a maintainer or owner, allowing your project to keep going. You can also make an explicit request for maintainers.
=======
MIT License
>>>>>>> dev
