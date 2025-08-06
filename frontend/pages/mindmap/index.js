// pages/mindmap/index.js
const app = getApp()

Page({
  data: {
    mindmapData: null,
    originalMindmapData: null,  // 添加原始数据备份
    loading: false,
    loadingText: '',
    showEditModal: false,
    editModalTitle: '',
    editingText: '',
    editingNode: null,
    showNodeMenu: false,
    menuX: 0,
    menuY: 0,
    selectedNode: null,
    scale: 1,  // 添加缩放比例
    minScale: 0.5,  // 最小缩放
    maxScale: 2,    // 最大缩放
    movableViewX: 0,  // movable-view的x位置
    movableViewY: 0,  // movable-view的y位置
  },

  onLoad(options) {
    console.log('思维导图页面加载，参数:', options)
    if (options.title && options.content) {
      this.setData({
        noteId: options.note_id ? parseInt(options.note_id) : null,
        noteTitle: decodeURIComponent(options.title),
        noteContent: decodeURIComponent(options.content)
      })
      console.log('设置笔记数据:', {
        noteId: options.note_id ? parseInt(options.note_id) : null,
        title: decodeURIComponent(options.title),
        content: decodeURIComponent(options.content)
      })
      this.generateMindMap()
    } else {
      console.error('缺少必要的参数')
      wx.showToast({
        title: '参数错误',
        icon: 'none'
      })
    }
  },

  // 计算movable-view的初始位置，使思维导图居中
  calculateInitialPosition() {
    const query = wx.createSelectorQuery()
    query.select('.mindmap-container').boundingClientRect()
    query.select('.mindmap-content').boundingClientRect()
    query.exec((res) => {
      if (res[0] && res[1]) {
        const containerRect = res[0]
        const contentRect = res[1]
        
        // 计算居中位置
        // movable-view的尺寸是容器的2倍，所以需要调整位置
        // 由于movable-view是200%的尺寸，我们需要计算正确的偏移量
        const x = -(contentRect.width - containerRect.width) / 2
        const y = -(contentRect.height - containerRect.height) / 2
        
        console.log('计算初始位置:', {
          containerWidth: containerRect.width,
          containerHeight: containerRect.height,
          contentWidth: contentRect.width,
          contentHeight: contentRect.height,
          x: x,
          y: y
        })
        
        this.setData({
          movableViewX: x,
          movableViewY: y
        })
      }
    })
  },

  // 生成思维导图
  generateMindMap() {
    const { noteId, noteTitle, noteContent } = this.data
    
    this.setData({ 
      loading: true,
      loadingText: '正在生成思维导图...'
    })

    wx.request({
      url: `${app.globalData.baseUrl}/mindmap`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        note_id: noteId,
        title: noteTitle,
        content: noteContent
      },
      success: (res) => {
        console.log('思维导图响应:', res.data)
        if (res.statusCode === 200 && res.data.data && res.data.data.structure) {
          // 保存原始数据的深拷贝
          const originalData = JSON.parse(JSON.stringify(res.data.data.structure))
          this.setData({ 
            mindmapData: res.data.data.structure,
            originalMindmapData: originalData
          })
          console.log('设置思维导图数据:', res.data.data.structure)
          
          // 延迟计算初始位置，确保DOM已渲染
          setTimeout(() => {
            this.calculateInitialPosition()
          }, 100)
        } else {
          console.error('思维导图数据格式错误:', res.data)
          wx.showToast({
            title: res.data.error || '生成思维导图失败',
            icon: 'none'
          })
        }
      },
      fail: () => {
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      },
      complete: () => {
        this.setData({ 
          loading: false,
          loadingText: ''
        })
      }
    })
  },

  // 重新生成思维导图
  regenerateMindMap() {
    const { noteId, noteTitle, noteContent } = this.data
    
    this.setData({ 
      loading: true,
      loadingText: '正在重新生成思维导图...'
    })

    wx.request({
      url: `${app.globalData.baseUrl}/mindmap/regenerate`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        note_id: noteId,
        title: noteTitle,
        content: noteContent
      },
      success: (res) => {
        console.log('重新生成思维导图响应:', res.data)
        if (res.statusCode === 200 && res.data.data && res.data.data.structure) {
          // 保存原始数据的深拷贝
          const originalData = JSON.parse(JSON.stringify(res.data.data.structure))
          this.setData({ 
            mindmapData: res.data.data.structure,
            originalMindmapData: originalData
          })
          console.log('设置重新生成的思维导图数据:', res.data.data.structure)
          
          // 延迟计算初始位置，确保DOM已渲染
          setTimeout(() => {
            this.calculateInitialPosition()
          }, 100)
          
          wx.showToast({
            title: '重新生成成功',
            icon: 'success'
          })
        } else {
          console.error('重新生成思维导图数据格式错误:', res.data)
          wx.showToast({
            title: res.data.error || '重新生成思维导图失败',
            icon: 'none'
          })
        }
      },
      fail: () => {
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      },
      complete: () => {
        this.setData({ 
          loading: false,
          loadingText: ''
        })
      }
    })
  },

  // 重新生成所有内容
  regenerateAll() {
    wx.showModal({
      title: '确认重新生成',
      content: '确定要重新生成思维导图吗？这将基于当前笔记内容生成全新的思维导图结构。',
      confirmText: '重新生成',
      confirmColor: '#007AFF',
      cancelText: '取消',
      success: (res) => {
        if (res.confirm) {
          this.regenerateMindMap()
        }
      }
    })
  },

  // 节点点击
  onNodeTap(e) {
    const node = e.currentTarget.dataset.node
    const nodeId = e.currentTarget.id || `node-${node.id}`  // 确保节点有id

    // 使用createSelectorQuery获取节点位置
    const query = wx.createSelectorQuery()
    query.select(`#${nodeId}`).boundingClientRect()
    query.exec((res) => {
      if (res[0]) {
        this.setData({
          selectedNode: node,
          showNodeMenu: true,
          menuX: res[0].right,
          menuY: res[0].top
        })
      }
    })
  },

  // 点击空白区域退出选择框
  onBackgroundTap(e) {
    // 检查点击的是否是节点
    if (e.target.id && e.target.id.startsWith('node-')) {
      return // 如果点击的是节点，不处理
    }
    
    // 点击空白区域，关闭节点菜单
    this.setData({
      showNodeMenu: false,
      selectedNode: null
    })
  },

  // 添加子节点
  onAddChild() {
    const { selectedNode } = this.data
    if (!selectedNode) {
      wx.showToast({
        title: '请先选择节点',
        icon: 'none'
      })
      return
    }
    
    // 检查节点层级，第4层节点不能添加子节点
    if (selectedNode.level >= 4) {
      wx.showToast({
        title: '该节点已达到最大层级',
        icon: 'none'
      })
      return
    }
    
    this.setData({
      showNodeMenu: false,
      showEditModal: true,
      editModalTitle: '添加子节点',
      editingText: '',
      editingNode: selectedNode
    })
  },

  // 编辑节点
  onEditNode() {
    this.setData({
      showNodeMenu: false,
      showEditModal: true,
      editModalTitle: '编辑节点',
      editingText: this.data.selectedNode.text
    })
  },

  // 删除节点
  onDeleteNode() {
    const { selectedNode, mindmapData } = this.data
    if (selectedNode.id === 'root') {
      wx.showToast({
        title: '不能删除根节点',
        icon: 'none'
      })
      return
    }

    // 添加确认对话框
    wx.showModal({
      title: '确认删除',
      content: '确定要删除该节点吗？删除后将无法恢复，且会同时删除其所有子节点。',
      confirmText: '删除',
      confirmColor: '#FF4444',
      cancelText: '取消',
      success: (res) => {
        if (res.confirm) {
          // 用户点击确定，执行删除操作
          this.deleteNodeFromTree(mindmapData, selectedNode.id)
          this.setData({
            showNodeMenu: false,
            mindmapData: { ...mindmapData }
          })
          wx.showToast({
            title: '删除成功',
            icon: 'success'
          })
        } else {
          // 用户点击取消，关闭菜单
          this.setData({
            showNodeMenu: false
          })
        }
      }
    })
  },

  // 从树中删除节点
  deleteNodeFromTree(node, targetId) {
    if (!node.children) return false
    
    const index = node.children.findIndex(child => child.id === targetId)
    if (index !== -1) {
      node.children.splice(index, 1)
      return true
    }

    return node.children.some(child => this.deleteNodeFromTree(child, targetId))
  },

  // 节点文本输入
  onNodeTextInput(e) {
    this.setData({
      editingText: e.detail.value
    })
  },

  // 确认编辑
  onEditConfirm() {
    const { editingNode, editingText, mindmapData } = this.data
    
    if (this.data.editModalTitle === '添加子节点') {
      // 添加新节点
      const newNode = {
        id: `node_${Date.now()}`,
        text: editingText,
        level: editingNode.level + 1,
        children: []
      }
      
      this.addChildNode(mindmapData, editingNode.id, newNode)
    } else {
      // 更新节点文本
      this.updateNodeText(mindmapData, this.data.selectedNode.id, editingText)
    }

    this.setData({
      showEditModal: false,
      mindmapData: { ...mindmapData }
    })
  },

  // 添加子节点
  addChildNode(node, parentId, newNode) {
    if (node.id === parentId) {
      if (!node.children) node.children = []
      node.children.push(newNode)
      return true
    }

    if (node.children) {
      return node.children.some(child => this.addChildNode(child, parentId, newNode))
    }

    return false
  },

  // 更新节点文本
  updateNodeText(node, targetId, newText) {
    if (node.id === targetId) {
      node.text = newText
      return true
    }

    if (node.children) {
      return node.children.some(child => this.updateNodeText(child, targetId, newText))
    }

    return false
  },

  // 取消编辑
  onEditCancel() {
    this.setData({
      showEditModal: false
    })
  },

  // 滚动处理
  onScroll(e) {
    // 关闭节点菜单
    this.setData({
      showNodeMenu: false
    })
  },

  // 保存
  onSave() {
    const { mindmapData, noteId } = this.data
    
    this.setData({ 
      loading: true,
      loadingText: '正在保存...'
    })

    // 调用后端API保存更新后的思维导图
    wx.request({
      url: `${app.globalData.baseUrl}/mindmap/update`,
      method: 'PUT',
      header: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${app.globalData.token}`
      },
      data: {
        note_id: noteId,
        structure: mindmapData
      },
      success: (res) => {
        console.log('保存思维导图响应:', res.data)
        if (res.statusCode === 200) {
          // 更新原始数据备份
          const updatedData = JSON.parse(JSON.stringify(mindmapData))
          this.setData({
            originalMindmapData: updatedData
          })
          
          wx.showToast({
            title: '保存成功',
            icon: 'success'
          })
        } else {
          wx.showToast({
            title: res.data.error || '保存失败',
            icon: 'none'
          })
        }
      },
      fail: () => {
        wx.showToast({
          title: '网络错误',
          icon: 'none'
        })
      },
      complete: () => {
        this.setData({ 
          loading: false,
          loadingText: ''
        })
      }
    })
  },

  // 返回
  onBack() {
    wx.navigateBack()
  },

  // 处理缩放手势
  onScale(e) {
    let newScale = this.data.scale * e.detail.scale
    
    // 限制缩放范围
    newScale = Math.max(this.data.minScale, Math.min(this.data.maxScale, newScale))
    
    this.setData({
      scale: newScale,
      showNodeMenu: false  // 缩放时关闭节点菜单
    })
  },

  // 重置所有内容（恢复到原始状态）
  resetAll() {
    wx.showModal({
      title: '确认重置',
      content: '确定要重置吗？这将恢复到初始状态，所有修改都将丢失。',
      confirmText: '重置',
      confirmColor: '#FF4444',
      cancelText: '取消',
      success: (res) => {
        if (res.confirm) {
          // 恢复原始数据的深拷贝
          const restoredData = JSON.parse(JSON.stringify(this.data.originalMindmapData))
          this.setData({
            mindmapData: restoredData,
            scale: 1,
            showNodeMenu: false,
            showEditModal: false
          })
          wx.showToast({
            title: '已重置',
            icon: 'success'
          })
        }
      }
    })
  },

  // 重置缩放
  resetScale() {
    this.setData({
      scale: 1,
      showNodeMenu: false
    })
  }
}) 