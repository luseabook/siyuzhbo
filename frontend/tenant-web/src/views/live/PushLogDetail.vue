<template>
  <div class="push-log-detail">
    <el-page-header @back="goBack" class="page-header">
      <template #content>
        <span class="page-title">推流日志详情</span>
      </template>
      <template #extra>
        <el-button @click="goBack">返回列表</el-button>
      </template>
    </el-page-header>

    <div class="detail-content" v-loading="loading">
      <!-- Basic Info Card -->
      <el-card class="info-card" shadow="hover">
        <template #header>
          <div class="card-header">
            <span>基本信息</span>
            <el-tag :type="getStatusType(pushLog?.status)" v-if="pushLog">
              {{ getStatusLabel(pushLog.status) }}
            </el-tag>
          </div>
        </template>
        
        <el-descriptions :column="2" border v-if="pushLog">
          <el-descriptions-item label="日志ID" :span="2">
            <code class="log-id">{{ pushLog.id }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="直播间">
            {{ pushLog.room_name || pushLog.room_id }}
          </el-descriptions-item>
          <el-descriptions-item label="流名称">
            <code>{{ pushLog.stream_name || '-' }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="推流URL" :span="2">
            <div class="url-container">
              <code class="push-url">{{ pushLog.push_url }}</code>
              <el-button type="primary" link size="small" @click="copyUrl(pushLog.push_url)">
                <el-icon><CopyDocument /></el-icon>
                复制
              </el-button>
            </div>
          </el-descriptions-item>
          <el-descriptions-item label="过期时间">
            {{ formatDate(pushLog.expire_time) }}
          </el-descriptions-item>
          <el-descriptions-item label="使用时间">
            {{ pushLog.used_at ? formatDate(pushLog.used_at) : '-' }}
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">
            {{ formatDate(pushLog.created_at) }}
          </el-descriptions-item>
        </el-descriptions>
        
        <el-empty v-else-if="!loading" description="未找到推流日志" />
      </el-card>

      <!-- Traffic Detail Card - Requirements: 9.2 -->
      <TrafficDetailCard 
        v-if="pushLog" 
        :traffic-data="pushLog" 
        class="traffic-card"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { CopyDocument } from '@element-plus/icons-vue'
import { TrafficDetailCard } from '@/components/live'
import type { PushURLLog } from '@/api/live'

const route = useRoute()
const router = useRouter()

// State
const loading = ref(false)
const pushLog = ref<PushURLLog | null>(null)

// Get log ID from route
const logId = route.params.id as string

// Load push log detail
async function loadPushLog() {
  if (!logId) {
    ElMessage.error('缺少日志ID')
    return
  }
  
  loading.value = true
  try {
    // Note: This API endpoint may need to be implemented
    // For now, we'll use the data passed via route state or fetch from list
    const stateData = history.state?.pushLog
    if (stateData) {
      pushLog.value = stateData
    } else {
      // Fallback: Could implement a getPushURLLog(id) API
      ElMessage.warning('请从推流日志列表进入详情页')
      router.push('/live/push-logs')
    }
  } catch (error: any) {
    console.error('Failed to load push log:', error)
    ElMessage.error(error.response?.data?.msg || '加载推流日志失败')
  } finally {
    loading.value = false
  }
}

// Navigation
function goBack() {
  router.push('/live/push-logs')
}

// Copy URL
function copyUrl(url: string) {
  navigator.clipboard.writeText(url).then(() => {
    ElMessage.success('URL已复制到剪贴板')
  }).catch(() => {
    ElMessage.error('复制失败')
  })
}

// Helper functions
function getStatusType(status?: string): 'success' | 'warning' | 'info' | 'danger' {
  const types: Record<string, 'success' | 'warning' | 'info' | 'danger'> = {
    generated: 'info',
    used: 'success',
    expired: 'warning',
    invalidated: 'danger'
  }
  return types[status || ''] || 'info'
}

function getStatusLabel(status?: string): string {
  const labels: Record<string, string> = {
    generated: '已生成',
    used: '使用中',
    expired: '已过期',
    invalidated: '已失效'
  }
  return labels[status || ''] || status || '-'
}

function formatDate(dateStr?: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

// Initialize
onMounted(() => {
  loadPushLog()
})
</script>

<style scoped>
.push-log-detail {
  padding: 20px;
  background: #f5f7fa;
  min-height: calc(100vh - 60px);
}

.page-header {
  margin-bottom: 20px;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
}

.detail-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.info-card {
  border-radius: 8px;
}

.info-card :deep(.el-card__header) {
  padding: 12px 16px;
  background: #f5f7fa;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 15px;
  font-weight: 500;
}

.log-id {
  font-family: monospace;
  font-size: 13px;
  background: #f0f2f5;
  padding: 4px 8px;
  border-radius: 4px;
}

.url-container {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.push-url {
  flex: 1;
  word-break: break-all;
  background: #f0f2f5;
  padding: 8px 12px;
  border-radius: 4px;
  font-size: 12px;
  line-height: 1.5;
}

.traffic-card {
  /* TrafficDetailCard styling */
}

/* Responsive */
@media (max-width: 768px) {
  .push-log-detail {
    padding: 12px;
  }
  
  :deep(.el-descriptions) {
    --el-descriptions-item-bordered-label-background: #fafafa;
  }
}
</style>
