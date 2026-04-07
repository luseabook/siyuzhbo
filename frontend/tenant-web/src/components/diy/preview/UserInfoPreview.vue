<template>
  <div class="userinfo-preview" :style="wrapperStyle">
    <div class="user-bg" :style="bgStyle">
      <!-- 用户头像和信息 -->
      <div class="user-main">
        <div class="user-avatar">
          <svg viewBox="0 0 24 24" width="48" height="48">
            <circle cx="12" cy="12" r="11" fill="rgba(255,255,255,0.3)" stroke="rgba(255,255,255,0.5)" stroke-width="1"/>
            <path fill="rgba(255,255,255,0.8)" d="M12 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm0 2c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z"/>
          </svg>
        </div>
        <div class="user-detail">
          <div class="user-name">
            <span>用户昵称</span>
            <el-tag v-if="props.showLevel" type="warning" size="small" round>Lv.5</el-tag>
          </div>
          <div class="user-id">UID: 100***88</div>
        </div>
        <div class="settings-icon">
          <svg viewBox="0 0 24 24" width="20" height="20"><path fill="rgba(255,255,255,0.8)" d="M19.14 12.94c.04-.3.06-.61.06-.94 0-.32-.02-.64-.07-.94l2.03-1.58a.49.49 0 0 0 .12-.61l-1.92-3.32a.49.49 0 0 0-.59-.22l-2.39.96c-.5-.38-1.03-.7-1.62-.94l-.36-2.54a.48.48 0 0 0-.48-.41h-3.84c-.24 0-.43.17-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96c-.22-.08-.47 0-.59.22L2.74 8.87c-.12.21-.08.47.12.61l2.03 1.58c-.05.3-.07.62-.07.94s.02.64.07.94l-2.03 1.58a.49.49 0 0 0-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0 .44-.17.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32c.12-.22.07-.47-.12-.61l-2.01-1.58zM12 15.6c-1.98 0-3.6-1.62-3.6-3.6s1.62-3.6 3.6-3.6 3.6 1.62 3.6 3.6-1.62 3.6-3.6 3.6z"/></svg>
        </div>
      </div>
    </div>
    <!-- 数据条 -->
    <div class="user-stats">
      <div v-if="props.showBalance" class="stat-item">
        <div class="stat-value">¥128.00</div>
        <div class="stat-label">余额</div>
      </div>
      <div v-if="props.showPoints" class="stat-item">
        <div class="stat-value">2,580</div>
        <div class="stat-label">积分</div>
      </div>
      <div v-if="props.showCoupon" class="stat-item">
        <div class="stat-value">5</div>
        <div class="stat-label">优惠券</div>
      </div>
      <div class="stat-item">
        <div class="stat-value">12</div>
        <div class="stat-label">收藏</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { UserInfoProps } from '../components/types'

const { props } = defineProps<{ props: UserInfoProps }>()

const wrapperStyle = computed(() => ({
  marginTop: `${props.marginTop || 0}px`,
  marginBottom: `${props.marginBottom || 0}px`
}))

const bgStyle = computed(() => {
  const bg = props.bgType || 'gradient'
  if (bg === 'image' && props.bgImage) {
    return { backgroundImage: `url(${props.bgImage})`, backgroundSize: 'cover', backgroundPosition: 'center' }
  } else if (bg === 'gradient') {
    return { background: `linear-gradient(135deg, ${props.gradientStart || '#e93323'}, ${props.gradientEnd || '#ff6b4a'})` }
  }
  return { backgroundColor: props.bgColor || '#e93323' }
})
</script>

<style scoped lang="scss">
.userinfo-preview { overflow: hidden; border-radius: 0 0 12px 12px; }
.user-bg {
  padding: 24px 16px 20px; color: #fff; position: relative;
}
.user-main {
  display: flex; align-items: center; gap: 12px;
  .user-avatar { flex-shrink: 0; }
  .user-detail { flex: 1; }
  .user-name {
    display: flex; align-items: center; gap: 8px;
    font-size: 16px; font-weight: 600;
  }
  .user-id { font-size: 11px; opacity: 0.75; margin-top: 4px; }
  .settings-icon { cursor: pointer; }
}
.user-stats {
  display: flex; background: #fff; border-radius: 10px; margin: -10px 10px 10px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.06); position: relative; z-index: 1;
  .stat-item {
    flex: 1; text-align: center; padding: 12px 0;
    border-right: 1px solid #f0f0f0;
    &:last-child { border-right: none; }
    .stat-value { font-size: 16px; font-weight: 600; color: #333; }
    .stat-label { font-size: 11px; color: #999; margin-top: 2px; }
  }
}
</style>
