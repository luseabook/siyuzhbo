<template>
  <div class="operation-log-page">
    <div class="page-header">
      <h2>操作日志</h2>
      <p class="page-desc">记录管理员的所有操作行为，用于安全审计和问题追溯</p>
    </div>

    <!-- 筛选区 -->
    <el-card class="filter-card" shadow="never">
      <el-form :model="filter" inline>
        <el-form-item label="操作模块">
          <el-select v-model="filter.module" placeholder="全部模块" clearable style="width: 140px">
            <el-option
              v-for="m in modules"
              :key="m.value"
              :label="m.label"
              :value="m.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="操作类型">
          <el-select v-model="filter.action" placeholder="全部类型" clearable style="width: 120px">
            <el-option label="新增" value="CREATE" />
            <el-option label="更新" value="UPDATE" />
            <el-option label="删除" value="DELETE" />
            <el-option label="导出" value="EXPORT" />
            <el-option label="登录" value="LOGIN" />
            <el-option label="其他" value="OTHER" />
          </el-select>
        </el-form-item>
        <el-form-item label="操作人">
          <el-input v-model="filter.operator_name" placeholder="输入操作人名称" clearable style="width: 140px" />
        </el-form-item>
        <el-form-item label="关键词">
          <el-input v-model="filter.keyword" placeholder="搜索操作内容" clearable style="width: 160px" />
        </el-form-item>
        <el-form-item label="时间范围">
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
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 日志表格 -->
    <el-card shadow="never" class="table-card">
      <el-table :data="logList" v-loading="loading" stripe style="width: 100%">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="created_at" label="操作时间" width="170">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="operator_name" label="操作人" width="100" />
        <el-table-column prop="module" label="模块" width="100">
          <template #default="{ row }">
            <el-tag size="small" :type="getModuleTagType(row.module)">
              {{ getModuleLabel(row.module) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="action" label="操作" width="80">
          <template #default="{ row }">
            <el-tag size="small" :type="getActionTagType(row.action)" effect="plain">
              {{ getActionLabel(row.action) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="summary" label="操作描述" min-width="200" show-overflow-tooltip />
        <el-table-column prop="target_id" label="目标ID" width="120" show-overflow-tooltip />
        <el-table-column prop="ip" label="IP地址" width="130" />
        <el-table-column label="操作" width="80" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="showDetail(row)">详情</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-wrap">
        <el-pagination
          v-model:current-page="filter.page"
          v-model:page-size="filter.per_page"
          :total="total"
          :page-sizes="[20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @current-change="loadLogs"
          @size-change="loadLogs"
        />
      </div>
    </el-card>

    <!-- 详情抽屉 -->
    <el-drawer v-model="detailVisible" title="操作详情" size="500px">
      <template v-if="currentLog">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="操作ID">{{ currentLog.id }}</el-descriptions-item>
          <el-descriptions-item label="操作时间">{{ formatDate(currentLog.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="操作人">{{ currentLog.operator_name }}</el-descriptions-item>
          <el-descriptions-item label="操作模块">{{ getModuleLabel(currentLog.module) }}</el-descriptions-item>
          <el-descriptions-item label="操作类型">{{ getActionLabel(currentLog.action) }}</el-descriptions-item>
          <el-descriptions-item label="操作描述">{{ currentLog.summary }}</el-descriptions-item>
          <el-descriptions-item label="目标类型">{{ currentLog.target_type || '-' }}</el-descriptions-item>
          <el-descriptions-item label="目标ID">{{ currentLog.target_id || '-' }}</el-descriptions-item>
          <el-descriptions-item label="IP地址">{{ currentLog.ip }}</el-descriptions-item>
          <el-descriptions-item label="UA">
            <span class="detail-ua">{{ currentLog.user_agent || '-' }}</span>
          </el-descriptions-item>
        </el-descriptions>

        <div v-if="currentLog.detail && Object.keys(currentLog.detail).length > 0" class="detail-json-section">
          <h4>变更详情</h4>
          <pre class="detail-json">{{ JSON.stringify(currentLog.detail, null, 2) }}</pre>
        </div>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getOperationLogs, getOperationLogModules } from '@/api/operation-log'
import type { OperationLog, OperationLogFilter, ModuleOption } from '@/api/operation-log'

const loading = ref(false)
const logList = ref<OperationLog[]>([])
const total = ref(0)
const modules = ref<ModuleOption[]>([])
const dateRange = ref<string[]>([])
const detailVisible = ref(false)
const currentLog = ref<OperationLog | null>(null)

const filter = ref<OperationLogFilter>({
  module: '',
  action: '',
  operator_name: '',
  keyword: '',
  start_date: '',
  end_date: '',
  page: 1,
  per_page: 20
})

function formatDate(dateStr: string) {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return d.toLocaleString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

const moduleMap: Record<string, string> = {
  product: '商品管理', order: '订单管理', user: '用户管理',
  marketing: '营销活动', live: '直播管理', distribution: '分销管理',
  finance: '财务管理', content: '内容管理', setting: '系统设置',
  diy: '店铺装修', export: '数据导出', auth: '登录认证'
}

const actionMap: Record<string, string> = {
  CREATE: '新增', UPDATE: '更新', DELETE: '删除', EXPORT: '导出', LOGIN: '登录', OTHER: '其他'
}

function getModuleLabel(module: string) {
  return moduleMap[module] || module
}

function getActionLabel(action: string) {
  return actionMap[action] || action
}

function getModuleTagType(module: string): '' | 'success' | 'warning' | 'danger' | 'info' {
  const map: Record<string, '' | 'success' | 'warning' | 'danger' | 'info'> = {
    product: '', order: 'warning', user: 'success',
    marketing: 'danger', live: '', finance: 'warning',
    setting: 'info', auth: 'danger'
  }
  return map[module] || 'info'
}

function getActionTagType(action: string): '' | 'success' | 'warning' | 'danger' | 'info' {
  const map: Record<string, '' | 'success' | 'warning' | 'danger' | 'info'> = {
    CREATE: 'success', UPDATE: 'warning', DELETE: 'danger', EXPORT: 'info', LOGIN: ''
  }
  return map[action] || 'info'
}

function handleDateChange(val: string[] | null) {
  if (val && val.length === 2) {
    filter.value.start_date = val[0]
    filter.value.end_date = val[1]
  } else {
    filter.value.start_date = ''
    filter.value.end_date = ''
  }
}

function handleSearch() {
  filter.value.page = 1
  loadLogs()
}

function handleReset() {
  filter.value = { module: '', action: '', operator_name: '', keyword: '', start_date: '', end_date: '', page: 1, per_page: 20 }
  dateRange.value = []
  loadLogs()
}

function showDetail(log: OperationLog) {
  currentLog.value = log
  detailVisible.value = true
}

async function loadLogs() {
  loading.value = true
  try {
    const res = await getOperationLogs(filter.value)
    logList.value = res.data || []
    total.value = res.total || 0
  } catch {
    logList.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

async function loadModules() {
  try {
    const res = await getOperationLogModules()
    modules.value = res || []
  } catch {
    modules.value = []
  }
}

onMounted(() => {
  loadLogs()
  loadModules()
})
</script>

<style scoped lang="scss">
.operation-log-page {
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
  h2 { margin: 0 0 4px; font-size: 20px; color: #303133; }
  .page-desc { margin: 0; font-size: 13px; color: #909399; }
}

.filter-card {
  margin-bottom: 16px;
  :deep(.el-card__body) { padding: 16px 16px 0; }
}

.table-card {
  :deep(.el-card__body) { padding: 0; }
}

.pagination-wrap {
  padding: 16px;
  display: flex;
  justify-content: flex-end;
}

.detail-ua {
  font-size: 12px;
  color: #909399;
  word-break: break-all;
}

.detail-json-section {
  margin-top: 20px;
  h4 { margin: 0 0 8px; font-size: 14px; color: #303133; }
}

.detail-json {
  background: #f5f7fa;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  padding: 12px;
  font-size: 12px;
  color: #606266;
  max-height: 400px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
