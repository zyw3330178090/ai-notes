// pages/ai/index.js
const app = getApp()

Page({
  data: {
    messages: [],
    inputValue: '',
    loading: false,
    scrollToMessage: '',
    currentNoteId: null,
    currentNote: null
  },

  onLoad(options) {
    // 如果从笔记页面跳转过来
    if (options.noteId) {
      this.setData({
        currentNoteId: options.noteId
      })
      this.loadNote(options.noteId)
    }
  },

  // 加载笔记详情
  loadNote(noteId) {
    wx.request({
      url: `${app.globalData.baseUrl}/notes/${noteId}`,
      method: 'GET',
      header: {
        'Authorization': `Bearer ${app.globalData.token}`
      },
      success: (res) => {
        if (res.statusCode === 200) {
          const note = res.data.data
          this.setData({
            currentNote: note
          })
          // 添加系统消息
          this.addMessage({
            role: 'system',
            content: `我已经加载了你的笔记"${note.title}"。你可以让我：\n1. 生成笔记摘要\n2. 推荐相关标签\n3. 回答笔记相关的问题`
          })
        }
      }
    })
  },

  // 生成笔记摘要
  generateSummary() {
    const { currentNote } = this.data
    if (!currentNote) return

    this.setData({ loading: true })
    wx.request({
      url: `${app.globalData.baseUrl}/ai/summary`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        content: currentNote.content
      },
      success: (res) => {
        if (res.statusCode === 200) {
          this.addMessage({
            role: 'assistant',
            content: res.data.data.summary
          })
        } else {
          this.addMessage({
            role: 'assistant',
            content: '抱歉，生成摘要失败：' + (res.data.error || '未知错误')
          })
        }
      },
      fail: () => {
        this.addMessage({
          role: 'assistant',
          content: '抱歉，网络错误，请稍后再试。'
        })
      },
      complete: () => {
        this.setData({ loading: false })
      }
    })
  },

  // 生成标签
  generateTags() {
    const { currentNote } = this.data
    if (!currentNote) return

    this.setData({ loading: true })
    wx.request({
      url: `${app.globalData.baseUrl}/ai/tags`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        title: currentNote.title,
        content: currentNote.content
      },
      success: (res) => {
        if (res.statusCode === 200) {
          const tags = res.data.data.tags
          this.addMessage({
            role: 'assistant',
            content: `为你的笔记推荐以下标签：\n${tags.join('、')}`
          })
        } else {
          this.addMessage({
            role: 'assistant',
            content: '抱歉，生成标签失败：' + (res.data.error || '未知错误')
          })
        }
      },
      fail: () => {
        this.addMessage({
          role: 'assistant',
          content: '抱歉，网络错误，请稍后再试。'
        })
      },
      complete: () => {
        this.setData({ loading: false })
      }
    })
  },

  // 发送消息
  onSend() {
    const { inputValue, loading } = this.data
    if (!inputValue.trim() || loading) return

    // 添加用户消息
    this.addMessage({
      role: 'user',
      content: inputValue
    })

    // 清空输入框
    this.setData({ inputValue: '' })

    // 处理特殊命令
    const command = inputValue.trim().toLowerCase()
    if (command === '生成摘要' || command === '总结') {
      this.generateSummary()
      return
    }
    if (command === '生成标签' || command === '推荐标签') {
      this.generateTags()
      return
    }

    // 发送到AI聊天接口
    this.setData({ loading: true })
    wx.request({
      url: `${app.globalData.baseUrl}/ai/chat`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        messages: this.data.messages
      },
      success: (res) => {
        if (res.statusCode === 200) {
          this.addMessage({
            role: 'assistant',
            content: res.data.data.content
          })
        } else {
          this.addMessage({
            role: 'assistant',
            content: '抱歉，我遇到了问题：' + (res.data.error || '未知错误')
          })
        }
      },
      fail: (err) => {
        console.error('AI聊天失败:', err)
        this.addMessage({
          role: 'assistant',
          content: '抱歉，网络错误，请稍后再试。'
        })
      },
      complete: () => {
        this.setData({ loading: false })
      }
    })
  },

  // 添加消息
  addMessage(message) {
    const messages = [...this.data.messages, message]
    this.setData({
      messages,
      scrollToMessage: `msg-${messages.length - 1}`
    })
  },

  // 输入事件
  onInput(e) {
    this.setData({
      inputValue: e.detail.value
    })
  },

  // 上拉加载更多历史消息
  onScrollToUpper() {
    // TODO: 实现加载历史消息
  }
})