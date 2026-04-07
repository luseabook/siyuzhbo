<template>
  <div class="signin-preview" :style="wrapperStyle">
    <div class="signin-header" :style="{ backgroundColor: props.themeColor || '#e93323' }">
      <div class="header-info">
        <span class="header-title">{{ props.title || '每日签到' }}</span>
        <span class="signed-info">已连续签到 {{ props.signedDays || 0 }} 天</span>
      </div>
      <div class="signin-btn" :style="{ borderColor: props.themeColor || '#e93323' }">签到</div>
    </div>
    <div class="calendar-grid">
      <div v-for="day in 7" :key="day" class="calendar-day" :class="{ signed: day <= (props.signedDays || 0), today: day === (props.signedDays || 0) + 1, reward: isRewardDay(day) }">
        <div class="day-num">{{ day }}</div>
        <div class="day-status">
          <template v-if="day <= (props.signedDays || 0)">✓</template>
          <template v-else-if="isRewardDay(day)">🎁</template>
        </div>
        <div v-if="props.showPoints && day <= (props.signedDays || 0)" class="day-points" :style="{ color: props.themeColor || '#e93323' }">+{{ day * 5 }}积分</div>
      </div>
    </div>
    <div v-if="props.rewardDays?.length" class="reward-info">
      <span v-for="(d, i) in props.rewardDays" :key="i" class="reward-tag" :style="{ color: props.themeColor || '#e93323', borderColor: props.themeColor || '#e93323' }">
        连签{{ d }}天送好礼
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { SignInProps } from '../components/types'

const { props } = defineProps<{ props: SignInProps }>()

const wrapperStyle = computed(() => ({
  marginTop: `${props.marginTop || 0}px`,
  marginBottom: `${props.marginBottom || 0}px`,
  backgroundColor: props.backgroundColor || '#fff'
}))

function isRewardDay(day: number): boolean {
  return (props.rewardDays || []).includes(day)
}
</script>

<style scoped lang="scss">
.signin-preview { padding: 10px; border-radius: 10px; overflow: hidden; }
.signin-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 14px 16px; color: #fff; border-radius: 10px 10px 0 0;
  .header-info { display: flex; flex-direction: column; gap: 4px; }
  .header-title { font-size: 16px; font-weight: 600; }
  .signed-info { font-size: 11px; opacity: 0.85; }
  .signin-btn {
    padding: 6px 18px; border-radius: 20px; font-size: 13px;
    background: #fff; font-weight: 500; cursor: pointer;
  }
}
.calendar-grid {
  display: grid; grid-template-columns: repeat(7, 1fr); gap: 6px; padding: 14px 10px;
}
.calendar-day {
  display: flex; flex-direction: column; align-items: center; gap: 2px;
  padding: 6px 2px; border-radius: 6px; background: #f8f8f8; font-size: 12px;
  &.signed { background: #fff1f0; }
  &.today { border: 1px dashed #999; background: #fff; }
  &.reward { background: #FFF9E6; }
  .day-num { font-weight: 500; color: #333; }
  .day-status { font-size: 14px; height: 18px; }
  .day-points { font-size: 9px; white-space: nowrap; }
}
.reward-info {
  display: flex; gap: 6px; padding: 8px 12px; flex-wrap: wrap;
  .reward-tag {
    font-size: 10px; padding: 2px 8px; border: 1px solid; border-radius: 10px;
  }
}
</style>
