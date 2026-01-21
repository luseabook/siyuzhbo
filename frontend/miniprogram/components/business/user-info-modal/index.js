// components/business/user-info-modal/index.js
const userService = require('../../../services/user')
const authService = require('../../../services/auth')
const { userStore } = require('../../../store/user')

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
    }
  },

  data: {
    nickname: '',
    avatar: '',
    phone: '',
    saving: false,
    tempAvatarFile: '' // 临时头像文件路径
  },

  methods: {
    // 初始化表单数据
    initFormData(userInfo) {
      const nickname = this.isDefaultNickname(userInfo.nickname) ? '' : userInfo.nickname
      this.setData({
        nickname: nickname || '',
        avatar: userInfo.avatar || '',
        phone: userInfo.phone || ''
      })
    },

    // 判断是否是默认昵称
    isDefaultNickname(nickname) {
      if (!nickname) return true
      return nickname === 'WechatUser' || nickname.startsWith('微信用户')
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

    // 昵称输入
    onNicknameInput(e) {
      this.setData({ nickname: e.detail.value })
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

        wx.showToast({ title: '绑定成功', icon: 'success' })
      } catch (err) {
        console.error('绑定手机号失败:', err)
        wx.showToast({ title: err.message || '绑定失败', icon: 'none' })
      } finally {
        wx.hideLoading()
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

      // 验证
      if (!nickname && !avatar && !tempAvatarFile) {
        wx.showToast({ title: '请至少填写一项信息', icon: 'none' })
        return
      }

      this.setData({ saving: true })

      try {
        let avatarUrl = avatar

        // 如果有新选择的头像，先上传
        if (tempAvatarFile && tempAvatarFile !== avatar) {
          wx.showLoading({ title: '上传头像...' })
          const uploadRes = await userService.uploadAvatar(tempAvatarFile)
          avatarUrl = uploadRes.url
          wx.hideLoading()
        }

        // 更新用户信息
        const updateData = {}
        if (nickname) updateData.nickname = nickname
        if (avatarUrl) updateData.avatar = avatarUrl

        if (Object.keys(updateData).length > 0) {
          wx.showLoading({ title: '保存中...' })
          const result = await userService.updateUserInfo(updateData)
          
          // 更新本地用户信息
          const userInfo = wx.getStorageSync('userInfo')
          if (userInfo) {
            if (result.nickname) userInfo.nickname = result.nickname
            if (result.avatar) userInfo.avatar = result.avatar
            wx.setStorageSync('userInfo', userInfo)
            userStore.setUserInfo(userInfo)
            
            // 更新 app.globalData
            const app = getApp()
            if (app && app.globalData) {
              app.globalData.userInfo = userInfo
            }
          }
        }

        wx.showToast({ title: '保存成功', icon: 'success' })
        
        // 触发完成事件
        this.triggerEvent('complete', {
          nickname: nickname || this.data.nickname,
          avatar: avatarUrl || this.data.avatar,
          phone: this.data.phone
        })
        
        setTimeout(() => {
          this.triggerEvent('close')
        }, 1500)

      } catch (err) {
        console.error('保存用户信息失败:', err)
        wx.showToast({ title: err.message || '保存失败', icon: 'none' })
      } finally {
        this.setData({ saving: false })
        wx.hideLoading()
      }
    }
  }
})
