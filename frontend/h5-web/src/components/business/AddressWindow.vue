<template>
  <view v-if="show" class="address-window" @click="close">
    <view class="window-content" @click.stop>
      <view class="window-header">
        <text class="header-title">选择收货地址</text>
        <view class="close-btn" @click="close">×</view>
      </view>
      
      <scroll-view scroll-y class="address-list">
        <view v-if="addresses.length === 0" class="empty-tip">
          <text>暂无收货地址</text>
          <button class="add-btn" @click="goAddAddress">添加地址</button>
        </view>
        <view
          v-for="addr in addresses"
          :key="addr.id"
          class="address-item"
          :class="{ selected: selectedId === addr.id }"
          @click="selectAddress(addr)"
        >
          <view class="address-info">
            <view class="address-user">
              <text class="user-name">{{ addr.name }}</text>
              <text class="user-phone">{{ addr.phone }}</text>
              <view v-if="addr.isDefault" class="default-tag">默认</view>
            </view>
            <view class="address-detail">{{ addr.province }}{{ addr.city }}{{ addr.district }}{{ addr.detail }}</view>
          </view>
          <view v-if="selectedId === addr.id" class="selected-icon">✓</view>
        </view>
      </scroll-view>
      
      <view class="window-footer">
        <button class="add-address-btn" @click="goAddAddress">
          <text class="add-icon">+</text> 新增收货地址
        </button>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'

interface Address {
  id: number | string
  name: string
  phone: string
  province: string
  city: string
  district: string
  detail: string
  isDefault: boolean
}

const props = defineProps<{
  show: boolean
  addresses: Address[]
  selected?: number | string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'select', address: Address): void
  (e: 'add'): void
}>()

const selectedId = ref<number | string | null>(null)

watch(() => props.show, (val) => {
  if (val) {
    selectedId.value = props.selected || null
  }
})

function selectAddress(addr: Address) {
  selectedId.value = addr.id
  emit('select', addr)
  emit('close')
}

function goAddAddress() {
  emit('add')
  emit('close')
}

function close() {
  emit('close')
}
</script>

<style scoped lang="scss">
.address-window {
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

.window-content {
  width: 100%;
  max-height: 70vh;
  background: #fff;
  border-radius: 16px 16px 0 0;
  display: flex;
  flex-direction: column;
}

.window-header {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 15px;
  border-bottom: 1px solid #f0f0f0;
  position: relative;
}

.header-title {
  font-size: 16px;
  font-weight: 500;
}

.close-btn {
  position: absolute;
  right: 15px;
  font-size: 20px;
  color: #999;
}

.address-list {
  flex: 1;
  max-height: 400px;
}

.empty-tip {
  text-align: center;
  padding: 40px;
  color: #999;
  font-size: 14px;
  
  .add-btn {
    margin-top: 20px;
    padding: 10px 30px;
    background: #ff6b35;
    color: #fff;
    border-radius: 20px;
    font-size: 14px;
    border: none;
  }
}

.address-item {
  display: flex;
  align-items: center;
  padding: 15px;
  border-bottom: 1px solid #f5f5f5;
  
  &.selected {
    background: #fff5f0;
  }
}

.address-info {
  flex: 1;
}

.address-user {
  display: flex;
  align-items: center;
  gap: 10px;
}

.user-name {
  font-size: 15px;
  font-weight: 500;
  color: #333;
}

.user-phone {
  font-size: 14px;
  color: #666;
}

.default-tag {
  padding: 2px 6px;
  font-size: 10px;
  color: #ff6b35;
  background: rgba(255, 107, 53, 0.1);
  border-radius: 2px;
}

.address-detail {
  font-size: 13px;
  color: #666;
  margin-top: 8px;
  line-height: 1.4;
}

.selected-icon {
  width: 20px;
  height: 20px;
  background: #ff6b35;
  color: #fff;
  border-radius: 50%;
  text-align: center;
  line-height: 20px;
  font-size: 12px;
}

.window-footer {
  padding: 15px;
  border-top: 1px solid #f0f0f0;
  padding-bottom: calc(15px + env(safe-area-inset-bottom));
}

.add-address-btn {
  width: 100%;
  height: 44px;
  background: #fff;
  border: 1px dashed #ff6b35;
  color: #ff6b35;
  border-radius: 22px;
  font-size: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  
  .add-icon {
    font-size: 18px;
    margin-right: 6px;
  }
}
</style>
