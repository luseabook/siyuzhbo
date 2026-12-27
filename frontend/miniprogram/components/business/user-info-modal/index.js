// components/business/user-info-modal/index.js
const userService = require('../../../services/user')
const authService = require('../../../services/auth')
const { userStore } = require('../../../store/user')

function isLocalTempPath(url) {
  if (!url || typeof url !== 'string') return false
  return /^(wxfile:\/\/|http:\/\/tmp\/|https?:\/\/tmp\/|blob:)/i.test(url.trim())
}

Component({
  properties: {
    // 是否显示
    visible: {
      type: Boolean,
      value: false
    },
    // 用户信息
    userInfo: {
      type: Object,
      value: null,
      observer(newVal) {
        if (newVal) {
          this.initFormData(newVal)
        }
      }
    },
    title: {
      type: String,
      value: '完善个人信息'
    },
    subtitle: {
      type: String,
      value: '完善信息享受更好的服务'
    },
    showPhone: {
      type: Boolean,
      value: true
    },
    requireNickname: {
      type: Boolean,
      value: false
    },
    saveText: {
      type: String,
      value: '保存'
    },
    skipText: {
      type: String,
      value: '跳过'
    },
    zIndex: {
      type: Number,
      value: 100
    }
  },

  data: {
    nickname: '',
    avatar: '',
    remoteAvatar: '',
    phone: '',
    saving: false,
    tempAvatarFile: '' // 临时头像文件路径
  },

  methods: {
    isLocalTempPath,

    isDefaultNickname(nickname) {
      const trimmed = typeof nickname === 'string' ? nickname.trim() : ''
      if (!trimmed) return true
      return (
        trimmed === 'WechatUser' ||
        trimmed === '用户' ||
        trimmed.startsWith('微信用户') ||
        /^User\d{4}$/.test(trimmed)
      )
    },

    // 初始化表单数据
    initFormData(userInfo) {
      const nickname = this.isDefaultNickname(userInfo.nickname) ? '' : userInfo.nickname
      const remoteAvatar = !isLocalTempPath(userInfo.avatar) ? (userInfo.avatar || '') : ''
      this.setData({
        nickname: nickname || '',
        avatar: userInfo.avatar || '',
        remoteAvatar,
        phone: userInfo.phone || ''
      })
    },

    // 选择头像
    onChooseAvatar(e) {
      const { avatarUrl } = e.detail
      if (avatarUrl) {
        this.setData({ 
          avatar: avatarUrl,
          tempAvatarFile: avatarUrl
        })
      }
    },

    // 昵称失焦（微信会自动填充昵称）
    onNicknameBlur(e) {
      if (e.detail.value) {
        this.setData({ nickname: e.detail.value })
      }
    },

    // 获取手机号
    async onGetPhoneNumber(e) {
      if (e.detail.errMsg !== 'getPhoneNumber:ok') {
        if (e.detail.errMsg.includes('deny') || e.detail.errMsg.includes('cancel')) {
          wx.showToast({ title: '已取消授权', icon: 'none' })
        }
        return
      }

      wx.showLoading({ title: '获取中...' })

      try {
        // 调用绑定手机号接口
        const phoneData = {}
        if (e.detail.code) {
          phoneData.code = e.detail.code
        } else if (e.detail.encryptedData && e.detail.iv) {
          phoneData.encryptedData = e.detail.encryptedData
          phoneData.iv = e.detail.iv
        }

        const result = await authService.bindPhone(phoneData)
        
        this.setData({ phone: result.phone })
        
        // 更新本地用户信息
        const userInfo = wx.getStorageSync('userInfo')
        if (userInfo) {
          userInfo.phone = result.phone
          wx.setStorageSync('userInfo', userInfo)
          userStore.setUserInfo(userInfo)
        }

        wx.hideLoading()
        wx.showToast({ title: '绑定成功', icon: 'success' })
      } catch (err) {
        wx.hideLoading()
        console.error('绑定手机号失败:', err)
        wx.showToast({ title: err.message || '绑定失败', icon: 'none' })
      }
    },

    // 跳过
    onSkip() {
      // 记录已跳过，24小时内不再提示
      wx.setStorageSync('user_info_modal_skip_time', Date.now())
      this.triggerEvent('skip')
      this.triggerEvent('close')
    },

    // 关闭
    onClose() {
      this.triggerEvent('close')
    },

    // 保存
    async onSave() {
      const { nickname, avatar, tempAvatarFile, saving } = this.data
      
      if (saving) return

      const trimmedNickname = typeof nickname === 'string' ? nickname.trim() : ''
      const requireNickname = Boolean(this.properties && this.properties.requireNickname)

      if (requireNickname && !trimmedNickname) {
        wx.showToast({ title: '请输入昵称', icon: 'none' })
        return
      }

      // 验证
      if (!trimmedNickname && !avatar && !tempAvatarFile) {
        wx.showToast({ title: '请至少填写一项信息', icon: 'none' })
        return
      }

      this.setData({ saving: true })

      try {
        const fallbackRemoteAvatar = this.data.remoteAvatar || (!isLocalTempPath(avatar) ? avatar : '')
        let avatarUrl = !isLocalTempPath(avatar) ? avatar : fallbackRemoteAvatar
        let avatarUploadFailed = false

        // 微信 chooseAvatar 返回的是本地临时路径，保存前必须先上传成服务端 URL。
        if (tempAvatarFile) {
          wx.showLoading({ title: '上传头像...' })
          try {
            const uploadRes = await userService.uploadAvatar(tempAvatarFile)
            wx.hideLoading()
            if (!uploadRes || !uploadRes.url) {
              throw new Error('头像上传失败')
            }
            avatarUrl = uploadRes.url
          } catch (uploadErr) {
            wx.hideLoading()
            console.error('上传头像失败:', uploadErr)
            avatarUploadFailed = true
          }
        }

        if (avatarUploadFailed && !trimmedNickname) {
          this.setData({
            saving: false,
            avatar: fallbackRemoteAvatar,
            tempAvatarFile: ''
          })
          wx.showToast({ title: '头像上传失败，请稍后重试', icon: 'none' })
          return
        }

        // 更新用户信息（头像上传失败时仍允许保存昵称，避免连带丢失）
        const updateData = {}
        if (trimmedNickname) updateData.nickname = trimmedNickname
        if (avatarUrl && !avatarUploadFailed) updateData.avatar = avatarUrl

        let savedNickname = trimmedNickname || this.data.nickname
        let savedAvatar = !isLocalTempPath(avatarUrl) ? (avatarUrl || '') : ''

        if (Object.keys(updateData).length > 0) {
          wx.showLoading({ title: '保存中...' })
          const result = await userService.updateUserInfo(updateData)
          wx.hideLoading()
          if (result && result.nickname) savedNickname = result.nickname
          if (result && result.avatar && !isLocalTempPath(result.avatar)) {
            savedAvatar = result.avatar
          }
          
          // 更新本地用户信息
          const userInfo = wx.getStorageSync('userInfo')
          if (userInfo) {
            if (result && result.nickname) userInfo.nickname = result.nickname
            else if (trimmedNickname) userInfo.nickname = trimmedNickname
            if (result && result.avatar && !isLocalTempPath(result.avatar)) {
              userInfo.avatar = result.avatar
            } else if (avatarUrl && !avatarUploadFailed && !isLocalTempPath(avatarUrl)) {
              userInfo.avatar = avatarUrl
            }
            wx.setStorageSync('userInfo', userInfo)
            userStore.setUserInfo(userInfo)
            
            // 更新 app.globalData
            const app = typeof getApp === 'function' ? getApp() : null
            if (app && app.globalData) {
              app.globalData.userInfo = userInfo
            }
          }
        }

        const nextAvatar = savedAvatar || fallbackRemoteAvatar
        this.setData({
          saving: false,
          avatar: nextAvatar,
          remoteAvatar: nextAvatar,
          tempAvatarFile: ''
        })

        if (avatarUploadFailed) {
          wx.showToast({ title: '昵称已保存，头像上传失败', icon: 'none' })
        } else {
          wx.showToast({ title: '保存成功', icon: 'success' })
        }
        
        // 触发完成事件
        this.triggerEvent('complete', {
          nickname: savedNickname,
          avatar: savedAvatar,
          phone: this.data.phone
        })
        
        setTimeout(() => {
          this.triggerEvent('close')
        }, 1500)

      } catch (err) {
        wx.hideLoading()
        this.setData({ saving: false })
        console.error('保存用户信息失败:', err)
        wx.showToast({ title: err.message || '保存失败', icon: 'none' })
      }
    }
  }
})
