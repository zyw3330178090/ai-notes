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
    tempAvatar: '', // 新增：临时头像路径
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
    const app = getApp();
    wx.request({
      url: `${app.globalData.baseUrl}/user/profile`,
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

    const app = getApp();
    wx.request({
      url: `${app.globalData.baseUrl}/notes/deleted?page=1&page_size=1`,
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
      tempUsername: this.data.userInfo.username || '',
      tempAvatar: '' // 重置临时头像
    });
  },

  cancelEdit() {
    this.setData({ 
      isEditing: false,
      tempUsername: this.data.userInfo.username || '',
      tempAvatar: '' // 重置临时头像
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
        // 只设置预览，不上传
        this.setData({
          tempAvatar: tempFilePath
        });
      }
    });
  },

  // 上传头像到服务器
  uploadAvatarToServer(filePath) {
    return new Promise((resolve, reject) => {
      const token = wx.getStorageSync('token');
      const app = getApp();
      
      console.log('开始上传头像:', filePath);
      console.log('上传URL:', `${app.globalData.baseUrl}/user/avatar`);
      
      wx.uploadFile({
        url: `${app.globalData.baseUrl}/user/avatar`,
        filePath: filePath,
        name: 'avatar',
        header: {
          'Authorization': 'Bearer ' + token
        },
        success: (res) => {
          console.log('上传响应:', res);
          console.log('响应数据:', res.data);
          
          try {
            const data = JSON.parse(res.data);
            console.log('解析后的数据:', data);
            
            if (res.statusCode === 200 && data.message === '头像上传成功') {
              const baseUrl = app.globalData.baseUrl.replace('/api/v1', '');
              const avatarUrl = baseUrl + data.data.avatar_url;
              console.log('头像URL:', avatarUrl);
              resolve(avatarUrl);
            } else {
              console.error('上传失败，状态码:', res.statusCode, '消息:', data.message);
              reject(new Error(data.message || '头像上传失败'));
            }
          } catch (error) {
            console.error('解析响应数据失败:', error);
            reject(new Error('解析响应数据失败'));
          }
        },
        fail: (error) => {
          console.error('上传请求失败:', error);
          reject(new Error('网络请求失败'));
        }
      });
    });
  },

  saveProfile() {
    if (!this.data.tempUsername.trim()) {
      wx.showToast({ title: '请输入昵称', icon: 'none' });
      return;
    }

    this.setData({ isSaving: true });
    const token = wx.getStorageSync('token');
    
    // 如果有临时头像，先上传头像
    const saveProfileData = async () => {
      try {
        let finalAvatarUrl = this.data.userInfo.avatar;
        
        // 如果有临时头像，先上传
        if (this.data.tempAvatar) {
          wx.showLoading({ title: '上传头像中...' });
          finalAvatarUrl = await this.uploadAvatarToServer(this.data.tempAvatar);
          wx.hideLoading();
        }
        
        // 更新用户信息
        const app = getApp();
        wx.request({
          url: `${app.globalData.baseUrl}/user/profile`,
          method: 'PUT',
          header: {
            'Authorization': 'Bearer ' + token,
            'Content-Type': 'application/json'
          },
          data: {
            username: this.data.tempUsername.trim(),
            avatar: finalAvatarUrl
          },
          success: (res) => {
            if (res.statusCode === 200) {
              wx.showToast({ title: '保存成功', icon: 'success' });
              this.setData({ 
                isEditing: false,
                'userInfo.username': this.data.tempUsername.trim(),
                'userInfo.avatar': finalAvatarUrl,
                tempAvatar: '' // 清空临时头像
              });
              
              // 更新全局用户信息缓存
              const app = getApp();
              if (app.globalData.userInfo) {
                app.globalData.userInfo.username = this.data.tempUsername.trim();
                app.globalData.userInfo.avatar = finalAvatarUrl;
              }
              if (app.globalData.userInfoCache) {
                app.globalData.userInfoCache.username = this.data.tempUsername.trim();
                app.globalData.userInfoCache.avatar = finalAvatarUrl;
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
      } catch (error) {
        wx.hideLoading();
        console.error('保存失败:', error);
        wx.showToast({ 
          title: error.message || '头像上传失败', 
          icon: 'none',
          duration: 3000
        });
        this.setData({ isSaving: false });
      }
    };
    
    saveProfileData();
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