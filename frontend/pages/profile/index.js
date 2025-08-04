// pages/profile/index.js
Page({

  /**
   * 页面的初始数据
   */
  data: {
    userInfo: {},
    isEditing: false,
    isSaving: false,
    tempUsername: '',
    hasDeletedNotes: false
  },

  /**
   * 生命周期函数--监听页面加载
   */
  onLoad(options) {
    this.loadUserProfile();
    this.checkDeletedNotes();
  },

  /**
   * 生命周期函数--监听页面显示
   */
  onShow() {
    this.checkDeletedNotes();
    
    // 检查是否需要更新回收站图标
    const app = getApp();
    if (app.globalData.needRefreshTrashIcon) {
      this.checkDeletedNotes();
      app.globalData.needRefreshTrashIcon = false;
    }
  },

  loadUserProfile() {
    const token = wx.getStorageSync('token');
    if (!token) {
      wx.redirectTo({ url: '/pages/login/index' });
      return;
    }
    wx.request({
      url: 'http://localhost:8080/api/v1/user/profile', // 假设后端有此接口
      method: 'GET',
      header: {
        'Authorization': 'Bearer ' + token
      },
      success: (res) => {
        if (res.statusCode === 200 && res.data) {
          this.setData({ 
            userInfo: res.data.data || {},
            tempUsername: res.data.data.username || ''
          });
        } else if (res.statusCode === 401) {
          wx.removeStorageSync('token');
          wx.redirectTo({ url: '/pages/login/index' });
        }
      },
      fail: () => {
        wx.showToast({ title: '获取用户信息失败', icon: 'none' });
      }
    });
  },

  // 检查是否有已删除的笔记
  checkDeletedNotes() {
    const token = wx.getStorageSync('token');
    if (!token) return;

    wx.request({
      url: 'http://localhost:8080/api/v1/notes/deleted?page=1&page_size=1',
      method: 'GET',
      header: {
        'Authorization': 'Bearer ' + token
      },
      success: (res) => {
        if (res.statusCode === 200 && res.data.data) {
          this.setData({
            hasDeletedNotes: res.data.data.total > 0
          });
        }
      },
      fail: () => {
        // 请求失败时不显示错误，静默处理
      }
    });
  },

  // 跳转到回收站页面
  goToTrash() {
    wx.navigateTo({
      url: '/pages/trash/index'
    });
  },

  startEdit() {
    this.setData({ 
      isEditing: true,
      tempUsername: this.data.userInfo.username || ''
    });
  },

  cancelEdit() {
    this.setData({ 
      isEditing: false,
      tempUsername: this.data.userInfo.username || ''
    });
  },

  onUsernameInput(e) {
    this.setData({
      tempUsername: e.detail.value
    });
  },

  chooseAvatar() {
    wx.chooseImage({
      count: 1,
      sizeType: ['compressed'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        const tempFilePath = res.tempFilePaths[0];
        this.uploadAvatar(tempFilePath);
      }
    });
  },

  uploadAvatar(filePath) {
    const token = wx.getStorageSync('token');
    wx.uploadFile({
      url: 'http://localhost:8080/api/v1/user/avatar',
      filePath: filePath,
      name: 'avatar',
      header: {
        'Authorization': 'Bearer ' + token
      },
      success: (res) => {
        const data = JSON.parse(res.data);
        if (data.message === '头像上传成功') {
          const avatarUrl = 'http://localhost:8080' + data.data.avatar_url;
          this.setData({
            'userInfo.avatar': avatarUrl
          });
          
          // 更新全局用户信息缓存
          const app = getApp();
          if (app.globalData.userInfo) {
            app.globalData.userInfo.avatar = avatarUrl;
          }
          if (app.globalData.userInfoCache) {
            app.globalData.userInfoCache.avatar = avatarUrl;
          }
          
          wx.showToast({ title: '头像上传成功', icon: 'success' });
        } else {
          wx.showToast({ title: '头像上传失败', icon: 'none' });
        }
      },
      fail: () => {
        wx.showToast({ title: '头像上传失败', icon: 'none' });
      }
    });
  },

  saveProfile() {
    if (!this.data.tempUsername.trim()) {
      wx.showToast({ title: '请输入昵称', icon: 'none' });
      return;
    }

    this.setData({ isSaving: true });
    const token = wx.getStorageSync('token');
    
    wx.request({
      url: 'http://localhost:8080/api/v1/user/profile',
      method: 'PUT',
      header: {
        'Authorization': 'Bearer ' + token,
        'Content-Type': 'application/json'
      },
      data: {
        username: this.data.tempUsername.trim(),
        avatar: this.data.userInfo.avatar
      },
      success: (res) => {
        if (res.statusCode === 200) {
          wx.showToast({ title: '保存成功', icon: 'success' });
          this.setData({ 
            isEditing: false,
            'userInfo.username': this.data.tempUsername.trim()
          });
          
          // 更新全局用户信息缓存
          const app = getApp();
          if (app.globalData.userInfo) {
            app.globalData.userInfo.username = this.data.tempUsername.trim();
            app.globalData.userInfo.avatar = this.data.userInfo.avatar;
          }
          if (app.globalData.userInfoCache) {
            app.globalData.userInfoCache.username = this.data.tempUsername.trim();
            app.globalData.userInfoCache.avatar = this.data.userInfo.avatar;
          }
          
          // 重新获取用户信息确保数据同步
          this.loadUserProfile();
        } else {
          wx.showToast({ title: '保存失败', icon: 'none' });
        }
      },
      fail: () => {
        wx.showToast({ title: '保存失败', icon: 'none' });
      },
      complete: () => {
        this.setData({ isSaving: false });
      }
    });
  },

  onLogout() {
    wx.removeStorageSync('token');
    wx.redirectTo({ url: '/pages/login/index' });
  },

  /**
   * 生命周期函数--监听页面初次渲染完成
   */
  onReady() {

  },

  /**
   * 生命周期函数--监听页面隐藏
   */
  onHide() {

  },

  /**
   * 生命周期函数--监听页面卸载
   */
  onUnload() {

  },

  /**
   * 页面相关事件处理函数--监听用户下拉动作
   */
  onPullDownRefresh() {

  },

  /**
   * 页面上拉触底事件的处理函数
   */
  onReachBottom() {

  },

  /**
   * 用户点击右上角分享
   */
  onShareAppMessage() {

  }
})