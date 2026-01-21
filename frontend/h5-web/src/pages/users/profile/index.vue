<template>
  <view class="profile-page">
    <NavBar title="个人资料" />
    
    <!-- 头像设置 -->
    <view class="profile-section">
      <view class="profile-item" @click="chooseAvatar">
        <text class="label">头像</text>
        <view class="value avatar-wrapper">
          <image 
            :src="formData.avatar || '/static/default-avatar.png'" 
            class="avatar-preview" 
            mode="aspectFill"
          />
          <!-- #ifdef MP-WEIXIN -->
          <button 
            class="avatar-btn" 
            open-type="chooseAvatar" 
            @chooseavatar="onChooseAvatar"
          >
            <text class="arrow">›</text>
          </button>
          <!-- #endif -->
          <!-- #ifndef MP-WEIXIN -->
          <text class="arrow">›</text>
          <!-- #endif -->
        </view>
      </view>
      
      <!-- 昵称设置 -->
      <view class="profile-item">
        <text class="label">昵称</text>
        <view class="value nickname-wrapper">
          <!-- #ifdef MP-WEIXIN -->
          <input 
            class="nickname-input"
            type="nickname"
            v-model="formData.nickname"
            placeholder="请输入昵称"
            @blur="onNicknameBlur"
          />
          <!-- #endif -->
          <!-- #ifndef MP-WEIXIN -->
          <input 
            class="nickname-input"
            v-model="formData.nickname"
            placeholder="请输入昵称"
            maxlength="20"
          />
          <!-- #endif -->
        </view>
      </view>
      
      <!-- 性别设置 -->
      <view class="profile-item" @click="showGenderPicker = true">
        <text class="label">性别</text>
        <view class="value">
          <text class="value-text">{{ genderText }}</text>
          <text class="arrow">›</text>
        </view>
      </view>
      
      <!-- 手机号（只读） -->
      <view class="profile-item" v-if="userInfo?.phone">
        <text class="label">手机号</text>
        <view class="value">
          <text class="value-text readonly">{{ formatPhone(userInfo.phone) }}</text>
        </view>
      </view>
    </view>
    
    <!-- 保存按钮 -->
    <view class="save-section">
      <button 
        class="save-btn" 
        :class="{ disabled: !hasChanges || saving }"
        :disabled="!hasChanges || saving"
        @click="handleSave"
      >
        {{ saving ? '保存中...' : '保存' }}
      </button>
    </view>
    
    <!-- 性别选择器 -->
    <view class="picker-mask" v-if="showGenderPicker" @click="showGenderPicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-cancel" @click="showGenderPicker = false">取消</text>
          <text class="picker-title">选择性别</text>
          <text class="picker-confirm" @click="confirmGender">确定</text>
        </view>
        <view class="picker-options">
          <view 
            class="picker-option" 
            :class="{ active: tempGender === 0 }"
            @click="tempGender = 0"
          >
            <text>保密</text>
            <text class="check" v-if="tempGender === 0">✓</text>
          </view>
          <view 
            class="picker-option" 
            :class="{ active: tempGender === 1 }"
            @click="tempGender = 1"
          >
            <text>男</text>
            <text class="check" v-if="tempGender === 1">✓</text>
          </view>
          <view 
            class="picker-option" 
            :class="{ active: tempGender === 2 }"
            @click="tempGender = 2"
          >
            <text>女</text>
            <text class="check" v-if="tempGender === 2">✓</text>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useUserStore } from '../../../store/user'
import NavBar from '../../../components/common/NavBar.vue'
import { uploadImage } from '../../../utils/upload'

const userStore = useUserStore()
const userInfo = computed(() => userStore.userInfo)

// 表单数据
const formData = ref({
  nickname: '',
  avatar: '',
  gender: 0
})

// 原始数据（用于比较是否有变化）
const originalData = ref({
  nickname: '',
  avatar: '',
  gender: 0
})

// 状态
const saving = ref(false)
const showGenderPicker = ref(false)
const tempGender = ref(0)

// 性别文本
const genderText = computed(() => {
  const map: Record<number, string> = { 0: '保密', 1: '男', 2: '女' }
  return map[formData.value.gender] || '保密'
})

// 是否有变化
const hasChanges = computed(() => {
  return formData.value.nickname !== originalData.value.nickname ||
         formData.value.avatar !== originalData.value.avatar ||
         formData.value.gender !== originalData.value.gender
})

// 格式化手机号
const formatPhone = (phone: string) => {
  if (!phone || phone.length !== 11) return phone
  return phone.replace(/(\d{3})\d{4}(\d{4})/, '$1****$2')
}

// 初始化数据
const initData = () => {
  if (userInfo.value) {
    formData.value = {
      nickname: userInfo.value.nickname || '',
      avatar: userInfo.value.avatar || '',
      gender: (userInfo.value as any).gender || 0
    }
    originalData.value = { ...formData.value }
    tempGender.value = formData.value.gender
  }
}

// 选择头像（非微信小程序）
const chooseAvatar = () => {
  // #ifndef MP-WEIXIN
  uni.chooseImage({
    count: 1,
    sizeType: ['compressed'],
    sourceType: ['album', 'camera'],
    success: async (res) => {
      const tempFilePath = res.tempFilePaths[0]
      uni.showLoading({ title: '上传中...' })
      try {
        const result = await uploadImage({ filePath: tempFilePath })
        formData.value.avatar = result.url
        uni.hideLoading()
      } catch (error: any) {
        uni.hideLoading()
        uni.showToast({ title: error?.message || '上传失败', icon: 'none' })
      }
    }
  })
  // #endif
}

// 微信小程序选择头像回调
const onChooseAvatar = async (e: any) => {
  const tempFilePath = e.detail.avatarUrl
  if (!tempFilePath) return
  
  uni.showLoading({ title: '上传中...' })
  try {
    const result = await uploadImage({ filePath: tempFilePath })
    formData.value.avatar = result.url
    uni.hideLoading()
  } catch (error: any) {
    uni.hideLoading()
    uni.showToast({ title: error?.message || '上传失败', icon: 'none' })
  }
}

// 昵称输入完成（微信小程序会自动填充微信昵称）
const onNicknameBlur = (e: any) => {
  // 微信小程序 type="nickname" 会在用户同意后自动填充昵称
  if (e.detail?.value) {
    formData.value.nickname = e.detail.value
  }
}

// 确认性别选择
const confirmGender = () => {
  formData.value.gender = tempGender.value
  showGenderPicker.value = false
}

// 保存资料
const handleSave = async () => {
  if (!hasChanges.value || saving.value) return
  
  // 验证昵称
  const nickname = formData.value.nickname.trim()
  if (!nickname) {
    uni.showToast({ title: '请输入昵称', icon: 'none' })
    return
  }
  if (nickname.length > 20) {
    uni.showToast({ title: '昵称不能超过20个字符', icon: 'none' })
    return
  }
  
  saving.value = true
  try {
    // 构建更新数据
    const updateData: any = {}
    if (formData.value.nickname !== originalData.value.nickname) {
      updateData.nickname = nickname
    }
    if (formData.value.avatar !== originalData.value.avatar) {
      updateData.avatar = formData.value.avatar
    }
    if (formData.value.gender !== originalData.value.gender) {
      updateData.gender = formData.value.gender
    }
    
    await userStore.updateUserInfo(updateData)
    
    // 更新原始数据
    originalData.value = { ...formData.value }
    
    uni.showToast({ title: '保存成功', icon: 'success' })
    
    // 延迟返回
    setTimeout(() => {
      uni.navigateBack()
    }, 1500)
  } catch (error: any) {
    uni.showToast({ title: error?.message || '保存失败', icon: 'none' })
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  if (!userStore.isLoggedIn) {
    uni.navigateTo({ url: '/pages/login/index' })
    return
  }
  initData()
})
</script>

<style lang="scss" scoped>
.profile-page {
  min-height: 100vh;
  background: #f5f5f5;
}

.profile-section {
  background: #fff;
  margin-top: 20rpx;
}

.profile-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 32rpx;
  border-bottom: 1rpx solid #f5f5f5;
  
  &:last-child {
    border-bottom: none;
  }
}

.label {
  font-size: 30rpx;
  color: #333;
}

.value {
  display: flex;
  align-items: center;
}

.value-text {
  font-size: 28rpx;
  color: #666;
  
  &.readonly {
    color: #999;
  }
}

.arrow {
  font-size: 32rpx;
  color: #ccc;
  margin-left: 12rpx;
}

// 头像
.avatar-wrapper {
  position: relative;
}

.avatar-preview {
  width: 100rpx;
  height: 100rpx;
  border-radius: 50%;
  background: #f5f5f5;
}

.avatar-btn {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  opacity: 0;
  padding: 0;
  margin: 0;
  
  &::after {
    border: none;
  }
}

// 昵称
.nickname-wrapper {
  flex: 1;
  display: flex;
  justify-content: flex-end;
}

.nickname-input {
  text-align: right;
  font-size: 28rpx;
  color: #333;
  width: 300rpx;
}

// 保存按钮
.save-section {
  padding: 60rpx 32rpx;
}

.save-btn {
  background: linear-gradient(135deg, #FF6B35 0%, #FF8F5E 100%);
  color: #fff;
  height: 96rpx;
  border-radius: 48rpx;
  font-size: 34rpx;
  font-weight: 500;
  display: flex;
  align-items: center;
  justify-content: center;
  
  &.disabled {
    background: #ccc;
  }
  
  &::after {
    border: none;
  }
}

// 性别选择器
.picker-mask {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 999;
  display: flex;
  align-items: flex-end;
}

.picker-content {
  width: 100%;
  background: #fff;
  border-radius: 24rpx 24rpx 0 0;
  padding-bottom: env(safe-area-inset-bottom);
}

.picker-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 32rpx;
  border-bottom: 1rpx solid #f5f5f5;
}

.picker-cancel {
  font-size: 28rpx;
  color: #999;
}

.picker-title {
  font-size: 32rpx;
  color: #333;
  font-weight: 500;
}

.picker-confirm {
  font-size: 28rpx;
  color: #FF6B35;
}

.picker-options {
  padding: 20rpx 0;
}

.picker-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 32rpx;
  font-size: 30rpx;
  color: #333;
  
  &.active {
    color: #FF6B35;
    background: #fff5f0;
  }
}

.picker-option .check {
  color: #FF6B35;
  font-size: 36rpx;
}
</style>
