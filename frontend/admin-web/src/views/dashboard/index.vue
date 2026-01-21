<template>
  <div class="dashboard">
    <!-- 统计卡片 -->
    <el-row :gutter="16" class="stat-cards">
      <el-col :xs="12" :sm="6">
        <el-card class="stat-card tenant-card" shadow="hover">
          <div class="stat-icon">
            <el-icon :size="28"><User /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ stats.totalTenants }}</div>
            <div class="stat-label">租户总数</div>
            <div class="stat-detail">
              <span class="active">{{ stats.activeTenants }} 活跃</span>
              <span class="pending" v-if="stats.pendingTenants > 0">{{ stats.pendingTenants }} 待审</span>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6">
        <el-card class="stat-card traffic-card" shadow="hover">
          <div class="stat-icon">
            <el-icon :size="28"><Connection /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ formatTraffic(stats.totalTraffic) }}</div>
            <div class="stat-label">总流量 (GB)</div>
            <div class="stat-detail">
              <span>已分配 {{ formatTraffic(stats.allocatedTraffic) }} GB</span>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6">
        <el-card class="stat-card usage-card" shadow="hover">
          <div class="stat-icon">
            <el-icon :size="28"><DataLine /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ formatTraffic(stats.usedTraffic) }}</div>
            <div class="stat-label">已使用流量 (GB)</div>
            <div class="stat-detail">
              <span>剩余 {{ formatTraffic(stats.availableTraffic) }} GB</span>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6">
        <el-card class="stat-card today-card" shadow="hover">
          <div class="stat-icon">
            <el-icon :size="28"><Calendar /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ stats.todayNewTenants }}</div>
            <div class="stat-label">今日新增租户</div>
            <div class="stat-detail">
              <span>{{ currentDate }}</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 第二行：资源使用概览（流量、短信、OSS） -->
    <el-row :gutter="16" class="content-row">
      <el-col :xs="24" :sm="8">
        <el-card class="resource-card" shadow="hover">
          <template #header>
            <div class="card-header">
              <span><el-icon><Connection /></el-icon> 直播流量</span>
              <el-button type="primary" link size="small" @click="goToTraffic">详情</el-button>
            </div>
          </template>
          <div class="resource-content">
            <div class="resource-ring">
              <el-progress 
                type="dashboard" 
                :percentage="usagePercent" 
                :stroke-width="8"
                :color="getProgressColor(usagePercent)"
                :width="70"
              />
            </div>
            <div class="resource-stats">
              <div class="resource-stat">
                <span class="label">总量</span>
                <span class="value">{{ formatTraffic(stats.totalTraffic) }} GB</span>
              </div>
              <div class="resource-stat">
                <span class="label">已用</span>
                <span class="value used">{{ formatTraffic(stats.usedTraffic) }} GB</span>
              </div>
              <div class="resource-stat">
                <span class="label">剩余</span>
                <span class="value available">{{ formatTraffic(stats.availableTraffic) }} GB</span>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="8">
        <el-card class="resource-card" shadow="hover">
          <template #header>
            <div class="card-header">
              <span><el-icon><Message /></el-icon> 短信服务</span>
              <el-button type="primary" link size="small" @click="goToConfig">配置</el-button>
            </div>
          </template>
          <div class="resource-content">
            <div class="resource-ring">
              <el-progress 
                type="dashboard" 
                :percentage="resourceStats.sms.percent" 
                :stroke-width="8"
                :color="getProgressColor(resourceStats.sms.percent)"
                :width="70"
              />
            </div>
            <div class="resource-stats">
              <div class="resource-stat">
                <span class="label">总量</span>
                <span class="value">{{ resourceStats.sms.total.toLocaleString() }} 条</span>
              </div>
              <div class="resource-stat">
                <span class="label">已用</span>
                <span class="value used">{{ resourceStats.sms.used.toLocaleString() }} 条</span>
              </div>
              <div class="resource-stat">
                <span class="label">本月</span>
                <span class="value">{{ resourceStats.sms.thisMonth.toLocaleString() }} 条</span>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="8">
        <el-card class="resource-card" shadow="hover">
          <template #header>
            <div class="card-header">
              <span><el-icon><Box /></el-icon> OSS 存储</span>
              <el-button type="primary" link size="small" @click="goToConfig">配置</el-button>
            </div>
          </template>
          <div class="resource-content">
            <div class="resource-ring">
              <el-progress 
                type="dashboard" 
                :percentage="resourceStats.oss.percent" 
                :stroke-width="8"
                :color="getProgressColor(resourceStats.oss.percent)"
                :width="70"
              />
            </div>
            <div class="resource-stats">
              <div class="resource-stat">
                <span class="label">总量</span>
                <span class="value">{{ resourceStats.oss.total }} GB</span>
              </div>
              <div class="resource-stat">
                <span class="label">已用</span>
                <span class="value used">{{ resourceStats.oss.used }} GB</span>
              </div>
              <div class="resource-stat">
                <span class="label">文件数</span>
                <span class="value">{{ resourceStats.oss.files.toLocaleString() }}</span>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 第三行：系统状态 -->
    <el-row :gutter="16" class="content-row">
      <el-col :xs="24">
        <el-card class="health-card-wide" shadow="hover">
          <template #header>
            <div class="card-header">
              <span>系统状态</span>
              <el-tag :type="overallHealth === 'healthy' ? 'success' : 'warning'" size="small">
                {{ overallHealth === 'healthy' ? '全部正常' : '存在异常' }}
              </el-tag>
            </div>
          </template>
          <div class="health-grid">
            <div class="health-item-wide" v-for="(status, name) in systemHealth" :key="name">
              <div class="health-icon" :class="status">
                <el-icon :size="24">
                  <component :is="getHealthIcon(name)" />
                </el-icon>
              </div>
              <div class="health-info-wide">
                <div class="health-name">{{ getHealthName(name) }}</div>
                <div class="health-status" :class="status">{{ getHealthText(status) }}</div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 第三行：租户排行和快捷操作 -->
    <el-row :gutter="16" class="content-row">
      <el-col :xs="24" :lg="12">
        <el-card class="rank-card" shadow="hover">
          <template #header>
            <div class="card-header">
              <span>流量使用排行</span>
              <el-button type="primary" link @click="goToTenants">
                全部租户 <el-icon><ArrowRight /></el-icon>
              </el-button>
            </div>
          </template>
          <div class="rank-list" v-loading="rankLoading">
            <div class="rank-item" v-for="(item, index) in trafficRank" :key="item.tenantId">
              <div class="rank-index" :class="{ top: index < 3 }">{{ index + 1 }}</div>
              <div class="rank-info">
                <div class="rank-name">{{ item.tenantName }}</div>
                <el-progress 
                  :percentage="item.percent || 0" 
                  :stroke-width="8"
                  :show-text="false"
                  :color="getProgressColor(item.percent || 0)"
                />
              </div>
              <div class="rank-value">{{ formatTraffic(item.value) }} GB</div>
            </div>
            <el-empty v-if="!rankLoading && trafficRank.length === 0" description="暂无数据" :image-size="60" />
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :lg="12">
        <el-card class="quick-card" shadow="hover">
          <template #header>
            <span>快捷操作</span>
          </template>
          <div class="quick-actions">
            <div class="action-item" @click="goToTenants">
              <div class="action-icon tenant">
                <el-icon :size="24"><User /></el-icon>
              </div>
              <span>租户管理</span>
            </div>
            <div class="action-item" @click="goToTraffic">
              <div class="action-icon traffic">
                <el-icon :size="24"><Connection /></el-icon>
              </div>
              <span>流量管理</span>
            </div>
            <div class="action-item" @click="goToConfig">
              <div class="action-icon config">
                <el-icon :size="24"><Setting /></el-icon>
              </div>
              <span>系统配置</span>
            </div>
            <div class="action-item" @click="goToLive">
              <div class="action-icon live">
                <el-icon :size="24"><VideoCamera /></el-icon>
              </div>
              <span>直播配置</span>
            </div>
            <div class="action-item" @click="goToAdmins">
              <div class="action-icon admin">
                <el-icon :size="24"><UserFilled /></el-icon>
              </div>
              <span>管理员</span>
            </div>
            <div class="action-item" @click="goToAudit">
              <div class="action-icon audit">
                <el-icon :size="24"><Document /></el-icon>
              </div>
              <span>审计日志</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, markRaw } from 'vue'
import { useRouter } from 'vue-router'
import { 
  User, Connection, DataLine, Calendar, ArrowRight,
  Setting, VideoCamera, UserFilled, Document,
  Coin, Key, Box, Promotion, CircleCheck, Warning, Message
} from '@element-plus/icons-vue'
import { dashboardApi, type PlatformStats, type TenantRankItem, type SystemHealth, type ResourceStats } from '@/api/dashboard'

const router = useRouter()

// 状态
const loading = ref(true)
const rankLoading = ref(true)
const stats = ref<PlatformStats>({
  totalTenants: 0,
  activeTenants: 0,
  pendingTenants: 0,
  disabledTenants: 0,
  totalTraffic: 0,
  allocatedTraffic: 0,
  usedTraffic: 0,
  availableTraffic: 0,
  totalLiveRooms: 0,
  activeLiveRooms: 0,
  todayNewTenants: 0,
  todayTrafficUsed: 0
})
const trafficRank = ref<TenantRankItem[]>([])
const systemHealth = ref<SystemHealth>({
  database: 'healthy',
  redis: 'healthy',
  oss: 'healthy',
  live: 'healthy'
})

// 资源统计（短信、OSS）
const resourceStats = ref({
  sms: {
    total: 100000,      // 总短信条数
    used: 0,            // 已使用
    thisMonth: 0,       // 本月使用
    percent: 0          // 使用百分比
  },
  oss: {
    total: 500,         // 总存储 GB
    used: 0,            // 已使用 GB
    files: 0,           // 文件数量
    percent: 0          // 使用百分比
  }
})

// 计算属性
const currentDate = computed(() => {
  return new Date().toLocaleDateString('zh-CN', { month: 'long', day: 'numeric' })
})

const usagePercent = computed(() => {
  if (stats.value.totalTraffic === 0) return 0
  return Math.round((stats.value.usedTraffic / stats.value.totalTraffic) * 100)
})

const allocatedDash = computed(() => {
  const circumference = 2 * Math.PI * 50
  const percent = stats.value.totalTraffic > 0 
    ? stats.value.allocatedTraffic / stats.value.totalTraffic 
    : 0
  return `${circumference * percent} ${circumference}`
})

const usedDash = computed(() => {
  const circumference = 2 * Math.PI * 50
  const percent = stats.value.totalTraffic > 0 
    ? stats.value.usedTraffic / stats.value.totalTraffic 
    : 0
  return `${circumference * percent} ${circumference}`
})

const overallHealth = computed(() => {
  const values = Object.values(systemHealth.value)
  if (values.some(v => v === 'error')) return 'error'
  if (values.some(v => v === 'warning')) return 'warning'
  return 'healthy'
})

// 方法
function formatTraffic(value: number): string {
  if (value >= 1000) {
    return (value / 1000).toFixed(1)
  }
  return value.toFixed(1)
}

function getProgressColor(percent: number): string {
  if (percent >= 90) return '#F56C6C'
  if (percent >= 70) return '#E6A23C'
  return '#409EFF'
}

function getHealthColor(status: string): string {
  switch (status) {
    case 'healthy': return '#67C23A'
    case 'warning': return '#E6A23C'
    case 'error': return '#F56C6C'
    default: return '#909399'
  }
}

function getHealthType(status: string): 'success' | 'warning' | 'danger' | 'info' {
  switch (status) {
    case 'healthy': return 'success'
    case 'warning': return 'warning'
    case 'error': return 'danger'
    default: return 'info'
  }
}

function getHealthText(status: string): string {
  switch (status) {
    case 'healthy': return '正常'
    case 'warning': return '警告'
    case 'error': return '异常'
    default: return '未知'
  }
}

function getHealthName(name: string): string {
  const names: Record<string, string> = {
    database: '数据库',
    redis: 'Redis 缓存',
    oss: '对象存储',
    live: '直播服务'
  }
  return names[name] || name
}

function getHealthIcon(name: string) {
  const icons: Record<string, any> = {
    database: markRaw(Coin),
    redis: markRaw(Key),
    oss: markRaw(Box),
    live: markRaw(Promotion)
  }
  return icons[name] || markRaw(CircleCheck)
}

// 导航
function goToTenants() { router.push('/tenant/list') }
function goToTraffic() { router.push('/resource/traffic') }
function goToConfig() { router.push('/system/config') }
function goToLive() { router.push('/live/aliyun') }
function goToAdmins() { router.push('/permission/admin') }
function goToAudit() { router.push('/audit/operation') }

// 加载数据
async function loadData() {
  loading.value = true
  try {
    const [statsData, healthData, resourceData] = await Promise.all([
      dashboardApi.getStats(),
      dashboardApi.getSystemHealth(),
      dashboardApi.getResourceStats()
    ])
    stats.value = statsData
    systemHealth.value = healthData
    // 更新资源统计
    resourceStats.value = {
      sms: {
        total: resourceData.sms.total,
        used: resourceData.sms.used,
        thisMonth: resourceData.sms.this_month,
        percent: resourceData.sms.percent
      },
      oss: {
        total: resourceData.oss.total,
        used: resourceData.oss.used,
        files: resourceData.oss.files,
        percent: resourceData.oss.percent
      }
    }
  } catch (error) {
    console.error('Failed to load dashboard data:', error)
  } finally {
    loading.value = false
  }
}

async function loadRank() {
  rankLoading.value = true
  try {
    trafficRank.value = await dashboardApi.getTrafficRank()
  } catch (error) {
    console.error('Failed to load traffic rank:', error)
  } finally {
    rankLoading.value = false
  }
}

onMounted(() => {
  loadData()
  loadRank()
})
</script>


<style scoped>
.dashboard {
  padding: 20px;
  background: #f5f7fa;
  min-height: calc(100vh - 60px);
}

/* 统计卡片 */
.stat-cards {
  margin-bottom: 16px;
}

.stat-card {
  border-radius: 8px;
  overflow: hidden;
}

.stat-card :deep(.el-card__body) {
  display: flex;
  align-items: center;
  padding: 20px;
}

.stat-icon {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 16px;
  flex-shrink: 0;
}

.tenant-card .stat-icon { background: linear-gradient(135deg, #409EFF 0%, #66b1ff 100%); color: white; }
.traffic-card .stat-icon { background: linear-gradient(135deg, #67C23A 0%, #85ce61 100%); color: white; }
.usage-card .stat-icon { background: linear-gradient(135deg, #E6A23C 0%, #ebb563 100%); color: white; }
.today-card .stat-icon { background: linear-gradient(135deg, #F56C6C 0%, #f78989 100%); color: white; }

.stat-content {
  flex: 1;
  min-width: 0;
}

.stat-value {
  font-size: 28px;
  font-weight: 600;
  color: #303133;
  line-height: 1.2;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 4px;
}

.stat-detail {
  font-size: 12px;
  color: #606266;
  margin-top: 8px;
}

.stat-detail .active { color: #67C23A; margin-right: 8px; }
.stat-detail .pending { color: #E6A23C; }

/* 内容行 */
.content-row {
  margin-bottom: 16px;
}

/* 卡片头部 */
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

/* 流量概览 */
.chart-card :deep(.el-card__body) {
  padding: 20px;
}

.traffic-overview {
  display: flex;
  align-items: center;
  gap: 40px;
}

.traffic-chart {
  flex-shrink: 0;
}

.progress-ring {
  position: relative;
  width: 160px;
  height: 160px;
}

.progress-ring svg {
  transform: rotate(-90deg);
  width: 100%;
  height: 100%;
}

.progress-ring circle {
  fill: none;
  stroke-width: 12;
  stroke-linecap: round;
}

.progress-ring .bg {
  stroke: #f0f2f5;
}

.progress-ring .progress.allocated {
  stroke: #409EFF;
}

.progress-ring .progress.used {
  stroke: #67C23A;
}

.ring-center {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
}

.ring-center .percent {
  font-size: 28px;
  font-weight: 600;
  color: #303133;
}

.ring-center .label {
  font-size: 12px;
  color: #909399;
}

.traffic-legend {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
}

.legend-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.legend-item .dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  flex-shrink: 0;
}

.legend-item .dot.total { background: #909399; }
.legend-item .dot.allocated { background: #409EFF; }
.legend-item .dot.used { background: #67C23A; }
.legend-item .dot.available { background: #E6A23C; }

.legend-item .name {
  color: #606266;
  font-size: 14px;
}

.legend-item .value {
  margin-left: auto;
  font-weight: 500;
  color: #303133;
}

/* 系统状态 */
.health-card :deep(.el-card__body) {
  padding: 16px 20px;
}

.health-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.health-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.health-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.health-name {
  font-size: 14px;
  color: #606266;
}

/* 资源卡片 */
.resource-card {
  height: 100%;
}

.resource-card :deep(.el-card__header) {
  padding: 12px 16px;
}

.resource-card :deep(.el-card__body) {
  padding: 16px;
}

.resource-card .card-header {
  font-size: 14px;
}

.resource-card .card-header .el-icon {
  margin-right: 6px;
  vertical-align: middle;
}

.resource-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.resource-ring {
  flex: 0 0 70px;
}

.resource-stats {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.resource-stat {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 13px;
}

.resource-stat .label {
  color: #909399;
  flex-shrink: 0;
}

.resource-stat .value {
  color: #303133;
  font-weight: 500;
  text-align: right;
}

.resource-stat .value.used {
  color: #E6A23C;
}

.resource-stat .value.available {
  color: #67C23A;
}

/* 系统状态横向布局 */
.health-card-wide :deep(.el-card__body) {
  padding: 16px 20px;
}

.health-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}

.health-item-wide {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  background: #f9fafb;
  border-radius: 8px;
}

.health-icon {
  width: 44px;
  height: 44px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
}

.health-icon.healthy {
  background: linear-gradient(135deg, #67C23A 0%, #85ce61 100%);
}

.health-icon.warning {
  background: linear-gradient(135deg, #E6A23C 0%, #ebb563 100%);
}

.health-icon.error {
  background: linear-gradient(135deg, #F56C6C 0%, #f78989 100%);
}

.health-info-wide {
  flex: 1;
}

.health-info-wide .health-name {
  font-size: 14px;
  color: #606266;
  margin-bottom: 4px;
}

.health-info-wide .health-status {
  font-size: 13px;
  font-weight: 500;
}

.health-info-wide .health-status.healthy {
  color: #67C23A;
}

.health-info-wide .health-status.warning {
  color: #E6A23C;
}

.health-info-wide .health-status.error {
  color: #F56C6C;
}

/* 排行榜 */
.rank-card :deep(.el-card__body) {
  padding: 16px 20px;
}

.rank-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-height: 200px;
}

.rank-item {
  display: flex;
  align-items: center;
  gap: 12px;
}

.rank-index {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: #f0f2f5;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 500;
  color: #909399;
  flex-shrink: 0;
}

.rank-index.top {
  background: linear-gradient(135deg, #409EFF 0%, #66b1ff 100%);
  color: white;
}

.rank-info {
  flex: 1;
  min-width: 0;
}

.rank-name {
  font-size: 14px;
  color: #303133;
  margin-bottom: 6px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.rank-value {
  font-size: 14px;
  font-weight: 500;
  color: #409EFF;
  flex-shrink: 0;
}

/* 快捷操作 */
.quick-card :deep(.el-card__body) {
  padding: 20px;
}

.quick-actions {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}

.action-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 16px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s;
}

.action-item:hover {
  background: #f5f7fa;
}

.action-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
}

.action-icon.tenant { background: linear-gradient(135deg, #409EFF 0%, #66b1ff 100%); }
.action-icon.traffic { background: linear-gradient(135deg, #67C23A 0%, #85ce61 100%); }
.action-icon.config { background: linear-gradient(135deg, #909399 0%, #a6a9ad 100%); }
.action-icon.live { background: linear-gradient(135deg, #F56C6C 0%, #f78989 100%); }
.action-icon.admin { background: linear-gradient(135deg, #E6A23C 0%, #ebb563 100%); }
.action-icon.audit { background: linear-gradient(135deg, #9B59B6 0%, #a569bd 100%); }

.action-item span {
  font-size: 13px;
  color: #606266;
}

/* 响应式 */
@media (max-width: 992px) {
  .health-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 768px) {
  .traffic-overview {
    flex-direction: column;
  }
  
  .traffic-legend {
    grid-template-columns: repeat(2, 1fr);
    width: 100%;
  }
  
  .quick-actions {
    grid-template-columns: repeat(2, 1fr);
  }
  
  .health-grid {
    grid-template-columns: 1fr;
  }
  
  .resource-content {
    flex-direction: column;
    text-align: center;
  }
  
  .resource-stats {
    width: 100%;
  }
}
</style>
