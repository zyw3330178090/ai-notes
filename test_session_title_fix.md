# 会话标题功能修复测试

## 问题描述
用户发送第一条消息后，数据库中标题已更新，但前端仍显示"新对话"。

## 修复方案
1. 在聊天完成后强制刷新会话列表
2. 直接获取当前会话详情并更新标题显示
3. 同时更新缓存和会话列表

## 修改的文件

### 后端修改
1. `backend/internal/api/ai.go` - 在Chat API响应中添加title_updated标记
2. `backend/internal/service/chat_session.go` - 添加GetSessionMessageCount方法
3. `backend/internal/service/ai.go` - 添加GenerateSessionTitle方法

### 前端修改
1. `frontend/pages/ai/index.js` - 添加updateCurrentSessionTitle和forceRefreshSessionList方法
2. `frontend/pages/ai/index.js` - 修改handleStreamComplete方法，在聊天完成后更新标题
3. `frontend/pages/ai/index.wxml` - 修改标题显示逻辑
4. `frontend/pages/sessions/index.wxml` - 修改会话列表标题显示

## 测试步骤

### 1. 创建新会话
- 在AI页面点击"+"按钮创建新会话
- 验证会话标题显示为"新对话"

### 2. 发送第一条消息
- 在新会话中输入第一条消息（如："你好，请介绍一下这个软件的功能"）
- 发送消息
- 验证AI回复后，会话标题自动更新为生成的标题（如："软件功能介绍"）

### 3. 检查控制台日志
- 查看是否有"直接更新当前会话标题"的日志
- 查看是否有"当前会话标题已更新为"的日志

### 4. 切换会话
- 切换到其他会话
- 验证会话标题正确显示

### 5. 会话列表页面
- 进入会话列表页面
- 验证标题显示正确

## 技术实现细节

### 后端实现
1. 会话创建时标题设为空字符串
2. 用户发送第一条消息时检查消息数量
3. 如果消息数量为0，调用AI生成标题
4. 更新数据库中的会话标题

### 前端实现
1. 前端显示时使用 `title || '新对话'` 逻辑
2. 聊天完成后调用`updateCurrentSessionTitle()`直接获取会话详情
3. 同时调用`forceRefreshSessionList()`刷新会话列表
4. 更新缓存和页面显示

## 调试信息
前端会输出以下调试信息：
- "直接更新当前会话标题，会话ID: xxx"
- "获取当前会话详情响应: xxx"
- "当前会话详情: xxx"
- "当前会话标题已更新为: xxx"
- "强制刷新会话列表响应: xxx" 