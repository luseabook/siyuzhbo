<template>
  <view class="empty-page">
    <image v-if="image" :src="image" class="empty-image" mode="aspectFit" />
    <view v-else class="empty-icon">
      <text class="iconfont" :class="iconClass"></text>
    </view>
    <text class="empty-text">{{ text }}</text>
    <view v-if="showButton" class="empty-action">
      <button class="action-btn" @click="handleClick">{{ buttonText }}</button>
    </view>
  </view>
</template>

<script setup lang="ts">
defineProps<{
  text?: string
  image?: string
  iconClass?: string
  showButton?: boolean
  buttonText?: string
}>()

const emit = defineEmits<{
  (e: 'click'): void
}>()

function handleClick() {
  emit('click')
}
</script>

<style scoped lang="scss">
.empty-page {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
}

.empty-image {
  width: 200px;
  height: 200px;
}

.empty-icon {
  width: 100px;
  height: 100px;
  border-radius: 50%;
  background: #f5f5f5;
  display: flex;
  align-items: center;
  justify-content: center;
  
  .iconfont {
    font-size: 48px;
    color: #ccc;
  }
}

.empty-text {
  margin-top: 20px;
  font-size: 14px;
  color: #999;
}

.empty-action {
  margin-top: 30px;
}

.action-btn {
  padding: 10px 40px;
  font-size: 14px;
  color: #fff;
  background: linear-gradient(135deg, #ff6b35, #ff4d4f);
  border-radius: 20px;
  border: none;
}
</style>
