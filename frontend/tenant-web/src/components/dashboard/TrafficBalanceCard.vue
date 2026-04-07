<template>
  <div class="traffic-card-wrapper">
    <!-- 主卡片 -->
    <div class="traffic-main-card" :class="statusLevel">
      <!-- 背景装饰 -->
      <div class="card-bg-decor">
        <div class="circle c1"></div>
        <div class="circle c2"></div>
        <div class="circle c3"></div>
      </div>

      <div class="card-body">
        <!-- 左侧：版本标识 + 流量信息 -->
        <div class="info-section">
          <div class="top-row">
            <span class="version-badge">直播SaaS版</span>
            <span class="status-tag" :class="statusLevel">
              <span class="status-dot"></span>
              {{ statusText }}
            </span>
          </div>

          <div class="traffic-display">
            <div class="main-value">
              <span class="label">剩余流量</span>
              <div class="value-row">
                <span class="number">{{ formatTrafficDisplay(trafficInfo.remaining) }}</span>
                <span class="unit">{{ trafficUnit(trafficInfo.remaining) }}</span>
              </div>
            </div>
            <div class="divider-v"></div>
            <div class="used-value">
              <span class="label">已消耗</span>
              <div class="value-row">
                <span class="number sm">{{ formatTrafficDisplay(trafficInfo.used) }}</span>
                <span class="unit sm">{{ trafficUnit(trafficInfo.used) }}</span>
              </div>
            </div>
            <div class="divider-v"></div>
            <div class="total-value">
              <span class="label">总配额</span>
              <div class="value-row">
                <span class="number sm">{{ formatTrafficDisplay(trafficInfo.total) }}</span>
                <span class="unit sm">{{ trafficUnit(trafficInfo.total) }}</span>
              </div>
            </div>
          </div>

          <!-- 进度条 -->
          <div class="progress-section">
            <div class="progress-bar-track">
              <div class="progress-bar-fill" :style="{ width: remainingPercentage + '%' }">
                <div class="progress-glow"></div>
              </div>
            </div>
            <div class="progress-labels">
              <span class="consumed">已使用 {{ usedPercentage.toFixed(1) }}%</span>
              <span class="remaining-pct">剩余 {{ remainingPercentage.toFixed(1) }}%</span>
            </div>
          </div>
        </div>

        <!-- 右侧：环形进度 + 操作 -->
        <div class="action-section">
          <div class="ring-progress">
            <svg viewBox="0 0 120 120" class="ring-svg">
              <circle cx="60" cy="60" r="50" class="ring-bg" />
              <circle cx="60" cy="60" r="50" class="ring-fill" 
                :style="{ strokeDashoffset: ringOffset }" />
            </svg>
            <div class="ring-center">
              <span class="ring-value">{{ remainingPercentage.toFixed(0) }}</span>
              <span class="ring-unit">%</span>
              <span class="ring-label">剩余</span>
            </div>
          </div>
          <div class="action-btns">
            <button class="action-btn primary" @click="handleViewDetail">
              <svg viewBox="0 0 20 20" fill="currentColor" width="14" height="14">
                <path d="M10 12a2 2 0 100-4 2 2 0 000 4z"/>
                <path fill-rule="evenodd" d="M.458 10C1.732 5.943 5.522 3 10 3s8.268 2.943 9.542 7c-1.274 4.057-5.064 7-9.542 7S1.732 14.057.458 10zM14 10a4 4 0 11-8 0 4 4 0 018 0z"/>
              </svg>
              详情
            </button>
            <button class="action-btn warning" @click="handleRecharge">
              <svg viewBox="0 0 20 20" fill="currentColor" width="14" height="14">
                <path d="M4 4a2 2 0 00-2 2v1h16V6a2 2 0 00-2-2H4z"/>
                <path fill-rule="evenodd" d="M18 9H2v5a2 2 0 002 2h12a2 2 0 002-2V9zM4 13a1 1 0 011-1h1a1 1 0 110 2H5a1 1 0 01-1-1zm5-1a1 1 0 100 2h1a1 1 0 100-2H9z"/>
              </svg>
              充值
            </button>
            <button class="action-btn success" @click="handleBuyPackage">
              <svg viewBox="0 0 20 20" fill="currentColor" width="14" height="14">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm1-11a1 1 0 10-2 0v2H7a1 1 0 100 2h2v2a1 1 0 102 0v-2h2a1 1 0 100-2h-2V7z"/>
              </svg>
              流量包
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 底部提示条 -->
    <div class="traffic-tip-bar" v-if="showWarning">
      <div class="tip-icon">
        <svg viewBox="0 0 20 20" fill="currentColor" width="16" height="16">
          <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z"/>
        </svg>
      </div>
      <span class="tip-text">{{ warningText }}</span>
      <button class="tip-action" @click="handleRecharge">立即充值 →</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getTrafficInfo, type TrafficInfo, bytesToGB } from '@/api/traffic'

const trafficInfo = ref<TrafficInfo>({
  total: 0,
  used: 0,
  remaining: 0,
  percentage: 0
})

const loading = ref(false)

// 已使用百分比
const usedPercentage = computed(() => {
  if (trafficInfo.value.total === 0) return 0
  return Math.min(100, (trafficInfo.value.used / trafficInfo.value.total) * 100)
})

// 剩余百分比
const remainingPercentage = computed(() => {
  return Math.max(0, 100 - usedPercentage.value)
})

// SVG环形偏移量
const ringOffset = computed(() => {
  const circumference = 2 * Math.PI * 50 // r=50
  return circumference - (circumference * remainingPercentage.value) / 100
})

// 状态等级
const statusLevel = computed(() => {
  const remaining = bytesToGB(trafficInfo.value.remaining)
  if (remaining < 10) return 'danger'
  if (remaining < 50) return 'warning'
  return 'healthy'
})

// 状态文本
const statusText = computed(() => {
  const remaining = bytesToGB(trafficInfo.value.remaining)
  if (remaining < 10) return '流量不足'
  if (remaining < 50) return '流量偏低'
  return '流量充足'
})

// 是否显示警告
const showWarning = computed(() => {
  return bytesToGB(trafficInfo.value.remaining) < 100
})

// 警告文本
const warningText = computed(() => {
  const gb = bytesToGB(trafficInfo.value.remaining)
  if (gb < 10) return '⚠️ 流量严重不足，直播服务可能中断！请立即充值。'
  if (gb < 50) return '流量余量较低，建议及时充值以确保直播稳定运行。'
  return '流量低至0.07元/GB，充值越多优惠越多。'
})

// 格式化显示：自动选择GB或TB
const formatTrafficDisplay = (bytes: number): string => {
  const gb = bytesToGB(bytes)
  if (gb >= 10000) return (gb / 1024).toFixed(1)
  if (gb >= 1000) return gb.toFixed(0)
  return gb.toFixed(1)
}

const trafficUnit = (bytes: number): string => {
  const gb = bytesToGB(bytes)
  return gb >= 10000 ? 'TB' : 'GB'
}

// 加载流量信息
const fetchTrafficInfo = async () => {
  loading.value = true
  try {
    const data = await getTrafficInfo()
    trafficInfo.value = data
  } catch (error) {
    console.error('Failed to fetch traffic info:', error)
    trafficInfo.value = { total: 0, used: 0, remaining: 0, percentage: 0 }
  } finally {
    loading.value = false
  }
}

// 操作
const handleViewDetail = () => {
  ElMessage.info('流量详情开发中')
}

const handleRecharge = () => {
  ElMessage.info('充值功能开发中')
}

const handleBuyPackage = () => {
  ElMessage.info('购买流量包功能开发中')
}

defineExpose({ refresh: fetchTrafficInfo })

onMounted(() => {
  fetchTrafficInfo()
})
</script>

<style scoped lang="scss">
.traffic-card-wrapper {
  margin-bottom: 0;
}

/* 主卡片 */
.traffic-main-card {
  position: relative;
  border-radius: 16px;
  padding: 24px 28px;
  overflow: hidden;
  color: #fff;
  transition: transform 0.3s ease, box-shadow 0.3s ease;
  
  /* 默认健康态：蓝紫渐变 */
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  box-shadow: 0 8px 32px rgba(102, 126, 234, 0.25);

  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 12px 40px rgba(102, 126, 234, 0.35);
  }

  &.warning {
    background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
    box-shadow: 0 8px 32px rgba(245, 87, 108, 0.25);
    &:hover { box-shadow: 0 12px 40px rgba(245, 87, 108, 0.35); }
  }

  &.danger {
    background: linear-gradient(135deg, #ff6b6b 0%, #c0392b 100%);
    box-shadow: 0 8px 32px rgba(192, 57, 43, 0.3);
    animation: pulse-danger 2s ease-in-out infinite;
    &:hover { box-shadow: 0 12px 40px rgba(192, 57, 43, 0.4); }
  }
}

@keyframes pulse-danger {
  0%, 100% { box-shadow: 0 8px 32px rgba(192, 57, 43, 0.3); }
  50% { box-shadow: 0 8px 40px rgba(192, 57, 43, 0.5); }
}

/* 背景装饰圆 */
.card-bg-decor {
  position: absolute;
  inset: 0;
  pointer-events: none;
  overflow: hidden;

  .circle {
    position: absolute;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.06);
  }
  .c1 { width: 200px; height: 200px; top: -60px; right: -40px; }
  .c2 { width: 140px; height: 140px; bottom: -50px; right: 120px; }
  .c3 { width: 80px; height: 80px; top: 20px; right: 200px; background: rgba(255,255,255,0.04); }
}

/* 卡片主体 */
.card-body {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 32px;
}

/* 左侧信息区 */
.info-section {
  flex: 1;
  min-width: 0;
}

.top-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.version-badge {
  display: inline-flex;
  align-items: center;
  padding: 4px 14px;
  background: rgba(255, 255, 255, 0.2);
  border: 1px solid rgba(255, 255, 255, 0.3);
  border-radius: 20px;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.5px;
  backdrop-filter: blur(4px);
}

.status-tag {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 12px;
  border-radius: 20px;
  font-size: 12px;
  font-weight: 500;
  
  &.healthy {
    background: rgba(103, 194, 58, 0.25);
    border: 1px solid rgba(103, 194, 58, 0.4);
  }
  &.warning {
    background: rgba(255, 255, 255, 0.2);
    border: 1px solid rgba(255, 255, 255, 0.4);
  }
  &.danger {
    background: rgba(255, 255, 255, 0.25);
    border: 1px solid rgba(255, 255, 255, 0.5);
    animation: blink 1.5s ease-in-out infinite;
  }

  .status-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
  }
  &.healthy .status-dot { background: #67C23A; }
  &.danger .status-dot { background: #fff; }
}

@keyframes blink {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.6; }
}

/* 流量数值展示 */
.traffic-display {
  display: flex;
  align-items: flex-end;
  gap: 24px;
  margin-bottom: 20px;
}

.main-value, .used-value, .total-value {
  .label {
    display: block;
    font-size: 12px;
    opacity: 0.7;
    margin-bottom: 4px;
    letter-spacing: 0.5px;
  }
  .value-row {
    display: flex;
    align-items: baseline;
    gap: 4px;
  }
  .number {
    font-size: 32px;
    font-weight: 700;
    line-height: 1;
    font-family: 'DIN Alternate', 'Roboto', system-ui, sans-serif;
    letter-spacing: -0.5px;

    &.sm {
      font-size: 20px;
      font-weight: 600;
    }
  }
  .unit {
    font-size: 14px;
    font-weight: 500;
    opacity: 0.8;

    &.sm {
      font-size: 12px;
    }
  }
}

.divider-v {
  width: 1px;
  height: 36px;
  background: rgba(255, 255, 255, 0.2);
  align-self: center;
}

/* 进度条 */
.progress-section {
  width: 100%;
}

.progress-bar-track {
  width: 100%;
  height: 8px;
  background: rgba(255, 255, 255, 0.15);
  border-radius: 4px;
  overflow: hidden;
}

.progress-bar-fill {
  height: 100%;
  border-radius: 4px;
  background: linear-gradient(90deg, rgba(255,255,255,0.5) 0%, rgba(255,255,255,0.9) 100%);
  position: relative;
  transition: width 1s cubic-bezier(0.4, 0, 0.2, 1);
  min-width: 4px;
}

.progress-glow {
  position: absolute;
  right: 0;
  top: -2px;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 0 8px rgba(255, 255, 255, 0.6);
}

.progress-labels {
  display: flex;
  justify-content: space-between;
  margin-top: 6px;
  font-size: 11px;
  opacity: 0.6;
}

/* 右侧操作区 */
.action-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
  flex-shrink: 0;
}

/* 环形进度 */
.ring-progress {
  position: relative;
  width: 100px;
  height: 100px;
}

.ring-svg {
  width: 100%;
  height: 100%;
  transform: rotate(-90deg);
}

.ring-bg {
  fill: none;
  stroke: rgba(255, 255, 255, 0.15);
  stroke-width: 8;
}

.ring-fill {
  fill: none;
  stroke: rgba(255, 255, 255, 0.85);
  stroke-width: 8;
  stroke-linecap: round;
  stroke-dasharray: 314.159; /* 2 * PI * 50 */
  transition: stroke-dashoffset 1.5s cubic-bezier(0.4, 0, 0.2, 1);
}

.ring-center {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  
  .ring-value {
    font-size: 24px;
    font-weight: 700;
    line-height: 1;
    font-family: 'DIN Alternate', 'Roboto', system-ui, sans-serif;
  }
  .ring-unit {
    font-size: 11px;
    opacity: 0.7;
    margin-top: 1px;
  }
  .ring-label {
    font-size: 10px;
    opacity: 0.5;
    margin-top: 2px;
  }
}

/* 操作按钮 */
.action-btns {
  display: flex;
  gap: 8px;
}

.action-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 6px 14px;
  border: 1px solid rgba(255, 255, 255, 0.35);
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.12);
  color: #fff;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.25s ease;
  backdrop-filter: blur(4px);
  white-space: nowrap;

  &:hover {
    background: rgba(255, 255, 255, 0.25);
    border-color: rgba(255, 255, 255, 0.5);
    transform: translateY(-1px);
  }

  &.primary { background: rgba(255,255,255,0.18); }
  &.warning {
    background: rgba(255, 166, 0, 0.3);
    border-color: rgba(255, 166, 0, 0.5);
    &:hover { background: rgba(255, 166, 0, 0.45); }
  }
  &.success {
    background: rgba(103, 194, 58, 0.25);
    border-color: rgba(103, 194, 58, 0.4);
    &:hover { background: rgba(103, 194, 58, 0.4); }
  }
}

/* 底部提示条 */
.traffic-tip-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 10px;
  padding: 10px 16px;
  background: linear-gradient(90deg, #FFF7ED 0%, #FFF1E6 100%);
  border: 1px solid #FDDCB5;
  border-radius: 10px;
  font-size: 13px;
  color: #B45309;
  
  .traffic-main-card.danger + & {
    background: linear-gradient(90deg, #FEE2E2 0%, #FECACA 100%);
    border-color: #FCA5A5;
    color: #991B1B;
  }
}

.tip-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  color: #D97706;
}

.tip-text {
  flex: 1;
  line-height: 1.4;
}

.tip-action {
  flex-shrink: 0;
  padding: 4px 16px;
  border: none;
  border-radius: 6px;
  background: linear-gradient(135deg, #F59E0B, #D97706);
  color: #fff;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.25s ease;
  
  &:hover {
    background: linear-gradient(135deg, #D97706, #B45309);
    transform: translateY(-1px);
    box-shadow: 0 4px 12px rgba(217, 119, 6, 0.3);
  }
}

/* 响应式 */
@media (max-width: 1200px) {
  .traffic-display {
    gap: 16px;
  }
  .main-value .number { font-size: 26px; }
  .used-value .number.sm, .total-value .number.sm { font-size: 18px; }
}

@media (max-width: 900px) {
  .card-body {
    flex-direction: column;
    gap: 20px;
  }
  .action-section {
    flex-direction: row;
    width: 100%;
    justify-content: center;
  }
}
</style>
