# 头像缓存更新问题修复

## 问题描述
在个人中心页面修改头像后，AI页面的头像没有及时更新，仍然显示旧的头像。

## 问题原因
1. 个人中心页面修改头像后，只更新了本地页面的数据
2. 没有更新全局的用户信息缓存
3. AI页面使用缓存中的头像数据，所以没有看到更新

## 修复方案

### 1. 修改个人中心页面 (`frontend/pages/profile/index.js`)

#### 头像上传成功后更新缓存
```javascript
// 在uploadAvatar方法的success回调中添加
const app = getApp();
if (app.globalData.userInfo) {
  app.globalData.userInfo.avatar = avatarUrl;
}
if (app.globalData.userInfoCache) {
  app.globalData.userInfoCache.avatar = avatarUrl;
}
```

#### 保存个人信息时更新缓存
```javascript
// 在saveProfile方法的success回调中添加
const app = getApp();
if (app.globalData.userInfo) {
  app.globalData.userInfo.username = this.data.tempUsername.trim();
  app.globalData.userInfo.avatar = this.data.userInfo.avatar;
}
if (app.globalData.userInfoCache) {
  app.globalData.userInfoCache.username = this.data.tempUsername.trim();
  app.globalData.userInfoCache.avatar = this.data.userInfo.avatar;
}
```

### 2. 修改AI页面 (`frontend/pages/ai/index.js`)

#### 添加头像刷新检查方法
```javascript
refreshAvatarIfNeeded() {
  const app = getApp();
  const cachedUserInfo = app.getUserInfoFromCache();
  
  if (cachedUserInfo && cachedUserInfo.avatar) {
    let cachedAvatarUrl = cachedUserInfo.avatar;
    if (!cachedAvatarUrl.startsWith('http')) {
      cachedAvatarUrl = `${app.globalData.baseUrl.replace('/api/v1', '')}${cachedAvatarUrl}`;
    }
    
    if (this.data.userAvatar !== cachedAvatarUrl) {
      console.log('检测到头像已更新，刷新头像显示');
      this.setData({
        userAvatar: cachedAvatarUrl,
        avatarLoaded: true
      });
    }
  }
}
```

#### 在页面显示时检查头像更新
```javascript
onShow() {
  // 检查是否需要刷新头像（从个人中心页面返回时）
  this.refreshAvatarIfNeeded()
  
  // 其他逻辑...
}
```

## 测试步骤

### 1. 修改头像
- 进入个人中心页面
- 点击头像进行修改
- 上传新的头像
- 验证头像上传成功

### 2. 检查AI页面头像更新
- 从个人中心页面返回到AI页面
- 验证AI页面的用户头像已更新为新头像
- 检查控制台是否有"检测到头像已更新"的日志

### 3. 检查缓存更新
- 在AI页面查看控制台日志
- 验证缓存中的头像URL已更新
- 验证全局用户信息中的头像已更新

## 技术实现细节

### 缓存更新机制
1. **个人中心页面**：头像上传成功后立即更新全局缓存
2. **AI页面**：页面显示时检查缓存中的头像是否与当前显示的头像不同
3. **自动刷新**：如果检测到头像已更新，自动刷新显示

### 缓存数据结构
```javascript
// 全局用户信息缓存
app.globalData.userInfo = {
  id: 1,
  username: "用户名",
  avatar: "/uploads/avatar.jpg"
}

// 用户信息缓存
app.globalData.userInfoCache = {
  id: 1,
  username: "用户名", 
  avatar: "/uploads/avatar.jpg"
}
```

### URL处理
- 后端返回的头像URL可能是相对路径（如：`/uploads/avatar.jpg`）
- 前端需要添加baseUrl前缀转换为完整URL
- 缓存中存储相对路径，显示时转换为完整URL

## 调试信息
前端会输出以下调试信息：
- "检测到头像已更新，刷新头像显示"
- "当前头像: xxx"
- "缓存头像: xxx"
- "从缓存设置头像: xxx"
- "从全局数据设置头像: xxx" 