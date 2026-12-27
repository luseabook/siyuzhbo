// packageOrder/pages/refund/index.js - 退款申请页面
const orderService = require('../../../services/order')
const { upload } = require('../../../services/request')
const { featureSwitchStore } = require('../../../store/featureSwitch')

// 退款原因选项
const REFUND_REASONS = [
  '不想要了',
  '买错了/买多了',
  '商品与描述不符',
  '质量问题',
  '收到商品破损',
  '未按约定时间发货',
  '其他原因'
]

Page({
  data: {
    orderId: '',
    orderItemId: '',
    order: null,
    orderItem: null,
    loading: true,
    
    // 退款原因
    reasons: REFUND_REASONS,
    selectedReason: '',
    showReasonPicker: false,
    
    // 退款说明
    description: '',
    
    // 退款图片
    images: [],
    
    // 退款金额
    refundAmount: 0,
    
    // 提交状态
    submitting: false
  },

  onLoad(options) {
    if (featureSwitchStore.loaded && !featureSwitchStore.enableCommerce) {
      wx.reLaunch({ url: '/pages/index/index' })
      return
    }
    this.setData({
      orderId: options.order_id,
      orderItemId: options.item_id || ''
    })
    this.loadOrderInfo()
  },

  // 加载订单信息
  async loadOrderInfo() {
    const { orderId, orderItemId } = this.data
    
    this.setData({ loading: true })
    
    try {
      const order = await orderService.getOrderDetail(orderId)
      
      // 如果指定了订单项，只显示该项
      let orderItem = null
      let refundAmount = 0
      
      if (orderItemId) {
        orderItem = (order.items || []).find(item => item.id === orderItemId)
        if (orderItem) {
          refundAmount = orderItem.price * orderItem.quantity
        }
      } else {
        // 退整单
        refundAmount = order.pay_amount || order.total_amount
      }
      
      this.setData({
        order,
        orderItem,
        refundAmount: parseFloat(refundAmount).toFixed(2),
        loading: false
      })
    } catch (e) {
      console.error('加载订单信息失败:', e)
      this.setData({ loading: false })
      wx.showToast({ title: '加载失败', icon: 'none' })
    }
  },

  // 显示原因选择器
  showReasonPicker() {
    this.setData({ showReasonPicker: true })
  },

  // 关闭原因选择器
  closeReasonPicker() {
    this.setData({ showReasonPicker: false })
  },

  // 选择退款原因
  selectReason(e) {
    const { reason } = e.currentTarget.dataset
    this.setData({
      selectedReason: reason,
      showReasonPicker: false
    })
  },

  // 输入退款说明
  onDescriptionInput(e) {
    this.setData({ description: e.detail.value })
  },

  // 选择图片
  chooseImages() {
    const { images } = this.data
    const remaining = 9 - images.length
    
    if (remaining <= 0) {
      wx.showToast({ title: '最多上传9张图片', icon: 'none' })
      return
    }
    
    wx.chooseMedia({
      count: remaining,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        const newImages = res.tempFiles.map(f => ({
          path: f.tempFilePath,
          uploading: false,
          uploaded: false,
          url: ''
        }))
        this.setData({
          images: [...images, ...newImages]
        })
      }
    })
  },

  // 删除图片
  removeImage(e) {
    const { index } = e.currentTarget.dataset
    const { images } = this.data
    const newImages = [...images]
    newImages.splice(index, 1)
    this.setData({ images: newImages })
  },

  // 预览图片
  previewImage(e) {
    const { index } = e.currentTarget.dataset
    const { images } = this.data
    const urls = images.map(img => img.path || img.url)
    
    wx.previewImage({
      current: urls[index],
      urls
    })
  },

  // 上传图片
  async uploadImages() {
    const { images } = this.data
    const uploadedUrls = []
    
    for (let i = 0; i < images.length; i++) {
      const img = images[i]
      
      if (img.uploaded && img.url) {
        uploadedUrls.push(img.url)
        continue
      }
      
      try {
        // 更新上传状态
        this.setData({
          [`images[${i}].uploading`]: true
        })
        
        const res = await upload('/upload/image', img.path)
        const url = (res.data && res.data.url) || res.url
        
        this.setData({
          [`images[${i}].uploading`]: false,
          [`images[${i}].uploaded`]: true,
          [`images[${i}].url`]: url
        })
        
        uploadedUrls.push(url)
      } catch (e) {
        console.error('上传图片失败:', e)
        this.setData({
          [`images[${i}].uploading`]: false
        })
        throw new Error('图片上传失败')
      }
    }
    
    return uploadedUrls
  },

  // 提交退款申请
  async submitRefund() {
    const { 
      orderId, orderItemId, selectedReason, 
      description, images, refundAmount, submitting 
    } = this.data
    
    if (submitting) return
    
    // 验证
    if (!selectedReason) {
      wx.showToast({ title: '请选择退款原因', icon: 'none' })
      return
    }
    
    this.setData({ submitting: true })
    
    try {
      // 上传图片
      let uploadedImages = []
      if (images.length > 0) {
        uploadedImages = await this.uploadImages()
      }
      
      // 提交退款申请
      const refundData = {
        order_id: orderId,
        order_item_id: orderItemId || null,
        reason: selectedReason,
        description: description,
        images: uploadedImages,
        amount: parseFloat(refundAmount)
      }
      
      await orderService.applyRefund(refundData)
      
      wx.showToast({ title: '申请已提交', icon: 'success' })
      
      // 设置刷新标记
      wx.setStorageSync('order_detail_refresh', true)
      wx.setStorageSync('order_list_refresh', true)
      
      setTimeout(() => {
        wx.navigateBack()
      }, 1500)
      
    } catch (e) {
      console.error('提交退款申请失败:', e)
      wx.showToast({ title: e.message || '提交失败', icon: 'none' })
    } finally {
      this.setData({ submitting: false })
    }
  }
})
