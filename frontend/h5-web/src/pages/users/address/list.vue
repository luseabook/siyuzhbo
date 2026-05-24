<template>
  <view class="address-list">
    <!-- Loading State -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <template v-else>
      <!-- Address Items -->
      <view class="address-item" v-for="item in addressList" :key="item.id" @click="selectAddress(item)">
        <view class="address-content">
          <view class="contact">
            <text class="name">{{ item.name }}</text>
            <text class="phone">{{ formatPhone(item.phone) }}</text>
            <text class="tag" v-if="item.isDefault || item.is_default">默认</text>
          </view>
          <text class="detail">{{ formatFullAddress(item) }}</text>
        </view>
        <view class="address-actions">
          <view class="action-item" @click.stop="setDefault(item)" v-if="!item.isDefault && !item.is_default">
            <text class="action-icon">○</text>
            <text>设为默认</text>
          </view>
          <view class="action-item default-checked" v-else>
            <text class="action-icon">●</text>
            <text>默认地址</text>
          </view>
          <view class="action-item" @click.stop="editAddress(item)">
            <text class="action-icon">✎</text>
            <text>编辑</text>
          </view>
          <view class="action-item delete" @click.stop="confirmDelete(item)">
            <text class="action-icon">🗑</text>
            <text>删除</text>
          </view>
        </view>
      </view>

      <!-- Empty State -->
      <view class="empty" v-if="!loading && addressList.length === 0">
        <text class="empty-icon">📍</text>
        <text class="empty-text">暂无收货地址</text>
        <text class="empty-tip">添加收货地址，方便快速下单</text>
      </view>
    </template>

    <!-- Add Button -->
    <view class="add-btn" @click="addAddress">
      <text class="add-icon">+</text>
      <text>新增收货地址</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { getAddressList, deleteAddress as delAddress, updateAddress } from '../../../api'

// Types
interface Address {
  id: string
  name: string
  phone: string
  province: string
  city: string
  district: string
  detail: string
  isDefault?: boolean
  is_default?: boolean
}

// State
const loading = ref(true)
const addressList = ref<Address[]>([])
const selectMode = ref(false)

// Initialize
onMounted(() => {
  const pages = getCurrentPages()
  const currentPage = pages[pages.length - 1] as any
  selectMode.value = currentPage.options?.select === '1' || currentPage.options?.select === 'true'
  loadAddressList()
})

// Reload on show (after edit/add)
onShow(() => {
  if (!loading.value) {
    loadAddressList()
  }
})

// Load address list
const loadAddressList = async () => {
  loading.value = true
  try {
    const res = await getAddressList()
    // Handle different API response formats
    const list = res?.data || res?.list || res || []
    addressList.value = Array.isArray(list) ? list : []
  } catch (e) {
    console.error('Failed to load address list:', e)
    addressList.value = []
    uni.showToast({ title: '加载失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

// Format phone number with mask
const formatPhone = (phone: string) => {
  if (!phone || phone.length !== 11) return phone
  return phone.replace(/(\d{3})\d{4}(\d{4})/, '$1****$2')
}

// Format full address
const formatFullAddress = (addr: Address) => {
  return `${addr.province || ''}${addr.city || ''}${addr.district || ''}${addr.detail || ''}`
}

// Select address (for order confirm page)
const selectAddress = (item: Address) => {
  if (selectMode.value) {
    // Use event channel for communication
    const eventChannel = (uni as any).getOpenerEventChannel?.()
    if (eventChannel) {
      eventChannel.emit('selectAddress', item)
    }
    // Also set on previous page for compatibility
    const pages = getCurrentPages()
    const prevPage = pages[pages.length - 2] as any
    if (prevPage && prevPage.$vm) {
      prevPage.$vm.selectedAddress = item
    }
    uni.navigateBack()
  }
}

// Set as default address
const setDefault = async (item: Address) => {
  uni.showLoading({ title: '设置中...' })
  try {
    await updateAddress(item.id, { 
      ...item, 
      isDefault: true,
      is_default: true 
    })
    uni.hideLoading()
    uni.showToast({ title: '设置成功', icon: 'success' })
    loadAddressList()
  } catch (e) {
    uni.hideLoading()
    uni.showToast({ title: '设置失败', icon: 'none' })
  }
}

// Edit address
const editAddress = (item: Address) => {
  uni.navigateTo({ url: `/pages/users/address/edit?id=${item.id}` })
}

// Confirm delete
const confirmDelete = (item: Address) => {
  uni.showModal({
    title: '删除地址',
    content: '确定要删除该收货地址吗？',
    confirmColor: '#ff4d4f',
    success: async (res) => {
      if (res.confirm) {
        await deleteAddressItem(item)
      }
    }
  })
}

// Delete address
const deleteAddressItem = async (item: Address) => {
  uni.showLoading({ title: '删除中...' })
  try {
    await delAddress(item.id)
    uni.hideLoading()
    uni.showToast({ title: '删除成功', icon: 'success' })
    loadAddressList()
  } catch (e) {
    uni.hideLoading()
    uni.showToast({ title: '删除失败', icon: 'none' })
  }
}

// Add new address
const addAddress = () => {
  uni.navigateTo({ url: '/pages/users/address/edit' })
}
</script>

<style scoped>
.address-list {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: 140rpx;
}

/* Loading */
.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding-top: 200rpx;
}

.loading-spinner {
  width: 60rpx;
  height: 60rpx;
  border: 4rpx solid #f0f0f0;
  border-top-color: #ff6b35;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.loading-text {
  color: #999;
  font-size: 28rpx;
  margin-top: 20rpx;
}

/* Address Item */
.address-item {
  margin: 20rpx;
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.04);
}

.address-content {
  padding-bottom: 20rpx;
  border-bottom: 1rpx solid #f0f0f0;
}

.contact {
  display: flex;
  align-items: center;
  margin-bottom: 12rpx;
}

.contact .name {
  font-size: 32rpx;
  font-weight: bold;
  color: #333;
  margin-right: 20rpx;
}

.contact .phone {
  font-size: 28rpx;
  color: #666;
}

.contact .tag {
  font-size: 22rpx;
  color: #ff6b35;
  border: 1rpx solid #ff6b35;
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
  margin-left: 16rpx;
}

.detail {
  font-size: 26rpx;
  color: #666;
  line-height: 1.6;
}

/* Actions */
.address-actions {
  display: flex;
  justify-content: flex-end;
  padding-top: 20rpx;
  gap: 32rpx;
}

.action-item {
  display: flex;
  align-items: center;
  font-size: 24rpx;
  color: #999;
}

.action-item .action-icon {
  margin-right: 6rpx;
  font-size: 26rpx;
}

.action-item.default-checked {
  color: #ff6b35;
}

.action-item.delete {
  color: #ff4d4f;
}

/* Empty State */
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 120rpx 0;
}

.empty-icon {
  font-size: 120rpx;
  margin-bottom: 20rpx;
}

.empty-text {
  font-size: 32rpx;
  color: #333;
  margin-bottom: 12rpx;
}

.empty-tip {
  font-size: 26rpx;
  color: #999;
}

/* Add Button */
.add-btn {
  position: fixed;
  bottom: 40rpx;
  left: 30rpx;
  right: 30rpx;
  height: 88rpx;
  background: linear-gradient(135deg, #ff6b35, #ff8f5a);
  color: #fff;
  border-radius: 44rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32rpx;
  font-weight: 500;
  box-shadow: 0 8rpx 24rpx rgba(255, 107, 53, 0.3);
}

.add-btn .add-icon {
  font-size: 40rpx;
  margin-right: 12rpx;
}
</style>
