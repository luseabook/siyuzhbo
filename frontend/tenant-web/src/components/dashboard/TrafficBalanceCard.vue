<template>
  <el-card class="traffic-balance-card" shadow="hover">
    <div class="card-header">
      <div class="header-left">
        <el-tag :type="statusType" effect="dark" size="small">{{ statusText }}</el-tag>
        <span class="balance-title">剩余流量</span>
        <span class="balance-value">{{ formatTrafficGB(trafficInfo.remaining) }}GB</span>
      </div>
      <div class="header-right">
        <span class="percentage">{{ trafficInfo.percentage.toFixed(3) }}%</span>
      </div>
    </div>
    
    <div class="progress-section">
      <div class="progress-info">
        <span class="used-text">已消耗流量 {{ formatTrafficGB(trafficInfo.used) }}GB</span>
      </div>
      <el-progress 
        :percentage="usedPercentage" 
        :stroke-width="12"
        :show-text="false"
        :color="progressColor"
      />
    </div>
    
    <div class="action-buttons">
      <el-button type="warning" size="small" @click="handleRecharge">充值</el-button>
      <el-button type="success" size="small" @click="handleBuyPackage">购买流量包</el-button>
      <el-button type="primary" size="small" @click="handleAutoRecharge">自动续费设置</el-button>
      <el-button size="small" @click="handleFeedback">投诉建议</el-button>
    </div>
    
    <div class="tips">
      <el-icon><InfoFilled /></el-icon>
      <span>流量低于10GB，充值更多流量</span>
    </div>
  </el-card>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { InfoFilled } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { getTrafficInfo, type TrafficInfo, bytesToGB } from '@/api/traffic'

const trafficInfo = ref<TrafficInfo>({
  total: 0,
  used: 0,
  remaining: 0,
  percentage: 0
})

const loading = ref(false)

// 计算已使用百分比 (用于进度条)
const usedPercentage = computed(() => {
  if (trafficInfo.value.total === 0) return 0
  return Math.min(100, (trafficInfo.value.used / trafficInfo.value.total) * 100)
})

// 状态类型
const statusType = computed(() => {
  const remaining = bytesToGB(trafficInfo.value.remaining)
  if (remaining < 10) return 'danger'
  if (remaining < 50) return 'warning'
  return 'success'
})

// 状态文本
const statusText = computed(() => {
  const remaining = bytesToGB(trafficInfo.value.remaining)
  if (remaining < 10) return '流量不足'
  if (remaining < 50) return '流量偏低'
  return '正常'
})

// 进度条颜色
const progressColor = computed(() => {
  const percent = usedPercentage.value
  if (percent >= 90) return '#F56C6C'
  if (percent >= 70) return '#E6A23C'
  return '#67C23A'
})

// 格式化流量为GB
const formatTrafficGB = (bytes: number): string => {
  return bytesToGB(bytes).toFixed(1)
}

// 加载流量信息
const fetchTrafficInfo = async () => {
  loading.value = true
  try {
    const data = await getTrafficInfo()
    trafficInfo.value = data
  } catch (error) {
    console.error('Failed to fetch traffic info:', error)
    // API失败时显示0
    trafficInfo.value = {
      total: 0,
      used: 0,
      remaining: 0,
      percentage: 0
    }
  } finally {
    loading.value = false
  }
}

// 操作按钮
const handleRecharge = () => {
  ElMessage.info('充值功能开发中')
}

const handleBuyPackage = () => {
  ElMessage.info('购买流量包功能开发中')
}

const handleAutoRecharge = () => {
  ElMessage.info('自动续费设置功能开发中')
}

const handleFeedback = () => {
  ElMessage.info('投诉建议功能开发中')
}

// 暴露刷新方法
defineExpose({
  refresh: fetchTrafficInfo
})

onMounted(() => {
  fetchTrafficInfo()
})
</script>

<style scoped lang="scss">
.traffic-balance-card {
  border: 2px solid #E6A23C;
  border-radius: 8px;
  
  :deep(.el-card__body) {
    padding: 16px 20px;
  }
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  
  .header-left {
    display: flex;
    align-items: center;
    gap: 12px;
    
    .balance-title {
      font-size: 14px;
      color: #606266;
    }
    
    .balance-value {
      font-size: 20px;
      font-weight: 600;
      color: #303133;
    }
  }
  
  .header-right {
    .percentage {
      font-size: 14px;
      color: #67C23A;
      font-weight: 500;
    }
  }
}

.progress-section {
  margin-bottom: 12px;
  
  .progress-info {
    margin-bottom: 6px;
    
    .used-text {
      font-size: 12px;
      color: #909399;
    }
  }
}

.action-buttons {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.tips {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #E6A23C;
  background: #FDF6EC;
  padding: 8px 12px;
  border-radius: 4px;
  
  .el-icon {
    font-size: 14px;
  }
}
</style>
