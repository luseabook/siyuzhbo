// packageUser/pages/promoter/share.js - 分享推广页面
// **Validates: Requirements 28.4, 28.5 (Feature switch page access control for distribution)**
const app = getApp()
const promoterService = require('../../../services/promoter')
const shareUtils = require('../../../utils/share')
const { guardPage } = require('../../../utils/featureGuard')

Page({
  data: {
    // 功能是否启用
    featureEnabled: true,

    // 直播功能是否启用（审核模式下隐藏直播相关入口）
    enableLive: false,

    // 加载状态
    loading: true,

    // 推广员信息
    promoterInfo: null,

    // 海报类型: default | product | live
    posterType: 'default',

    // 目标ID（商品ID或直播间ID）
    targetId: '',

    // 目标信息
    targetInfo: null,

    // 海报URL
    posterUrl: '',

    // 生成中
    generating: false,

    // 保存中
    saving: false,

    // 分享统计
    shareStats: null,

    // 海报类型选项（动态过滤，审核模式下不显示直播海报）
    posterTypes: [
      { key: 'default', name: '通用海报', icon: 'qr' },
      { key: 'product', name: '商品海报', icon: 'goods-collect-o' }
    ],
    // 完整的海报类型选项（包含直播）
    allPosterTypes: [
      { key: 'default', name: '通用海报', icon: 'qr' },
      { key: 'product', name: '商品海报', icon: 'goods-collect-o' },
      { key: 'live', name: '直播海报', icon: 'video-o' }
    ]
  },

  onLoad(options) {
    // 使用功能守卫检查页面访问权限
    if (!guardPage('/packageUser/pages/promoter/share')) {
      this.setData({ featureEnabled: false, loading: false })
      return
    }

    // 支持从外部指定海报类型和目标
    if (options.type) {
      this.setData({ posterType: options.type })
    }
    if (options.target_id) {
      this.setData({ targetId: options.target_id })
    }

    this.loadData()
  },

  onShow() {
    // 刷新分享统计
    this.loadShareStats()
    // 更新功能开关状态
    this.updateFeatureSwitchState()
  },

  // 加载数据
  async loadData() {
    this.setData({ loading: true })

    try {
      const info = await promoterService.getPromoterInfo()
      this.setData({ promoterInfo: info })

      // 保存推广员ID到全局
      if (info && info.id) {
        app.globalData.promoterId = info.id
      }

      // 加载分享统计
      await this.loadShareStats()

      // 如果有目标ID，生成对应海报
      if (this.data.targetId) {
        await this.generatePoster()
      }
    } catch (e) {
      console.error('加载数据失败:', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  },

  // 加载分享统计
  async loadShareStats() {
    try {
      const stats = await promoterService.getShareStats()
      this.setData({ shareStats: stats })
    } catch (e) {
      console.error('加载分享统计失败:', e)
    }
  },

  // 更新功能开关状态
  updateFeatureSwitchState() {
    const { featureSwitchStore } = require('../../../store/featureSwitch')
    const enableLive = featureSwitchStore.enableLive

    // 根据直播功能开关动态更新海报类型选项
    const posterTypes = enableLive
      ? this.data.allPosterTypes
      : this.data.allPosterTypes.filter(t => t.key !== 'live')

    // 如果当前选中的是直播海报但直播功能已关闭，则重置为默认
    const posterType = (!enableLive && this.data.posterType === 'live')
      ? 'default'
      : this.data.posterType

    this.setData({ enableLive, posterTypes, posterType })
  },

  // 切换海报类型
  onTypeChange(e) {
    const { key } = e.currentTarget.dataset
    if (key === this.data.posterType) return

    this.setData({
      posterType: key,
      posterUrl: '',
      targetId: '',
      targetInfo: null
    })
  },

  // 选择商品
  async onSelectProduct() {
    // 跳转到商品选择页面
    wx.navigateTo({
      url: '/packageGoods/pages/list/index?mode=select',
      events: {
        selectProduct: (product) => {
          this.setData({
            targetId: product.id,
            targetInfo: product
          })
          this.generatePoster()
        }
      }
    })
  },

  // 选择直播间
  async onSelectLive() {
    // 跳转到直播间选择页面
    wx.navigateTo({
      url: '/packageLive/pages/list/index?mode=select',
      events: {
        selectRoom: (room) => {
          this.setData({
            targetId: room.id,
            targetInfo: room
          })
          this.generatePoster()
        }
      }
    })
  },

  // 生成海报
  async generatePoster() {
    const { posterType, targetId, generating } = this.data

    if (generating) return

    // 商品和直播海报需要目标ID
    if ((posterType === 'product' || posterType === 'live') && !targetId) {
      return
    }

    this.setData({ generating: true })
    wx.showLoading({ title: '生成中...' })

    try {
      const params = { type: posterType }
      if (targetId) {
        params.target_id = targetId
      }

      const result = await promoterService.generatePoster(params)

      if (result.url) {
        this.setData({ posterUrl: result.url })
      }
    } catch (e) {
      console.error('生成海报失败:', e)
      wx.showToast({ title: '生成海报失败', icon: 'none' })
    } finally {
      wx.hideLoading()
      this.setData({ generating: false })
    }
  },

  // 预览海报
  onPreviewPoster() {
    const { posterUrl } = this.data
    if (!posterUrl) return

    wx.previewImage({
      urls: [posterUrl],
      current: posterUrl
    })
  },

  // 保存海报到相册
  async onSavePoster() {
    const { posterUrl, saving } = this.data

    if (!posterUrl || saving) return

    // 检查权限
    try {
      const setting = await wx.getSetting()
      if (!setting.authSetting['scope.writePhotosAlbum']) {
        const authResult = await wx.authorize({ scope: 'scope.writePhotosAlbum' })
      }
    } catch (e) {
      // 用户拒绝授权
      wx.showModal({
        title: '提示',
        content: '需要您授权保存图片到相册',
        confirmText: '去设置',
        success: (res) => {
          if (res.confirm) {
            wx.openSetting()
          }
        }
      })
      return
    }

    this.setData({ saving: true })
    wx.showLoading({ title: '保存中...' })

    try {
      // 下载图片
      const downloadResult = await wx.downloadFile({ url: posterUrl })

      if (downloadResult.statusCode === 200) {
        // 保存到相册
        await wx.saveImageToPhotosAlbum({
          filePath: downloadResult.tempFilePath
        })

        wx.showToast({ title: '已保存到相册', icon: 'success' })

        // 记录分享
        shareUtils.recordShare(this.data.posterType, this.data.targetId || 'poster', 'qrcode')
      } else {
        throw new Error('下载失败')
      }
    } catch (e) {
      console.error('保存海报失败:', e)
      if (e.errMsg && e.errMsg.includes('auth deny')) {
        wx.showModal({
          title: '提示',
          content: '需要您授权保存图片到相册',
          confirmText: '去设置',
          success: (res) => {
            if (res.confirm) {
              wx.openSetting()
            }
          }
        })
      } else {
        wx.showToast({ title: '保存失败', icon: 'none' })
      }
    } finally {
      wx.hideLoading()
      this.setData({ saving: false })
    }
  },

  // 复制邀请码
  copyInviteCode() {
    const { promoterInfo } = this.data
    if (!promoterInfo || !promoterInfo.invite_code) return

    wx.setClipboardData({
      data: promoterInfo.invite_code,
      success: () => {
        wx.showToast({ title: '已复制邀请码', icon: 'success' })
      }
    })
  },

  // 复制分享链接
  copyShareLink() {
    const { posterType, targetId, promoterInfo } = this.data

    if (!promoterInfo) return

    let path = '/pages/index/index'
    if (posterType === 'product' && targetId) {
      path = `/packageGoods/pages/detail/index?id=${targetId}`
    } else if (posterType === 'live' && targetId) {
      path = `/packageLive/pages/room/index?id=${targetId}`
    }

    const { path: fullPath } = shareUtils.getShareParams(path)

    // 小程序链接格式
    const link = `小程序链接：${fullPath}`

    wx.setClipboardData({
      data: link,
      success: () => {
        wx.showToast({ title: '已复制链接', icon: 'success' })
      }
    })
  },

  // 分享给好友
  onShareAppMessage() {
    const { posterType, targetId, targetInfo, promoterInfo } = this.data

    let title = '加入我们，一起赚钱'
    let path = '/pages/index/index'
    let imageUrl = ''

    if (posterType === 'product' && targetInfo) {
      title = targetInfo.name
      path = `/packageGoods/pages/detail/index?id=${targetId}`
      imageUrl = targetInfo.image
    } else if (posterType === 'live' && targetInfo) {
      title = `${targetInfo.anchor_name}正在直播：${targetInfo.name}`
      path = `/packageLive/pages/room/index?id=${targetId}`
      imageUrl = targetInfo.cover
    }

    const { path: fullPath } = shareUtils.getShareParams(path)

    // 记录分享
    shareUtils.recordShare(posterType, targetId || 'share', 'friend')

    return {
      title,
      path: fullPath,
      imageUrl
    }
  },

  // 分享到朋友圈
  onShareTimeline() {
    const { posterType, targetId, targetInfo } = this.data

    let title = '加入我们，一起赚钱'
    let path = '/pages/index/index'

    if (posterType === 'product' && targetInfo) {
      title = targetInfo.name
      path = `/packageGoods/pages/detail/index?id=${targetId}`
    } else if (posterType === 'live' && targetInfo) {
      title = `${targetInfo.anchor_name}正在直播：${targetInfo.name}`
      path = `/packageLive/pages/room/index?id=${targetId}`
    }

    const { query } = shareUtils.getShareParams(path)

    // 记录分享
    shareUtils.recordShare(posterType, targetId || 'share', 'timeline')

    return {
      title,
      query
    }
  }
})
