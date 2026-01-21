<template>
  <div class="login-log">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>登录日志</span>
        </div>
      </template>

      <!-- 筛选栏 -->
      <div class="filter-bar">
        <el-input
          v-model="filters.username"
          placeholder="用户名"
          clearable
          style="width: 150px"
          @keyup.enter="handleFilter"
          @clear="handleFilter"
        />
        <el-select
          v-model="filters.success"
          placeholder="登录状态"
          clearable
          style="width: 130px"
          @change="handleFilter"
        >
          <el-option label="成功" :value="true" />
          <el-option label="失败" :value="false" />
        </el-select>
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="YYYY-MM-DD"
          style="width: 260px"
          @change="handleDateChange"
        />
        <el-button type="primary" @click="handleFilter">
          <el-icon><Search /></el-icon>
          搜索
        </el-button>
        <el-button @click="resetFilters">
          <el-icon><Refresh /></el-icon>
          重置
        </el-button>
      </div>

      <!-- 登录日志表格 -->
      <el-table :data="logs" v-loading="loading" style="width: 100%">
        <el-table-column prop="username" label="用户名" width="150" />
        <el-table-column prop="success" label="登录状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.success ? 'success' : 'danger'" size="small">
              {{ row.success ? '成功' : '失败' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="ip_address" label="IP地址" width="140" />
        <el-table-column prop="user_agent" label="设备信息" min-width="200">
          <template #default="{ row }">
            <el-text truncated>{{ parseUserAgent(row.user_agent) }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="message" label="消息" min-width="150">
          <template #default="{ row }">
            <el-text truncated :type="row.success ? '' : 'danger'">
              {{ row.message || '-' }}
            </el-text>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="登录时间" width="170">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="80" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="viewDetail(row)">
              详情
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-wrapper" v-if="total > 0">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>

      <!-- 空状态 -->
      <el-empty v-if="!loading && logs.length === 0" description="暂无登录日志" />
    </el-card>

    <!-- 详情弹窗 -->
    <el-dialog v-model="detailDialogVisible" title="登录详情" width="600px">
      <el-descriptions :column="2" border v-if="currentLog">
        <el-descriptions-item label="用户名">
          {{ currentLog.username }}
        </el-descriptions-item>
        <el-descriptions-item label="登录状态">
          <el-tag :type="currentLog.success ? 'success' : 'danger'" size="small">
            {{ currentLog.success ? '成功' : '失败' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="用户ID" :span="2">
          {{ currentLog.user_id || '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="IP地址">
          {{ currentLog.ip_address || '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="登录时间">
          {{ formatDate(currentLog.created_at) }}
        </el-descriptions-item>
        <el-descriptions-item label="设备信息" :span="2">
          <div class="user-agent-display">
            {{ currentLog.user_agent || '-' }}
          </div>
        </el-descriptions-item>
        <el-descriptions-item label="消息" :span="2" v-if="currentLog.message">
          <el-text :type="currentLog.success ? '' : 'danger'">
            {{ currentLog.message }}
          </el-text>
        </el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Search, Refresh } from '@element-plus/icons-vue'
import { formatDateTime } from '@/utils/date'
import { auditApi, type LoginLog } from '@/api/audit'

// 状态
const loading = ref(false)
const logs = ref<LoginLog[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(20)
const detailDialogVisible = ref(false)
const currentLog = ref<LoginLog | null>(null)
const dateRange = ref<[string, string] | null>(null)

// 筛选条件
const filters = reactive({
  username: '',
  success: undefined as boolean | undefined,
  startTime: '',
  endTime: ''
})

// 格式化日期
function formatDate(dateStr: string): string {
  return formatDateTime(dateStr)
}

// 解析 User-Agent 为简短描述
function parseUserAgent(ua: string): string {
  if (!ua) return '-'
  
  // 简单解析浏览器和操作系统
  let browser = '未知浏览器'
  let os = '未知系统'
  
  // 检测浏览器
  if (ua.includes('Chrome') && !ua.includes('Edg')) {
    const match = ua.match(/Chrome\/(\d+)/)
    browser = match ? `Chrome ${match[1]}` : 'Chrome'
  } else if (ua.includes('Firefox')) {
    const match = ua.match(/Firefox\/(\d+)/)
    browser = match ? `Firefox ${match[1]}` : 'Firefox'
  } else if (ua.includes('Safari') && !ua.includes('Chrome')) {
    const match = ua.match(/Version\/(\d+)/)
    browser = match ? `Safari ${match[1]}` : 'Safari'
  } else if (ua.includes('Edg')) {
    const match = ua.match(/Edg\/(\d+)/)
    browser = match ? `Edge ${match[1]}` : 'Edge'
  }
  
  // 检测操作系统
  if (ua.includes('Windows NT 10')) {
    os = 'Windows 10/11'
  } else if (ua.includes('Windows NT 6.3')) {
    os = 'Windows 8.1'
  } else if (ua.includes('Windows NT 6.1')) {
    os = 'Windows 7'
  } else if (ua.includes('Mac OS X')) {
    os = 'macOS'
  } else if (ua.includes('Linux')) {
    os = 'Linux'
  } else if (ua.includes('Android')) {
    os = 'Android'
  } else if (ua.includes('iPhone') || ua.includes('iPad')) {
    os = 'iOS'
  }
  
  return `${browser} / ${os}`
}

// 加载登录日志
async function loadLogs() {
  loading.value = true
  try {
    const res = await auditApi.listLoginLogs({
      username: filters.username || undefined,
      success: filters.success,
      start_time: filters.startTime || undefined,
      end_time: filters.endTime || undefined,
      page: currentPage.value,
      per_page: pageSize.value
    })
    logs.value = res.data || []
    total.value = res.total || 0
  } catch (error: any) {
    ElMessage.error(error.message || '加载登录日志失败')
  } finally {
    loading.value = false
  }
}

// 处理日期范围变化
function handleDateChange(val: [string, string] | null) {
  if (val) {
    filters.startTime = val[0]
    filters.endTime = val[1]
  } else {
    filters.startTime = ''
    filters.endTime = ''
  }
}

// 处理筛选
function handleFilter() {
  currentPage.value = 1
  loadLogs()
}

// 重置筛选
function resetFilters() {
  filters.username = ''
  filters.success = undefined
  filters.startTime = ''
  filters.endTime = ''
  dateRange.value = null
  currentPage.value = 1
  loadLogs()
}

// 处理分页大小变化
function handleSizeChange(size: number) {
  pageSize.value = size
  currentPage.value = 1
  loadLogs()
}

// 处理页码变化
function handlePageChange(page: number) {
  currentPage.value = page
  loadLogs()
}

// 查看详情
function viewDetail(log: LoginLog) {
  currentLog.value = log
  detailDialogVisible.value = true
}

onMounted(() => {
  loadLogs()
})
</script>

<style scoped>
.login-log {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
  flex-wrap: wrap;
  align-items: center;
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 20px;
}

.user-agent-display {
  font-size: 12px;
  word-break: break-all;
  color: #606266;
}
</style>
