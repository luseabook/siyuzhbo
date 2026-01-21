<template>
  <div class="operation-log">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>操作日志</span>
        </div>
      </template>

      <!-- 筛选栏 -->
      <div class="filter-bar">
        <el-select
          v-model="filters.action"
          placeholder="操作类型"
          clearable
          style="width: 130px"
          @change="handleFilter"
        >
          <el-option
            v-for="(label, value) in ActionLabels"
            :key="value"
            :label="label"
            :value="value"
          />
        </el-select>
        <el-select
          v-model="filters.resource"
          placeholder="操作对象"
          clearable
          style="width: 130px"
          @change="handleFilter"
        >
          <el-option
            v-for="(label, value) in ResourceLabels"
            :key="value"
            :label="label"
            :value="value"
          />
        </el-select>
        <el-input
          v-model="filters.userId"
          placeholder="操作者ID"
          clearable
          style="width: 180px"
          @keyup.enter="handleFilter"
          @clear="handleFilter"
        />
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

      <!-- 操作日志表格 -->
      <el-table :data="logs" v-loading="loading" style="width: 100%">
        <el-table-column prop="action" label="操作类型" width="100">
          <template #default="{ row }">
            <el-tag :type="getActionTagType(row.action)" size="small">
              {{ getActionLabel(row.action) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="resource" label="操作对象" width="120">
          <template #default="{ row }">
            {{ getResourceLabel(row.resource) }}
          </template>
        </el-table-column>
        <el-table-column prop="resource_id" label="对象ID" width="180">
          <template #default="{ row }">
            <el-text truncated>{{ row.resource_id || '-' }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="username" label="操作者" width="120">
          <template #default="{ row }">
            {{ row.username || row.user_id || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="ip_address" label="IP地址" width="140" />
        <el-table-column prop="created_at" label="操作时间" width="170">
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
      <el-empty v-if="!loading && logs.length === 0" description="暂无操作日志" />
    </el-card>

    <!-- 详情弹窗 -->
    <el-dialog v-model="detailDialogVisible" title="操作详情" width="700px">
      <el-descriptions :column="2" border v-if="currentLog">
        <el-descriptions-item label="操作类型">
          <el-tag :type="getActionTagType(currentLog.action)" size="small">
            {{ getActionLabel(currentLog.action) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="操作对象">
          {{ getResourceLabel(currentLog.resource) }}
        </el-descriptions-item>
        <el-descriptions-item label="对象ID" :span="2">
          {{ currentLog.resource_id || '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="操作者">
          {{ currentLog.username || currentLog.user_id || '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="操作时间">
          {{ formatDate(currentLog.created_at) }}
        </el-descriptions-item>
        <el-descriptions-item label="IP地址" :span="2">
          {{ currentLog.ip_address || '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="操作详情" :span="2">
          <div class="details-display">
            <pre v-if="currentLog.details && Object.keys(currentLog.details).length > 0">{{ formatDetails(currentLog.details) }}</pre>
            <span v-else>-</span>
          </div>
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
import {
  auditApi,
  ActionLabels,
  ResourceLabels,
  type OperationLog
} from '@/api/audit'
import { formatDateTime } from '@/utils/date'

// 状态
const loading = ref(false)
const logs = ref<OperationLog[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(20)
const detailDialogVisible = ref(false)
const currentLog = ref<OperationLog | null>(null)
const dateRange = ref<[string, string] | null>(null)

// 筛选条件
const filters = reactive({
  action: '',
  resource: '',
  userId: '',
  startTime: '',
  endTime: ''
})

// 获取操作类型标签
function getActionLabel(action: string): string {
  return ActionLabels[action] || action || '-'
}

// 获取资源类型标签
function getResourceLabel(resource: string): string {
  return ResourceLabels[resource] || resource || '-'
}

// 获取操作类型标签颜色
function getActionTagType(action: string): string {
  const typeMap: Record<string, string> = {
    'create': 'success',
    'update': 'warning',
    'delete': 'danger',
    'login': 'primary',
    'logout': 'info',
    'approve': 'success',
    'disable': 'danger',
    'enable': 'success',
    'allocate': 'warning',
    'purchase': 'success',
    'recharge': 'success',
    'rollback': 'warning',
    'import': 'primary',
    'export': 'info'
  }
  return typeMap[action] || 'info'
}

// 格式化日期
function formatDate(dateStr: string): string {
  return formatDateTime(dateStr)
}

// 格式化详情
function formatDetails(details: Record<string, any>): string {
  if (!details) return ''
  try {
    return JSON.stringify(details, null, 2)
  } catch {
    return String(details)
  }
}

// 加载操作日志
async function loadLogs() {
  loading.value = true
  try {
    const res = await auditApi.listOperationLogs({
      action: filters.action || undefined,
      resource: filters.resource || undefined,
      user_id: filters.userId || undefined,
      start_time: filters.startTime || undefined,
      end_time: filters.endTime || undefined,
      page: currentPage.value,
      per_page: pageSize.value
    })
    logs.value = res.data || []
    total.value = res.total || 0
  } catch (error: any) {
    ElMessage.error(error.message || '加载操作日志失败')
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
  filters.action = ''
  filters.resource = ''
  filters.userId = ''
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
function viewDetail(log: OperationLog) {
  currentLog.value = log
  detailDialogVisible.value = true
}

onMounted(() => {
  loadLogs()
})
</script>

<style scoped>
.operation-log {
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

.details-display {
  max-height: 300px;
  overflow: auto;
  background: #f5f7fa;
  padding: 8px;
  border-radius: 4px;
}

.details-display pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-all;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
}
</style>
