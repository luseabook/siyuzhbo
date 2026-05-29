// packageUser/pages/feedback/index.js - 意见反馈页面
// **Validates: Requirements 28.9 (Feature switch page access control for feedback)**
const feedbackService = require('../../../services/feedback')
const { guardPage } = require('../../../utils/featureGuard')

Page({
  data: {
    // 功能是否启用
    featureEnabled: true,
    
    // 当前模式: 'submit' 提交反馈, 'list' 反馈列表
    mode: 'submit',
    
    // 提交表单数据
    type: 'suggestion',
    typeIndex: 0,
    typeOptions: ['建议', 'Bug反馈', '投诉', '其他'],
    typeValues: ['suggestion', 'bug', 'complaint', 'other'],
    content: '',
    images: [],
    contact: '',
    
    // 提交状态
    submitting: false,
    
    // 列表数据
    feedbackList: [],
    loading: true,
    loadingMore: false,
    hasMore: true,
    page: 1,
    perPage: 10,
    
    // 详情弹窗
    showDetail: false,
    currentFeedback: null,
    
    // 图片上传限制
    maxImages: 9
  },

  onLoad(options) {
    // 使用功能守卫检查页面访问权限
    if (!guardPage('/packageUser/pages/feedback/index')) {
      this.setData({ featureEnabled: false })
      return
    }
    
    // 支持通过参数切换模式
    const mode = options.mode || 'submit'
    this.setData({ mode })
    
    if (mode === 'list') {
      this.loadFeedbackList()
    } else {
      this.setData({ loading: false })
    }
  },

  onShow() {
    // 如果是列表模式，刷新数据
    if (this.data.mode === 'list') {
      this.refreshList()
    }
  },

  // 切换模式
  switchMode(e) {
    const mode = e.currentTarget.dataset.mode
    this.setData({ mode })
    
    if (mode === 'list' && this.data.feedbackList.length === 0) {
      this.loadFeedbackList()
    }
  },

  // ========== 提交反馈相关 ==========
  
  // 选择反馈类型
  onTypeChange(e) {
    const typeIndex = parseInt(e.detail.value, 10)
    this.setData({
      typeIndex,
      type: this.data.typeValues[typeIndex]
    })
  },

  // 输入反馈内容
  onContentInput(e) {
    this.setData({
      content: e.detail.value
    })
  },

  // 输入联系方式
  onContactInput(e) {
    this.setData({
      contact: e.detail.value
    })
  },

  // 选择图片
  chooseImage() {
    const { images, maxImages } = this.data
    const remainCount = maxImages - images.length
    
    if (remainCount <= 0) {
      wx.showToast({ title: `最多上传${maxImages}张图片`, icon: 'none' })
      return
    }
    
    wx.chooseMedia({
      count: remainCount,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      sizeType: ['compressed'],
      success: (res) => {
        const tempFiles = res.tempFiles || []
        this.uploadImages(tempFiles)
      },
      fail: (err) => {
        if (err.errMsg && !err.errMsg.includes('cancel')) {
          wx.showToast({ title: '选择图片失败', icon: 'none' })
        }
      }
    })
  },

  // 上传图片
  async uploadImages(tempFiles) {
    if (!tempFiles || tempFiles.length === 0) return
    
    wx.showLoading({ title: '上传中...', mask: true })
    
    const uploadedImages = [...this.data.images]
    let successCount = 0
    
    for (const file of tempFiles) {
      try {
        const res = await feedbackService.uploadFeedbackImage(file.tempFilePath)
        const url = res.url || (res.data && res.data.url)
        
        if (url) {
          uploadedImages.push(url)
          successCount++
        }
      } catch (e) {
        console.error('上传图片失败:', e)
      }
    }
    
    wx.hideLoading()
    
    this.setData({ images: uploadedImages })
    
    if (successCount < tempFiles.length) {
      wx.showToast({ 
        title: `${successCount}/${tempFiles.length}张上传成功`, 
        icon: 'none' 
      })
    }
  },

  // 预览图片
  previewImage(e) {
    const { url } = e.currentTarget.dataset
    wx.previewImage({
      current: url,
      urls: this.data.images
    })
  },

  // 删除图片
  deleteImage(e) {
    const { index } = e.currentTarget.dataset
    const images = [...this.data.images]
    images.splice(index, 1)
    this.setData({ images })
  },

  // 验证表单
  validateForm() {
    const { content } = this.data
    
    if (!content || !content.trim()) {
      wx.showToast({ title: '请输入反馈内容', icon: 'none' })
      return false
    }
    
    if (content.trim().length < 10) {
      wx.showToast({ title: '反馈内容至少10个字符', icon: 'none' })
      return false
    }
    
    if (content.trim().length > 1000) {
      wx.showToast({ title: '反馈内容不能超过1000个字符', icon: 'none' })
      return false
    }
    
    return true
  },

  // 提交反馈
  async submitFeedback() {
    if (!this.validateForm()) return
    
    const { type, content, images, contact, submitting } = this.data
    
    if (submitting) return
    
    this.setData({ submitting: true })
    
    try {
      const feedbackData = {
        type,
        content: content.trim(),
        images,
        contact: contact.trim()
      }
      
      await feedbackService.createFeedback(feedbackData)
      
      wx.showToast({ 
        title: '提交成功', 
        icon: 'success',
        duration: 2000
      })
      
      // 重置表单
      this.setData({
        type: 'suggestion',
        typeIndex: 0,
        content: '',
        images: [],
        contact: ''
      })
      
      // 延迟切换到列表模式
      setTimeout(() => {
        this.setData({ mode: 'list' })
        this.refreshList()
      }, 1500)
      
    } catch (e) {
      console.error('提交反馈失败:', e)
      wx.showToast({ title: e.message || '提交失败', icon: 'none' })
    } finally {
      this.setData({ submitting: false })
    }
  },

  // ========== 反馈列表相关 ==========
  
  // 加载反馈列表
  async loadFeedbackList() {
    const { page, perPage, feedbackList, loadingMore } = this.data
    
    if (loadingMore) return
    
    this.setData({ 
      loading: page === 1,
      loadingMore: page > 1 
    })
    
    try {
      const res = await feedbackService.getFeedbackList({
        page,
        per_page: perPage
      })
      
      const list = Array.isArray(res.data)
        ? res.data
        : (Array.isArray(res.list) ? res.list : (Array.isArray(res) ? res : []))
      const total = Number.isFinite(Number(res.total)) ? Number(res.total) : list.length
      
      // 处理列表数据
      const processedList = list.map(item => ({
        ...item,
        typeText: feedbackService.getTypeText(item.type),
        statusText: feedbackService.getStatusText(item.status),
        createdAtText: this.formatDate(item.created_at)
      }))
      
      const newList = page === 1 ? processedList : [...feedbackList, ...processedList]
      const hasMore = newList.length < total
      
      this.setData({
        feedbackList: newList,
        hasMore,
        loading: false,
        loadingMore: false
      })
    } catch (e) {
      console.error('获取反馈列表失败:', e)
      wx.showToast({ title: '获取列表失败', icon: 'none' })
      this.setData({ loading: false, loadingMore: false })
    }
  },

  // 刷新列表
  refreshList() {
    this.setData({ page: 1, hasMore: true })
    this.loadFeedbackList()
  },

  // 加载更多
  loadMore() {
    if (!this.data.hasMore || this.data.loadingMore) return
    
    this.setData({ page: this.data.page + 1 })
    this.loadFeedbackList()
  },

  // 下拉刷新
  onPullDownRefresh() {
    if (this.data.mode === 'list') {
      this.refreshList()
    }
    wx.stopPullDownRefresh()
  },

  // 上拉加载更多
  onReachBottom() {
    if (this.data.mode === 'list') {
      this.loadMore()
    }
  },

  // 查看反馈详情
  async viewDetail(e) {
    const { id } = e.currentTarget.dataset
    
    wx.showLoading({ title: '加载中...', mask: true })
    
    try {
      const feedback = await feedbackService.getFeedbackDetail(id)
      
      this.setData({
        currentFeedback: {
          ...feedback,
          typeText: feedbackService.getTypeText(feedback.type),
          statusText: feedbackService.getStatusText(feedback.status),
          createdAtText: this.formatDate(feedback.created_at),
          repliedAtText: feedback.replied_at ? this.formatDate(feedback.replied_at) : ''
        },
        showDetail: true
      })
    } catch (e) {
      console.error('获取反馈详情失败:', e)
      wx.showToast({ title: '获取详情失败', icon: 'none' })
    } finally {
      wx.hideLoading()
    }
  },

  // 关闭详情弹窗
  closeDetail() {
    this.setData({
      showDetail: false,
      currentFeedback: null
    })
  },

  // 预览详情图片
  previewDetailImage(e) {
    const { url } = e.currentTarget.dataset
    const images = (this.data.currentFeedback && this.data.currentFeedback.images) || []
    wx.previewImage({
      current: url,
      urls: images
    })
  },

  // ========== 工具方法 ==========
  
  // 格式化日期
  formatDate(dateStr) {
    if (!dateStr) return ''
    
    const date = new Date(dateStr)
    const year = date.getFullYear()
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    const hour = String(date.getHours()).padStart(2, '0')
    const minute = String(date.getMinutes()).padStart(2, '0')
    
    return `${year}-${month}-${day} ${hour}:${minute}`
  }
})
