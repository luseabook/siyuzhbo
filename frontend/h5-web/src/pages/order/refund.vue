<template>
  <view class="refund-apply">
    <!-- 商品信息 -->
    <view class="goods-card">
      <view class="goods-item" v-for="item in orderInfo.items" :key="item.id">
        <image :src="item.image" class="goods-image" mode="aspectFill" />
        <view class="goods-info">
          <text class="goods-name">{{ item.name }}</text>
          <text class="goods-spec">{{ item.spec }}</text>
          <view class="goods-price">
            <text class="price">¥{{ item.price }}</text>
            <text class="quantity">x{{ item.quantity }}</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 退款信息 -->
    <view class="form-card">
      <view class="form-item">
        <text class="label">退款金额</text>
        <text class="value price">¥{{ refundAmount }}</text>
      </view>
      
      <view class="form-item" @click="showReasonPicker = true">
        <text class="label">退款原因</text>
        <view class="value picker">
          <text>{{ selectedReason || '请选择退款原因' }}</text>
          <text class="iconfont icon-right"></text>
        </view>
      </view>

      <view class="form-item" @click="showTypePicker = true">
        <text class="label">退款类型</text>
        <view class="value picker">
          <text>{{ selectedType || '请选择退款类型' }}</text>
          <text class="iconfont icon-right"></text>
        </view>
      </view>
    </view>

    <!-- 退款说明 -->
    <view class="form-card">
      <view class="form-item textarea-item">
        <view class="textarea-header">
          <text class="label">退款说明</text>
          <text class="char-count">{{ refundExplain.length }}/200</text>
        </view>
        <textarea 
          class="textarea" 
          v-model="refundExplain" 
          placeholder="请详细描述您的退款原因（选填）" 
          placeholder-class="placeholder"
          maxlength="200"
        />
      </view>
    </view>

    <!-- 上传凭证 -->
    <view class="form-card">
      <view class="form-item upload-item">
        <view class="upload-header">
          <text class="label">上传凭证</text>
          <text class="tip">（最多3张）</text>
        </view>
        <view class="upload-list">
          <view class="upload-image" v-for="(img, index) in uploadImages" :key="index">
            <image :src="img" mode="aspectFill" @click="previewImage(index)" />
            <view class="delete-btn" @click.stop="deleteImage(index)">
              <text class="iconfont icon-close"></text>
            </view>
          </view>
          <view class="upload-btn" v-if="uploadImages.length < 3" @click="chooseImage">
            <text class="iconfont icon-camera"></text>
            <text class="upload-text">上传图片</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 底部按钮 -->
    <view class="bottom-bar">
      <button class="submit-btn" :disabled="!canSubmit" @click="submitRefund">
        提交申请
      </button>
    </view>

    <!-- 退款原因选择器 -->
    <view class="picker-mask" v-if="showReasonPicker" @click="showReasonPicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-cancel" @click="showReasonPicker = false">取消</text>
          <text class="picker-title">选择退款原因</text>
          <text class="picker-confirm" @click="confirmReason">确定</text>
        </view>
        <scroll-view class="picker-list" scroll-y>
          <view 
            class="picker-item" 
            v-for="(reason, index) in refundReasons" 
            :key="index"
            :class="{ active: tempReason === reason }"
            @click="tempReason = reason"
          >
            <text>{{ reason }}</text>
            <text class="iconfont icon-check" v-if="tempReason === reason"></text>
          </view>
        </scroll-view>
      </view>
    </view>

    <!-- 退款类型选择器 -->
    <view class="picker-mask" v-if="showTypePicker" @click="showTypePicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-cancel" @click="showTypePicker = false">取消</text>
          <text class="picker-title">选择退款类型</text>
          <text class="picker-confirm" @click="confirmType">确定</text>
        </view>
        <scroll-view class="picker-list" scroll-y>
          <view 
            class="picker-item" 
            v-for="(type, index) in refundTypes" 
            :key="index"
            :class="{ active: tempType === type.value }"
            @click="tempType = type.value"
          >
            <view class="type-info">
              <text class="type-name">{{ type.label }}</text>
              <text class="type-desc">{{ type.desc }}</text>
            </view>
            <text class="iconfont icon-check" v-if="tempType === type.value"></text>
          </view>
        </scroll-view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { getOrderDetail, applyRefund } from '../../api'

const props = defineProps<{ id: string }>()

// 订单信息
const orderInfo = ref<any>({})
const loading = ref(false)

// 退款表单
const selectedReason = ref('')
const selectedType = ref('')
const refundExplain = ref('')
const uploadImages = ref<string[]>([])

// 选择器状态
const showReasonPicker = ref(false)
const showTypePicker = ref(false)
const tempReason = ref('')
const tempType = ref('')

// 退款原因列表
const refundReasons = [
  '不想要了/买错了',
  '商品与描述不符',
  '质量问题',
  '收到商品破损',
  '发货太慢',
  '卖家发错货',
  '商品缺件/少件',
  '其他原因'
]

// 退款类型列表
const refundTypes = [
  { value: 'refund_only', label: '仅退款', desc: '无需退货，直接退款' },
  { value: 'return_refund', label: '退货退款', desc: '需要退回商品后退款' }
]

// 计算退款金额
const refundAmount = computed(() => {
  return orderInfo.value.payAmount || 0
})

// 是否可以提交
const canSubmit = computed(() => {
  return selectedReason.value && selectedType.value && !loading.value
})

// 获取退款类型显示文本
const getTypeLabel = (value: string) => {
  const type = refundTypes.find(t => t.value === value)
  return type ? type.label : ''
}

onMounted(() => {
  loadOrderInfo()
})

// 加载订单信息
const loadOrderInfo = async () => {
  try {
    const res = await getOrderDetail(props.id)
    orderInfo.value = res
  } catch (error) {
    uni.showToast({ title: '加载订单失败', icon: 'none' })
  }
}

// 确认选择退款原因
const confirmReason = () => {
  if (tempReason.value) {
    selectedReason.value = tempReason.value
  }
  showReasonPicker.value = false
}

// 确认选择退款类型
const confirmType = () => {
  if (tempType.value) {
    selectedType.value = getTypeLabel(tempType.value)
  }
  showTypePicker.value = false
}

// 选择图片
const chooseImage = () => {
  const remainCount = 3 - uploadImages.value.length
  uni.chooseImage({
    count: remainCount,
    sizeType: ['compressed'],
    sourceType: ['album', 'camera'],
    success: (res) => {
      // 上传图片
      const paths = Array.isArray(res.tempFilePaths) ? res.tempFilePaths : [res.tempFilePaths]
      paths.forEach((path: string) => {
        uploadSingleImage(path)
      })
    }
  })
}

// 上传单张图片
const uploadSingleImage = (filePath: string) => {
  uni.showLoading({ title: '上传中...' })
  
  uni.uploadFile({
    url: `${import.meta.env.VITE_API_BASE_URL || '/api/v1/user'}/upload/image`,
    filePath: filePath,
    name: 'file',
    success: (res) => {
      try {
        const data = JSON.parse(res.data)
        if (data.code === 0 && data.data?.url) {
          uploadImages.value.push(data.data.url)
        } else {
          uni.showToast({ title: data.message || '上传失败', icon: 'none' })
        }
      } catch (e) {
        uni.showToast({ title: '上传失败', icon: 'none' })
      }
    },
    fail: () => {
      uni.showToast({ title: '上传失败', icon: 'none' })
    },
    complete: () => {
      uni.hideLoading()
    }
  })
}

// 删除图片
const deleteImage = (index: number) => {
  uploadImages.value.splice(index, 1)
}

// 预览图片
const previewImage = (index: number) => {
  uni.previewImage({
    current: index,
    urls: uploadImages.value
  })
}

// 提交退款申请
const submitRefund = async () => {
  if (!canSubmit.value) return
  
  uni.showModal({
    title: '确认提交',
    content: '确定要提交退款申请吗？',
    success: async (res) => {
      if (res.confirm) {
        await doSubmit()
      }
    }
  })
}

const doSubmit = async () => {
  loading.value = true
  
  try {
    const refundTypeValue = refundTypes.find(t => t.label === selectedType.value)?.value || 'refund_only'
    
    await applyRefund(props.id, {
      reason: selectedReason.value,
      type: refundTypeValue,
      explain: refundExplain.value,
      images: uploadImages.value
    })
    
    uni.showToast({ title: '申请提交成功', icon: 'success' })
    
    setTimeout(() => {
      uni.navigateBack()
    }, 1500)
  } catch (error: any) {
    uni.showToast({ title: error.message || '提交失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}
</script>


<style lang="scss" scoped>
.refund-apply {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: 140rpx;
}

// 商品卡片
.goods-card {
  margin: 20rpx;
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
}

.goods-item {
  display: flex;
  padding: 16rpx 0;
  border-bottom: 1rpx solid #f0f0f0;
  
  &:last-child {
    border-bottom: none;
  }
}

.goods-image {
  width: 160rpx;
  height: 160rpx;
  border-radius: 8rpx;
  margin-right: 20rpx;
}

.goods-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.goods-name {
  font-size: 28rpx;
  color: #333;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.goods-spec {
  font-size: 24rpx;
  color: #999;
  margin-top: 8rpx;
}

.goods-price {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 8rpx;
  
  .price {
    color: #FF6B35;
    font-weight: bold;
  }
  
  .quantity {
    color: #999;
    font-size: 24rpx;
  }
}

// 表单卡片
.form-card {
  margin: 20rpx;
  background: #fff;
  border-radius: 16rpx;
  padding: 0 24rpx;
}

.form-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 28rpx 0;
  border-bottom: 1rpx solid #f0f0f0;
  
  &:last-child {
    border-bottom: none;
  }
}

.label {
  font-size: 28rpx;
  color: #333;
}

.value {
  font-size: 28rpx;
  color: #666;
  
  &.price {
    color: #FF6B35;
    font-size: 36rpx;
    font-weight: bold;
  }
  
  &.picker {
    display: flex;
    align-items: center;
    
    .iconfont {
      margin-left: 8rpx;
      font-size: 24rpx;
      color: #999;
    }
  }
}

// 文本域
.textarea-item {
  flex-direction: column;
  align-items: flex-start;
}

.textarea-header {
  width: 100%;
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16rpx;
}

.char-count {
  font-size: 24rpx;
  color: #999;
}

.textarea {
  width: 100%;
  height: 180rpx;
  font-size: 28rpx;
  line-height: 1.5;
  padding: 16rpx;
  background: #f8f8f8;
  border-radius: 8rpx;
  box-sizing: border-box;
}

.placeholder {
  color: #ccc;
}

// 上传图片
.upload-item {
  flex-direction: column;
  align-items: flex-start;
}

.upload-header {
  display: flex;
  align-items: center;
  margin-bottom: 20rpx;
  
  .tip {
    font-size: 24rpx;
    color: #999;
    margin-left: 8rpx;
  }
}

.upload-list {
  display: flex;
  flex-wrap: wrap;
  gap: 20rpx;
}

.upload-image {
  position: relative;
  width: 160rpx;
  height: 160rpx;
  border-radius: 8rpx;
  overflow: hidden;
  
  image {
    width: 100%;
    height: 100%;
  }
  
  .delete-btn {
    position: absolute;
    top: 0;
    right: 0;
    width: 40rpx;
    height: 40rpx;
    background: rgba(0, 0, 0, 0.5);
    border-radius: 0 8rpx 0 8rpx;
    display: flex;
    align-items: center;
    justify-content: center;
    
    .iconfont {
      font-size: 24rpx;
      color: #fff;
    }
  }
}

.upload-btn {
  width: 160rpx;
  height: 160rpx;
  background: #f8f8f8;
  border-radius: 8rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  
  .iconfont {
    font-size: 48rpx;
    color: #999;
    margin-bottom: 8rpx;
  }
  
  .upload-text {
    font-size: 24rpx;
    color: #999;
  }
}

// 底部按钮
.bottom-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  background: #fff;
  padding: 20rpx 30rpx;
  padding-bottom: calc(20rpx + env(safe-area-inset-bottom));
  box-shadow: 0 -2rpx 10rpx rgba(0, 0, 0, 0.05);
}

.submit-btn {
  width: 100%;
  height: 88rpx;
  background: #FF6B35;
  color: #fff;
  font-size: 32rpx;
  border-radius: 44rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  
  &[disabled] {
    background: #ccc;
  }
}

// 选择器弹窗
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
  max-height: 70vh;
}

.picker-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 30rpx;
  border-bottom: 1rpx solid #f0f0f0;
}

.picker-cancel {
  font-size: 28rpx;
  color: #999;
}

.picker-title {
  font-size: 32rpx;
  color: #333;
  font-weight: bold;
}

.picker-confirm {
  font-size: 28rpx;
  color: #FF6B35;
}

.picker-list {
  max-height: 60vh;
  padding: 0 30rpx;
}

.picker-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 30rpx 0;
  border-bottom: 1rpx solid #f0f0f0;
  font-size: 28rpx;
  color: #333;
  
  &:last-child {
    border-bottom: none;
  }
  
  &.active {
    color: #FF6B35;
  }
  
  .iconfont {
    color: #FF6B35;
    font-size: 32rpx;
  }
}

.type-info {
  flex: 1;
}

.type-name {
  display: block;
  font-size: 28rpx;
  color: #333;
  margin-bottom: 8rpx;
}

.type-desc {
  display: block;
  font-size: 24rpx;
  color: #999;
}

// 图标字体（简化版）
.iconfont {
  font-family: 'iconfont';
  font-style: normal;
}

.icon-right::before {
  content: '>';
}

.icon-check::before {
  content: '✓';
}

.icon-close::before {
  content: '×';
}

.icon-camera::before {
  content: '📷';
}
</style>
