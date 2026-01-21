// packageUser/pages/profile/index.js - 个人资料编辑页面
const app = getApp()
const userService = require('../../../services/user')

Page({
  data: {
    // 用户信息
    userInfo: null,
    loading: true,
    saving: false,
    
    // 表单数据
    avatar: '',
    nickname: '',
    gender: 0,
    phone: '',
    
    // 性别选项
    genderOptions: ['保密', '男', '女'],
    genderIndex: 0,
    
    // 是否有修改
    hasChanges: false
  },

  onLoad() {
    this.loadUserInfo()
  },

  // 加载用户信息
  async loadUserInfo() {
    this.setData({ loading: true })
    
    try {
      const userInfo = await userService.getUserInfo()
      
      this.setData({
        userInfo,
        avatar: userInfo.avatar || '',
        nickname: userInfo.nickname || '',
        gender: userInfo.gender || 0,
        genderIndex: userInfo.gender || 0,
        phone: userInfo.phone || '',
        loading: false
      })
    } catch (e) {
      console.error('获取用户信息失败:', e)
      wx.showToast({ title: '获取用户信息失败', icon: 'none' })
      this.setData({ loading: false })
    }
  },

  // 选择头像 - 使用微信头像选择API
  onChooseAvatar(e) {
    const { avatarUrl } = e.detail
    
    if (!avatarUrl) {
      return
    }
    
    // 上传头像到服务器
    this.uploadAvatar(avatarUrl)
  },

  // 上传头像
  async uploadAvatar(tempFilePath) {
    wx.showLoading({ title: '上传中...', mask: true })
    
    try {
      const res = await userService.uploadAvatar(tempFilePath)
      
      const avatarUrl = res.url || (res.data && res.data.url)
      
      if (avatarUrl) {
        this.setData({
          avatar: avatarUrl,
          hasChanges: true
        })
        wx.showToast({ title: '头像上传成功', icon: 'success' })
      } else {
        throw new Error('上传返回数据异常')
      }
    } catch (e) {
      console.error('上传头像失败:', e)
      wx.showToast({ title: '上传头像失败', icon: 'none' })
    } finally {
      wx.hideLoading()
    }
  },

  // 选择图片作为头像（备用方案）
  chooseImageAsAvatar() {
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      sizeType: ['compressed'],
      success: (res) => {
        const tempFilePath = res.tempFiles[0].tempFilePath
        this.uploadAvatar(tempFilePath)
      },
      fail: (err) => {
        if (err.errMsg && !err.errMsg.includes('cancel')) {
          wx.showToast({ title: '选择图片失败', icon: 'none' })
        }
      }
    })
  },

  // 昵称输入 - 使用微信昵称填充
  onNicknameInput(e) {
    const nickname = e.detail.value || ''
    
    this.setData({
      nickname,
      hasChanges: nickname !== (this.data.userInfo && this.data.userInfo.nickname)
    })
  },

  // 昵称输入完成
  onNicknameBlur(e) {
    const nickname = (e.detail.value || '').trim()
    
    this.setData({
      nickname,
      hasChanges: nickname !== (this.data.userInfo && this.data.userInfo.nickname)
    })
  },

  // 性别选择
  onGenderChange(e) {
    const genderIndex = parseInt(e.detail.value, 10)
    
    this.setData({
      genderIndex,
      gender: genderIndex,
      hasChanges: genderIndex !== (this.data.userInfo && this.data.userInfo.gender)
    })
  },

  // 检查是否有修改
  checkChanges() {
    const { userInfo, avatar, nickname, gender } = this.data
    
    if (!userInfo) return false
    
    return (
      avatar !== userInfo.avatar ||
      nickname !== userInfo.nickname ||
      gender !== userInfo.gender
    )
  },

  // 验证表单
  validateForm() {
    const { nickname } = this.data
    
    if (!nickname || !nickname.trim()) {
      wx.showToast({ title: '请输入昵称', icon: 'none' })
      return false
    }
    
    if (nickname.trim().length > 20) {
      wx.showToast({ title: '昵称不能超过20个字符', icon: 'none' })
      return false
    }
    
    return true
  },

  // 保存资料
  async saveProfile() {
    if (!this.validateForm()) {
      return
    }
    
    const { avatar, nickname, gender, saving } = this.data
    
    if (saving) {
      return
    }
    
    this.setData({ saving: true })
    
    try {
      const updateData = {
        avatar: avatar,
        nickname: nickname.trim(),
        gender: gender
      }
      
      const updatedInfo = await userService.updateUserInfo(updateData)
      
      // 更新全局用户信息
      const newUserInfo = {
        ...app.globalData.userInfo,
        ...updateData
      }
      app.globalData.userInfo = newUserInfo
      wx.setStorageSync('userInfo', newUserInfo)
      
      this.setData({
        userInfo: newUserInfo,
        hasChanges: false
      })
      
      wx.showToast({ 
        title: '保存成功', 
        icon: 'success',
        success: () => {
          setTimeout(() => {
            wx.navigateBack()
          }, 1500)
        }
      })
    } catch (e) {
      console.error('保存资料失败:', e)
      wx.showToast({ title: e.message || '保存失败', icon: 'none' })
    } finally {
      this.setData({ saving: false })
    }
  },

  // 页面卸载前检查
  onUnload() {
    // 如果有未保存的修改，可以提示用户
    // 但微信小程序不支持阻止页面返回，所以这里只做记录
    if (this.data.hasChanges) {
      console.log('用户离开页面时有未保存的修改')
    }
  }
})
