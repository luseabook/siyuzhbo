<template>
  <div class="distribution-rank">
    <div class="rank-header">
      <h4>{{ title }}</h4>
      <el-radio-group v-model="currentType" size="small" @change="handleTypeChange">
        <el-radio-button value="commission">佣金</el-radio-button>
        <el-radio-button value="orders">订单</el-radio-button>
        <el-radio-button value="sales">销售额</el-radio-button>
        <el-radio-button value="team">团队</el-radio-button>
      </el-radio-group>
    </div>
    
    <div class="rank-list" v-loading="loading">
      <div
        v-for="item in items"
        :key="item.promoter_id"
        class="rank-item"
      >
        <div class="rank-badge" :class="getRankClass(item.rank)">
          {{ item.rank }}
        </div>
        <el-avatar :src="item.promoter_avatar" :size="40">
          <el-icon><User /></el-icon>
        </el-avatar>
        <div class="rank-info">
          <div class="rank-name">{{ item.promoter_name }}</div>
          <div class="rank-level">
            <el-tag size="small" type="info">{{ item.level_name || '普通推广员' }}</el-tag>
          </div>
        </div>
        <div class="rank-value">
          <span class="value">{{ formatValue(item.value) }}</span>
          <span class="unit">{{ getUnit() }}</span>
        </div>
      </div>
      
      <el-empty v-if="!loading && items.length === 0" description="暂无排行数据" :image-size="60" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { User } from '@element-plus/icons-vue'
import {
  getDistributionRank,
  type DistributionRankType,
  type DistributionRankItem
} from '@/api/distribution'

interface Props {
  title?: string
  type?: DistributionRankType
  limit?: number
  startDate?: string
  endDate?: string
}

const props = withDefaults(defineProps<Props>(), {
  title: '分销排行榜',
  type: 'commission',
  limit: 10
})

const emit = defineEmits<{
  (e: 'type-change', type: DistributionRankType): void
}>()

const loading = ref(false)
const items = ref<DistributionRankItem[]>([])
const currentType = ref<DistributionRankType>(props.type)

// Watch for prop changes
watch(() => props.type, (newType) => {
  currentType.value = newType
})

watch(() => [props.startDate, props.endDate], () => {
  loadRank()
})

// Load rank data
async function loadRank() {
  loading.value = true
  try {
    const res = await getDistributionRank({
      type: currentType.value,
      limit: props.limit,
      start_date: props.startDate,
      end_date: props.endDate
    })
    items.value = res.items || []
  } catch (error) {
    console.error('Failed to load distribution rank:', error)
    items.value = []
  } finally {
    loading.value = false
  }
}

// Handle type change
function handleTypeChange(type: DistributionRankType) {
  emit('type-change', type)
  loadRank()
}

// Get rank class for styling
function getRankClass(rank: number): string {
  if (rank === 1) return 'gold'
  if (rank === 2) return 'silver'
  if (rank === 3) return 'bronze'
  return ''
}

// Format value based on type
function formatValue(value: number | string | undefined | null): string {
  const num = typeof value === 'string' ? parseFloat(value) : (value || 0)
  if (isNaN(num)) return '0'
  
  if (currentType.value === 'commission' || currentType.value === 'sales') {
    return '¥' + num.toFixed(2)
  }
  return Math.floor(num).toString()
}

// Get unit based on type
function getUnit(): string {
  switch (currentType.value) {
    case 'commission':
      return '佣金'
    case 'orders':
      return '单'
    case 'sales':
      return '销售额'
    case 'team':
      return '人'
    default:
      return ''
  }
}

// Expose refresh method
defineExpose({
  refresh: loadRank
})

onMounted(() => {
  loadRank()
})
</script>

<style scoped>
.distribution-rank {
  background: var(--el-bg-color);
  border-radius: 8px;
  border: 1px solid var(--el-border-color-lighter);
  padding: 16px;
}

.rank-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.rank-header h4 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.rank-list {
  min-height: 200px;
}

.rank-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.rank-item:last-child {
  border-bottom: none;
}

.rank-badge {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: var(--el-fill-color);
  font-size: 12px;
  font-weight: 600;
  color: var(--el-text-color-secondary);
}

.rank-badge.gold {
  background: linear-gradient(135deg, #FFD700 0%, #FFA500 100%);
  color: white;
}

.rank-badge.silver {
  background: linear-gradient(135deg, #C0C0C0 0%, #A8A8A8 100%);
  color: white;
}

.rank-badge.bronze {
  background: linear-gradient(135deg, #CD7F32 0%, #B87333 100%);
  color: white;
}

.rank-info {
  flex: 1;
  min-width: 0;
}

.rank-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rank-level {
  margin-top: 4px;
}

.rank-value {
  text-align: right;
}

.rank-value .value {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-color-primary);
}

.rank-value .unit {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-left: 4px;
}
</style>
