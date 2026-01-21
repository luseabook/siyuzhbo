<template>
  <div class="complaint-dashboard-page">
    <div class="page-header">
      <h2>客诉统计仪表盘</h2>
      <div class="header-actions">
        <el-select v-model="dateRange" style="width: 120px" @change="handleDateRangeChange">
          <el-option label="最近7天" value="7" />
          <el-option label="最近14天" value="14" />
          <el-option label="最近30天" value="30" />
        </el-select>
        <el-button :icon="Refresh" @click="handleRefresh">刷新</el-button>
      </div>
    </div>

    <div v-loading="loading" class="dashboard-content">
      <!-- 统计卡片 - Requirements: 6.1, 6.3, 16.1, 16.4 -->
      <el-row :gutter="20" class="stat-row">
        <el-col :span="6">
          <StatisticsCard
            type="pending"
            icon="⚠️"
            label="待处理"
            :value="statistics.pending_count"
            description="需要及时处理"
            :clickable="true"
            @click="goToList('PENDING')"
          />
        </el-col>
        <el-col :span="6">
          <StatisticsCard
            type="risk"
            icon="🔴"
            label="SLA预警"
            :value="statistics.sla_at_risk_count"
            description="剩余时间不足4小时"
            :clickable="true"
            @click="goToList('at_risk')"
          />
        </el-col>
        <el-col :span="6">
          <StatisticsCard
            type="breached"
            icon="❌"
            label="SLA超时"
            :value="statistics.sla_breached_count"
            description="已超过处理时限"
            :clickable="true"
            @click="goToList('breached')"
          />
        </el-col>
        <el-col :span="6">
          <StatisticsCard
            type="compliance"
            icon="✅"
            label="合规率"
            :value="statistics.sla_compliance_rate"
            :is-percentage="true"
            :decimals="1"
            description="SLA达标比例"
            :show-progress="true"
            :progress-percentage="(statistics.sla_compliance_rate || 0) * 100"
            :progress-color="getComplianceColor(statistics.sla_compliance_rate)"
          />
        </el-col>
      </el-row>

      <!-- 图表区域 - Requirements: 6.5, 16.2, 16.3 -->
      <el-row :gutter="20" class="chart-row">
        <el-col :span="16">
          <TrendChart
            :title="`投诉趋势 (最近${dateRange}天)`"
            :data="statistics.trend_data || []"
            :height="300"
            series-name="投诉数"
          />
        </el-col>
        <el-col :span="8">
          <TypeDistributionChart
            title="投诉类型分布"
            :data="statistics.type_distribution || []"
            :height="300"
          />
        </el-col>
      </el-row>

      <!-- 处理效率和状态分布 -->
      <el-row :gutter="20" class="efficiency-row">
        <el-col :span="12">
          <el-card class="efficiency-card">
            <template #header>
              <span>处理效率</span>
            </template>
            <el-descriptions :column="2" border>
              <el-descriptions-item label="平均响应时间">
                <span class="metric-value">
                  {{ formatResponseTime(statistics.avg_response_time_h) }}
                </span>
              </el-descriptions-item>
              <el-descriptions-item label="SLA合规率">
                <el-progress
                  :percentage="(statistics.sla_compliance_rate || 0) * 100"
                  :color="getComplianceColor(statistics.sla_compliance_rate)"
                  :format="(p: number) => p.toFixed(1) + '%'"
                />
              </el-descriptions-item>
              <el-descriptions-item label="总投诉数">
                <span class="metric-value">{{ statistics.total_count }}</span>
              </el-descriptions-item>
              <el-descriptions-item label="已处理">
                <span class="metric-value success">{{ statistics.processed_count }}</span>
              </el-descriptions-item>
            </el-descriptions>
          </el-card>
        </el-col>
        <el-col :span="12">
          <el-card class="efficiency-card">
            <template #header>
              <span>状态分布</span>
            </template>
            <div class="status-distribution">
              <div class="status-item">
                <div class="status-header">
                  <span class="status-label">待处理</span>
                  <span class="status-count danger">{{ statistics.pending_count }}</span>
                </div>
                <el-progress
                  :percentage="getPercentage(statistics.pending_count)"
                  status="exception"
                  :stroke-width="10"
                />
              </div>
              <div class="status-item">
                <div class="status-header">
                  <span class="status-label">处理中</span>
                  <span class="status-count warning">{{ statistics.processing_count }}</span>
                </div>
                <el-progress
                  :percentage="getPercentage(statistics.processing_count)"
                  status="warning"
                  :stroke-width="10"
                />
              </div>
              <div class="status-item">
                <div class="status-header">
                  <span class="status-label">已处理</span>
                  <span class="status-count success">{{ statistics.processed_count }}</span>
                </div>
                <el-progress
                  :percentage="getPercentage(statistics.processed_count)"
                  status="success"
                  :stroke-width="10"
                />
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>

      <!-- 快速操作入口 -->
      <el-row :gutter="20" class="quick-actions-row">
        <el-col :span="24">
          <el-card class="quick-actions-card">
            <template #header>
              <span>快速操作</span>
            </template>
            <div class="quick-actions">
              <el-button type="primary" @click="goToList('')">
                <el-icon><List /></el-icon>
                查看全部投诉
              </el-button>
              <el-button type="warning" @click="goToList('PENDING')">
                <el-icon><Warning /></el-icon>
                处理待办投诉 ({{ statistics.pending_count }})
              </el-button>
              <el-button type="danger" @click="goToList('breached')">
                <el-icon><Timer /></el-icon>
                处理超时投诉 ({{ statistics.sla_breached_count }})
              </el-button>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * 客诉统计仪表盘页面
 * 
 * 功能：
 * - 展示投诉统计概览
 * - 展示投诉趋势图表
 * - 展示投诉类型分布
 * - 展示处理效率指标
 * - 支持快速跳转到投诉列表
 * 
 * Requirements: 16.1, 16.2, 16.3, 16.4
 */

import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Refresh, List, Warning, Timer } from '@element-plus/icons-vue'
import { useComplaintStore } from '@/store/complaint'
import type { ComplaintStatistics } from '@/api/complaint'
import { StatisticsCard, TrendChart, TypeDistributionChart } from '@/components/complaint'

const router = useRouter()
const complaintStore = useComplaintStore()

const loading = ref(false)
const dateRange = ref('7')

// 统计数据
const statistics = computed<ComplaintStatistics>(() => complaintStore.statistics || {
  total_count: 0,
  pending_count: 0,
  processing_count: 0,
  processed_count: 0,
  sla_at_risk_count: 0,
  sla_breached_count: 0,
  avg_response_time_h: 0,
  sla_compliance_rate: 0,
  trend_data: [],
  type_distribution: []
})

// 计算百分比
const getPercentage = (count: number): number => {
  const total = statistics.value.total_count
  if (!total) return 0
  return Math.round((count / total) * 100)
}

// 获取合规率颜色
const getComplianceColor = (rate: number): string => {
  if (rate >= 0.9) return '#67c23a'
  if (rate >= 0.7) return '#e6a23c'
  return '#f56c6c'
}

// 格式化响应时间
const formatResponseTime = (hours: number | undefined): string => {
  if (!hours) return '0 小时'
  if (hours < 1) {
    return `${Math.round(hours * 60)} 分钟`
  }
  return `${hours.toFixed(1)} 小时`
}

// 跳转到投诉列表
const goToList = (filter: string) => {
  const query: Record<string, string> = {}
  
  if (filter === 'PENDING') {
    query.status = 'PENDING'
  } else if (filter === 'at_risk') {
    query.sla_at_risk = 'true'
  } else if (filter === 'breached') {
    query.sla_breached = 'true'
  }
  
  router.push({ path: '/complaint', query })
}

// 日期范围变化
const handleDateRangeChange = () => {
  loadStatistics()
}

// 刷新数据
const handleRefresh = () => {
  loadStatistics()
}

// 加载统计数据
const loadStatistics = async () => {
  loading.value = true
  try {
    await complaintStore.fetchStatistics({ days: parseInt(dateRange.value) })
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadStatistics()
})
</script>

<style scoped lang="scss">
.complaint-dashboard-page {
  padding: 20px;
  background: #f5f7fa;
  min-height: calc(100vh - 60px);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;

  h2 {
    margin: 0;
    font-size: 20px;
    color: #303133;
  }

  .header-actions {
    display: flex;
    gap: 12px;
  }
}

.stat-row {
  margin-bottom: 20px;
}

.chart-row {
  margin-bottom: 20px;
}

.efficiency-row {
  margin-bottom: 20px;
}

.efficiency-card {
  height: 100%;

  :deep(.el-card__header) {
    padding: 16px 20px;
    font-weight: 500;
    color: #303133;
  }

  .metric-value {
    font-size: 16px;
    font-weight: 600;
    color: #303133;

    &.success {
      color: #67c23a;
    }
  }
}

.status-distribution {
  .status-item {
    margin-bottom: 20px;

    &:last-child {
      margin-bottom: 0;
    }

    .status-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 8px;
    }

    .status-label {
      font-size: 14px;
      color: #606266;
    }

    .status-count {
      font-size: 16px;
      font-weight: 600;

      &.danger {
        color: #f56c6c;
      }

      &.warning {
        color: #e6a23c;
      }

      &.success {
        color: #67c23a;
      }
    }
  }
}

.quick-actions-row {
  margin-bottom: 20px;
}

.quick-actions-card {
  :deep(.el-card__header) {
    padding: 16px 20px;
    font-weight: 500;
    color: #303133;
  }
}

.quick-actions {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;

  .el-button {
    display: flex;
    align-items: center;
    gap: 8px;
  }
}
</style>
