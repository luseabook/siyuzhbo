// pages/login/index.js - 登录页面
const app = getApp()
const authService = require('../../services/auth')
const userService = require('../../services/user')
const { userStore } = require('../../store/user')
const { shopStore } = require('../../store/shop')

Page({
  data: {
    loading: false,
    loginType: '', // 'wechat' | 'phone'
    agreed: false, // 是否同意协议
    showAgreementTip: false,
    // 店铺信息
    shopName: '我的店铺',
    shopLogo: '/assets/images/logo.png',
    shopSlogan: '精选好物 品质购物',
    // 用户信息补全弹窗
    showUserInfoModal: false,
    pendingUserInfo: null,
    pendingWechatProfile: null,
    allowSkip: false
  },

  onLoad(options) {
    // 加载店铺配置
    this.loadShopConfig()
    
    // 如果已登录，直接返回
    if (authService.isLoggedIn() && authService.isTokenValid()) {
      this.handleLoginSuccess()
      return
    }
    
    // 处理分享参数
    if (options.spread_id) {
      wx.setStorageSync('pending_spread_id', options.spread_id)
    }
  },

  onShow() {
    // 页面显示时检查登录状态
    if (authService.isLoggedIn() && authService.isTokenValid()) {
      this.handleLoginSuccess()
    }
  },

  /**
   * 加载店铺配置
   */
  async loadShopConfig() {
    try {
      // 如果store已加载，直接使用
      if (shopStore.loaded && shopStore.config) {
        this.updateShopInfo(shopStore.config)
        return
      }
      
      // 加载店铺配置
      await shopStore.load()
      if (shopStore.config) {
        this.updateShopInfo(shopStore.config)
      }
    } catch (e) {
      console.error('加载店铺配置失败:', e)
    }
  },

  /**
   * 更新店铺信息到页面
   */
  updateShopInfo(config) {
    this.setData({
      shopName: config.shop_name || '我的店铺',
      shopLogo: config.shop_logo || '/assets/images/logo.png',
      shopSlogan: config.shop_slogan || '精选好物 品质购物'
    })
  },

  /**
   * 切换协议同意状态
   */
  toggleAgreement() {
    this.setData({ 
      agreed: !this.data.agreed,
      showAgreementTip: false
    })
  },

  /**
   * 检查是否同意协议
   * @returns {boolean}
   */
  checkAgreement() {
    if (!this.data.agreed) {
      this.setData({ showAgreementTip: true })
      wx.showToast({ 
        title: '请先阅读并同意用户协议和隐私政策', 
        icon: 'none',
        duration: 2000
      })
      return false
    }
    return true
  },

  /**
   * 微信授权登录
   */
  async wxLogin() {
    if (!this.checkAgreement()) return
    if (this.data.loading) return

    const wechatProfile = await this.tryGetWechatProfileForPrefill()
    
    this.setData({ loading: true, loginType: 'wechat' })

    try {
      // 调用微信登录
      const { token, user } = await authService.wxLogin()
      
      // 保存登录状态
      this.saveLoginState(token, user)
      
      wx.showToast({ title: '登录成功', icon: 'success' })
      
      // 检查是否需要补全信息
      setTimeout(() => {
        this.setData({ pendingWechatProfile: wechatProfile })
        this.checkAndShowUserInfoModal(user)
      }, 1500)
      
    } catch (e) {
      console.error('微信登录失败:', e)
      this.handleLoginError(e)
    } finally {
      this.setData({ loading: false, loginType: '' })
    }
  },

  /**
   * 获取手机号登录
   * @param {object} e - 事件对象
   */
  async getPhoneNumber(e) {
    // 用户拒绝授权
    if (e.detail.errMsg !== 'getPhoneNumber:ok') {
      if (e.detail.errMsg.includes('deny') || e.detail.errMsg.includes('cancel')) {
        wx.showToast({ title: '已取消授权', icon: 'none' })
      } else {
        wx.showToast({ title: '获取手机号失败', icon: 'none' })
      }
      return
    }

    if (!this.checkAgreement()) return
    if (this.data.loading) return

    const wechatProfile = await this.tryGetWechatProfileForPrefill()
    
    this.setData({ loading: true, loginType: 'phone' })

    try {
      // 构建手机号数据
      const phoneData = {}
      
      // 新版API返回code
      if (e.detail.code) {
        phoneData.code = e.detail.code
      }
      // 旧版API返回加密数据
      if (e.detail.encryptedData && e.detail.iv) {
        phoneData.encryptedData = e.detail.encryptedData
        phoneData.iv = e.detail.iv
      }
      
      // 调用手机号登录
      const { token, user } = await authService.wxPhoneLogin(phoneData)
      
      // 保存登录状态
      this.saveLoginState(token, user)
      
      wx.showToast({ title: '登录成功', icon: 'success' })
      
      // 检查是否需要补全信息
      setTimeout(() => {
        this.setData({ pendingWechatProfile: wechatProfile })
        this.checkAndShowUserInfoModal(user)
      }, 1500)
      
    } catch (e) {
      console.error('手机号登录失败:', e)
      this.handleLoginError(e)
    } finally {
      this.setData({ loading: false, loginType: '' })
    }
  },

  /**
   * 保存登录状态
   * @param {string} token 
   * @param {object} user 
   */
  saveLoginState(token, user) {
    // 保存到auth服务
    authService.saveLoginState(token, user)
    
    // 更新app全局状态
    app.setLoginState(token, user)
    
    // 更新MobX store
    userStore.setToken(token)
    userStore.setUserInfo(user)
  },

  /**
   * 处理登录成功后的跳转
   */
  handleLoginSuccess() {
    // 检查是否有重定向URL
    const redirectUrl = authService.getLoginRedirect()
    
    if (redirectUrl) {
      // 判断是否是tabBar页面
      const tabBarPages = [
        '/pages/index/index',
        '/pages/category/index',
        '/pages/cart/index',
        '/pages/user/index'
      ]
      
      const isTabBar = tabBarPages.some(page => redirectUrl.startsWith(page))
      
      if (isTabBar) {
        wx.switchTab({ url: redirectUrl.split('?')[0] })
      } else {
        wx.redirectTo({ 
          url: redirectUrl,
          fail: () => {
            wx.switchTab({ url: '/pages/index/index' })
          }
        })
      }
    } else {
      // 默认返回上一页或首页
      const pages = getCurrentPages()
      if (pages.length > 1) {
        wx.navigateBack()
      } else {
        wx.switchTab({ url: '/pages/index/index' })
      }
    }
  },

  /**
   * 处理登录错误
   * @param {Error} error 
   */
  handleLoginError(error) {
    let message = '登录失败，请重试'
    
    if (error.message) {
      if (error.message.includes('网络')) {
        message = '网络连接失败，请检查网络'
      } else if (error.message.includes('code')) {
        message = '微信授权失败，请重试'
      } else if (error.message.includes('手机号')) {
        message = '获取手机号失败，请重试'
      } else {
        message = error.message
      }
    }
    
    wx.showToast({ title: message, icon: 'none', duration: 2500 })
  },

  /**
   * 跳转用户协议
   */
  goToAgreement() {
    wx.navigateTo({ url: '/packageUser/pages/help/index?type=agreement' })
  },

  /**
   * 跳转隐私政策
   */
  goToPrivacy() {
    wx.navigateTo({ url: '/packageUser/pages/help/index?type=privacy' })
  },

  /**
   * 检查并显示用户信息补全弹窗
   * @param {object} user - 用户信息
   */
  async checkAndShowUserInfoModal(user) {
    const mergedUser = this.mergePendingWechatProfile(user)

    if (authService.shouldShowUserInfoModal(mergedUser)) {
      this.setData({
        showUserInfoModal: true,
        pendingUserInfo: mergedUser
      })
    } else {
      const resolvedUser = await this.persistAutoFilledUserInfo(user, mergedUser)
      this.syncResolvedUserInfo(resolvedUser)
      this.handleLoginSuccess()
    }
  },

  isDefaultNickname(nickname) {
    if (!nickname) return true
    return nickname === 'WechatUser' || nickname === '微信用户' || nickname.startsWith('微信用户')
  },

  mergePendingWechatProfile(user) {
    const profile = this.data.pendingWechatProfile
    if (!user || !profile) return user

    const nextNickname = (!this.isDefaultNickname(user.nickname) || this.isDefaultNickname(profile.nickname))
      ? user.nickname
      : profile.nickname

    return {
      ...user,
      nickname: nextNickname,
      avatar: !user.avatar && profile.avatar ? profile.avatar : user.avatar
    }
  },

  async persistAutoFilledUserInfo(originalUser, mergedUser) {
    if (!originalUser || !mergedUser) return mergedUser || originalUser

    const updateData = {}
    if (mergedUser.nickname && mergedUser.nickname !== originalUser.nickname) {
      updateData.nickname = mergedUser.nickname
    }
    if (mergedUser.avatar && mergedUser.avatar !== originalUser.avatar) {
      updateData.avatar = mergedUser.avatar
    }

    if (Object.keys(updateData).length === 0) {
      return mergedUser
    }

    try {
      const savedUser = await userService.updateUserInfo(updateData)
      return {
        ...mergedUser,
        ...(savedUser || {})
      }
    } catch (err) {
      console.error('自动补全微信资料失败:', err)
      return mergedUser
    }
  },

  syncResolvedUserInfo(user) {
    if (!user) return

    const currentUser = wx.getStorageSync('userInfo') || {}
    const mergedUser = {
      ...currentUser,
      ...user
    }

    wx.setStorageSync('userInfo', mergedUser)
    userStore.setUserInfo(mergedUser)

    if (app && app.globalData) {
      app.globalData.userInfo = mergedUser
    }
  },

  async tryGetWechatProfileForPrefill() {
    if (typeof wx.getUserProfile !== 'function') {
      return null
    }

    return new Promise((resolve) => {
      wx.getUserProfile({
        desc: '用于完善个人资料',
        success: (res) => {
          const profile = res.userInfo || {}
          const nextProfile = {
            nickname: this.isDefaultNickname(profile.nickName) ? '' : (profile.nickName || ''),
            avatar: profile.avatarUrl || ''
          }

          this.setData({ pendingWechatProfile: nextProfile })
          resolve(nextProfile)
        },
        fail: () => {
          resolve(null)
        }
      })
    })
  },

  /**
   * 关闭用户信息弹窗
   */
  onUserInfoModalClose() {
    this.setData({ showUserInfoModal: false })
    this.handleLoginSuccess()
  },

  /**
   * 用户信息补全完成
   */
  onUserInfoComplete(e) {
    console.log('用户信息补全完成:', e.detail)
  },

  /**
   * 跳过登录（游客模式）
   */
  skipLogin() {
    if (!this.data.allowSkip) {
      wx.showToast({ title: '请先登录', icon: 'none' })
      return
    }

    const pages = getCurrentPages()
    if (pages.length > 1) {
      wx.navigateBack()
    } else {
      wx.switchTab({ url: '/pages/index/index' })
    }
  }
})
