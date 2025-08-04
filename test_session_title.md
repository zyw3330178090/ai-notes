# 会话标题功能测试

## 功能说明
1. 新创建的会话标题初始为空字符串
2. 前端显示空标题为"新对话"
3. 用户发送第一条消息后，AI自动生成会话标题
4. 标题生成失败时使用默认标题"新对话"

## 测试步骤

### 1. 创建新会话
- 在AI页面点击"+"按钮创建新会话
- 验证会话标题显示为"新对话"
- 验证数据库中会话标题为空字符串

### 2. 发送第一条消息
- 在新会话中输入第一条消息（如："你好，请介绍一下这个软件的功能"）
- 发送消息
- 验证AI回复后，会话标题自动更新为生成的标题（如："软件功能介绍"）

### 3. 发送后续消息
- 继续发送消息
- 验证会话标题不再变化

### 4. 切换会话
- 切换到其他会话
- 验证会话标题正确显示

### 5. 会话列表页面
- 进入会话列表页面
- 验证空标题的会话显示为"新对话"
- 验证有标题的会话显示正确标题

## 修改的文件

### 后端修改
1. `backend/internal/service/chat_session.go` - 修改CreateSession方法，初始标题为空
2. `backend/internal/service/ai.go` - 添加GenerateSessionTitle方法
3. `backend/internal/api/ai.go` - 在Chat和ChatStream方法中添加标题生成逻辑
4. `backend/internal/service/chat_session.go` - 添加GetSessionMessageCount方法

### 前端修改
1. `frontend/pages/ai/index.wxml` - 修改标题显示逻辑
2. `frontend/pages/ai/index.js` - 修改创建会话和聊天完成的处理
3. `frontend/pages/sessions/index.wxml` - 修改会话列表标题显示

## 技术实现
1. 会话创建时标题设为空字符串
2. 前端显示时使用 `title || '新对话'` 逻辑
3. 用户发送第一条消息时检查消息数量
4. 如果消息数量为0，调用AI生成标题
5. 更新数据库中的会话标题
6. 聊天完成后刷新会话列表 