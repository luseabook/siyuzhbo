<template>
  <div class="rebind-log-page">
    <!-- 搜索筛选区 -->
    <el-card class="search-card" shadow="never">
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="操作类型">
          <el-select v-model="searchForm.operation_type" placeholder="全部类型" clearable style="width: 150px">
            <el-option label="客户换绑" value="rebind_customer" />
            <el-option label="客户清除" value="clear_customer" />
            <el-option label="推广员换绑" value="rebind_promoter" />
            <el-option label="推广员清除" value="clear_promoter" />
          </el-select>
        </el-form-item>
        <el-form-item label="操作时间">
          <el-date-picker v-model="searchForm.dateRange" type="daterange" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" style="width: 240px" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
          <el-button @click="handleReset">重置</el-button>
          <el-button type="success" @click="handleExport" :loading="exporting">导出Excel</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 日志列表 -->
    <el-card shadow="never">
      <el-table :data="logList" v-loading="loading">
        <el-table-column label="操作时间" prop="created_at" width="180">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作人" prop="operator_name" width="120" />
        <el-table-column label="操作类型" prop="operation_type" width="120">
          <template #default="{ row }">
            <el-tag :type="getOperationTypeTag(row.operation_type)" size="small">
              {{ getOperationTypeName(row.operation_type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="原推广员" prop="old_value" min-width="120">
          <template #default="{ row }">
            <span v-if="row.old_value">{{ row.old_value }}</span>
            <span v-else style="color: #999">-</span>
          </template>
        </el-table-column>
        <el-table-column label="新推广员" prop="new_value" min-width="120">
          <template #default="{ row }">
            <span v-if="row.new_value">{{ row.new_value }}</span>
            <span v-else style="color: #999">-</span>
          </template>
        </el-table-column>
        <el-table-column label="影响人数" prop="affected_count" width="100">
          <template #default="{ row }">
            {{ row.affected_count }}人
          </template>
        </el-table-column>
        <el-table-column label="备注" prop="remark" min-width="150">
          <template #default="{ row }">
            <span v-if="row.remark">{{ row.remark }}</span>
            <span v-else style="color: #999">-</span>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-wrapper">
        <el-pagination v-model:current-page="pagination.page" v-model:page-size="pagination.pageSize" :total="pagination.total" :page-sizes="[10, 20, 50, 100]" layout="total, sizes, prev, pager, next, jumper" @size-change="fetchLogList" @current-change="fetchLogList" />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import request from '@/utils/request'

interface RebindLog {
  id: string
  operation_type: string
  operator_id: string
  operator_name: string
  target_ids: string[]
  old_value: string
  new_value: string
  affected_count: number
  remark: string
  created_at: string
}

interface ExportRow {
  operation_time: string
  operator_name: string
  operation_type: string
  old_promoter: string
  new_promoter: string
  affected_count: number
  affected_user_ids: string
  remark: string
}

const loading = ref(false)
const exporting = ref(false)
const logList = ref<RebindLog[]>([])

const searchForm = reactive({
  operation_type: '',
  dateRange: [] as string[]
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

onMounted(() => {
  fetchLogList()
})

async function fetchLogList() {
  loading.value = true
  try {
    const params: any = {
      page: pagination.page,
      page_size: pagination.pageSize
    }
    if (searchForm.operation_type) params.operation_type = searchForm.operation_type
    if (searchForm.dateRange?.length === 2) {
      params.start_time = searchForm.dateRange[0]
      params.end_time = searchForm.dateRange[1]
    }

    const res = await request.get('/distribution/rebind-logs', { params })
    logList.value = res.data?.list || []
    pagination.total = res.data?.total || 0
  } catch (error: any) {
    ElMessage.error(error.message || '获取日志列表失败')
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  pagination.page = 1
  fetchLogList()
}

function handleReset() {
  searchForm.operation_type = ''
  searchForm.dateRange = []
  pagination.page = 1
  fetchLogList()
}

async function handleExport() {
  exporting.value = true
  try {
    const params: any = {}
    if (searchForm.operation_type) params.operation_type = searchForm.operation_type
    if (searchForm.dateRange?.length === 2) {
      params.start_time = searchForm.dateRange[0]
      params.end_time = searchForm.dateRange[1]
    }

    const res = await request.post('/distribution/rebind-logs/export', params)
    const { columns, rows } = res.data as { columns: string[], rows: ExportRow[] }

    if (!rows || rows.length === 0) {
      ElMessage.warning('没有可导出的数据')
      return
    }

    // Generate CSV content
    const csvContent = generateCSV(columns, rows)
    
    // Download file
    downloadFile(csvContent, `换绑日志_${new Date().toISOString().slice(0, 10)}.csv`)
    
    ElMessage.success('导出成功')
  } catch (error: any) {
    ElMessage.error(error.message || '导出失败')
  } finally {
    exporting.value = false
  }
}

function generateCSV(columns: string[], rows: ExportRow[]): string {
  // Add BOM for Excel to recognize UTF-8
  let csv = '\uFEFF'
  
  // Add header row
  csv += columns.join(',') + '\n'
  
  // Add data rows
  for (const row of rows) {
    const values = [
      escapeCSV(row.operation_time),
      escapeCSV(row.operator_name),
      escapeCSV(row.operation_type),
      escapeCSV(row.old_promoter),
      escapeCSV(row.new_promoter),
      row.affected_count.toString(),
      escapeCSV(row.affected_user_ids),
      escapeCSV(row.remark)
    ]
    csv += values.join(',') + '\n'
  }
  
  return csv
}

function escapeCSV(value: string): string {
  if (!value) return ''
  // Escape quotes and wrap in quotes if contains comma, quote, or newline
  if (value.includes(',') || value.includes('"') || value.includes('\n')) {
    return '"' + value.replace(/"/g, '""') + '"'
  }
  return value
}

function downloadFile(content: string, filename: string) {
  const blob = new Blob([content], { type: 'text/csv;charset=utf-8;' })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = filename
  link.click()
  URL.revokeObjectURL(link.href)
}

function getOperationTypeName(type: string) {
  const names: Record<string, string> = {
    rebind_customer: '客户换绑',
    clear_customer: '客户清除',
    rebind_promoter: '推广员换绑',
    clear_promoter: '推广员清除'
  }
  return names[type] || type
}

function getOperationTypeTag(type: string) {
  const tags: Record<string, string> = {
    rebind_customer: 'primary',
    clear_customer: 'danger',
    rebind_promoter: 'success',
    clear_promoter: 'warning'
  }
  return tags[type] || 'info'
}

function formatTime(time: string) {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}
</script>

<style lang="scss" scoped>
.rebind-log-page {
  .search-card {
    margin-bottom: 16px;
  }

  .pagination-wrapper {
    margin-top: 16px;
    display: flex;
    justify-content: flex-end;
  }
}
</style>
