<template>
  <div class="system-history">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>变更历史</span>
        </div>
      </template>

      <!-- 筛选栏 -->
      <div class="filter-bar">
        <el-select
          v-model="filters.category"
          placeholder="选择分类"
          clearable
          style="width: 150px"
          @change="handleFilter"
        >
          <el-option
            v-for="cat in allCategories"
            :key="cat.value"
            :label="cat.label"
            :value="cat.value"
          />
        </el-select>
        <el-input
          v-model="filters.changedBy"
          placeholder="操作者"
          clearable
          style="width: 150px"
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

      <!-- 历史记录表格 -->
      <el-table :data="histories" v-loading="loading" style="width: 100%">
        <el-table-column prop="category" label="配置分类" width="120">
          <template #default="{ row }">
            <el-tag size="small">{{ getCategoryLabel(row.category) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="configKey" label="配置键" width="180">
          <template #default="{ row }">
            <el-text truncated>{{ row.configKey || '-' }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="oldValue" label="原值" min-width="150">
          <template #default="{ row }">
            <el-text truncated class="value-text">{{ formatValue(row.oldValue) }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="newValue" label="新值" min-width="150">
          <template #default="{ row }">
            <el-text truncated class="value-text">{{ formatValue(row.newValue) }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="changeReason" label="变更原因" min-width="150">
          <template #default="{ row }">
            <el-text truncated>{{ row.changeReason || '-' }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="changedBy" label="操作者" width="120" />
        <el-table-column prop="changedAt" label="操作时间" width="170">
          <template #default="{ row }">
            {{ formatDate(row.changedAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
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
      <el-empty v-if="!loading && histories.length === 0" description="暂无变更记录" />
    </el-card>

    <!-- 详情弹窗 -->
    <el-dialog v-model="detailDialogVisible" title="变更详情" width="700px">
      <el-descriptions :column="2" border v-if="currentHistory">
        <el-descriptions-item label="配置分类">
          <el-tag size="small">{{ getCategoryLabel(currentHistory.category) }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="配置键">
          {{ currentHistory.configKey || '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="操作者">
          {{ currentHistory.changedBy }}
        </el-descriptions-item>
        <el-descriptions-item label="操作时间">
          {{ formatDate(currentHistory.changedAt) }}
        </el-descriptions-item>
        <el-descriptions-item label="IP地址">
          {{ currentHistory.ipAddress || '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="User-Agent" :span="2">
          <el-text class="user-agent-text">{{ currentHistory.userAgent || '-' }}</el-text>
        </el-descriptions-item>
        <el-descriptions-item label="原值" :span="2">
          <div class="value-display">
            <pre v-if="isJsonValue(currentHistory.oldValue)">{{ formatJsonValue(currentHistory.oldValue) }}</pre>
            <span v-else>{{ currentHistory.oldValue || '(空)' }}</span>
          </div>
        </el-descriptions-item>
        <el-descriptions-item label="新值" :span="2">
          <div class="value-display">
            <pre v-if="isJsonValue(currentHistory.newValue)">{{ formatJsonValue(currentHistory.newValue) }}</pre>
            <span v-else>{{ currentHistory.newValue || '(空)' }}</span>
          </div>
        </el-descriptions-item>
        <el-descriptions-item label="变更原因" :span="2">
          {{ currentHistory.changeReason || '-' }}
        </el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
        <el-button 
          type="warning" 
          @click="showRollbackDialog"
          :disabled="!currentHistory?.configId"
        >
          回滚到此版本
        </el-button>
      </template>
    </el-dialog>

    <!-- 回滚确认弹窗 -->
    <el-dialog v-model="rollbackDialogVisible" title="确认回滚" width="500px">
      <el-form :model="rollbackForm" :rules="rollbackRules" ref="rollbackFormRef" label-width="100px">
        <el-form-item label="回滚到值">
          <div class="rollback-value">
            <pre v-if="isJsonValue(rollbackForm.targetValue)">{{ formatJsonValue(rollbackForm.targetValue) }}</pre>
            <span v-else>{{ rollbackForm.targetValue || '(空)' }}</span>
          </div>
        </el-form-item>
        <el-form-item label="回滚原因" prop="changeReason">
          <el-input
            v-model="rollbackForm.changeReason"
            type="textarea"
            :rows="2"
            placeholder="请输入回滚原因（必填）"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="rollbackDialogVisible = false">取消</el-button>
        <el-button type="warning" @click="confirmRollback" :loading="rollingBack">确认回滚</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Search, Refresh } from '@element-plus/icons-vue'
import {
  systemConfigApi,
  CategoryLabels,
  type HistoryWithConfig
} from '@/api/systemConfig'
import { formatDateTime } from '@/utils/date'

// 状态
const loading = ref(false)
const rollingBack = ref(false)
const histories = ref<HistoryWithConfig[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(20)
const detailDialogVisible = ref(false)
const rollbackDialogVisible = ref(false)
const currentHistory = ref<HistoryWithConfig | null>(null)
const rollbackFormRef = ref<FormInstance>()
const dateRange = ref<[string, string] | null>(null)

// 筛选条件
const filters = reactive({
  category: '',
  changedBy: '',
  startTime: '',
  endTime: ''
})

// 回滚表单
const rollbackForm = reactive({
  historyId: '',
  configId: '',
  targetValue: '',
  changeReason: ''
})

// 表单验证规则
const rollbackRules: FormRules = {
  changeReason: [{ required: true, message: '请输入回滚原因', trigger: 'blur' }]
}

// 所有分类选项
const allCategories = computed(() => {
  return Object.entries(CategoryLabels).map(([value, label]) => ({
    value,
    label
  }))
})

// 获取分类标签
function getCategoryLabel(category: string): string {
  return CategoryLabels[category] || category || '-'
}

// 格式化日期
function formatDate(dateStr: string): string {
  return formatDateTime(dateStr)
}

// 格式化值（截断显示）
function formatValue(value: string): string {
  if (!value) return '(空)'
  if (value.length > 50) {
    return value.substring(0, 50) + '...'
  }
  return value
}

// 检查是否为 JSON 值
function isJsonValue(value: string): boolean {
  if (!value) return false
  try {
    const parsed = JSON.parse(value)
    return typeof parsed === 'object'
  } catch {
    return false
  }
}

// 格式化 JSON 值
function formatJsonValue(value: string): string {
  if (!value) return ''
  try {
    const parsed = JSON.parse(value)
    return JSON.stringify(parsed, null, 2)
  } catch {
    return value
  }
}

// 加载历史记录
async function loadHistories() {
  loading.value = true
  try {
    const res = await systemConfigApi.getAllHistories({
      category: filters.category || undefined,
      changed_by: filters.changedBy || undefined,
      start_time: filters.startTime || undefined,
      end_time: filters.endTime || undefined,
      page: currentPage.value,
      per_page: pageSize.value
    })
    histories.value = res.data || []
    total.value = res.total || 0
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '加载变更历史失败')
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
  loadHistories()
}

// 重置筛选
function resetFilters() {
  filters.category = ''
  filters.changedBy = ''
  filters.startTime = ''
  filters.endTime = ''
  dateRange.value = null
  currentPage.value = 1
  loadHistories()
}

// 处理分页大小变化
function handleSizeChange(size: number) {
  pageSize.value = size
  currentPage.value = 1
  loadHistories()
}

// 处理页码变化
function handlePageChange(page: number) {
  currentPage.value = page
  loadHistories()
}

// 查看详情
function viewDetail(history: HistoryWithConfig) {
  currentHistory.value = history
  detailDialogVisible.value = true
}

// 显示回滚弹窗
function showRollbackDialog() {
  if (!currentHistory.value) return
  
  rollbackForm.historyId = currentHistory.value.id
  rollbackForm.configId = currentHistory.value.configId
  rollbackForm.targetValue = currentHistory.value.oldValue
  rollbackForm.changeReason = ''
  rollbackDialogVisible.value = true
}

// 确认回滚
async function confirmRollback() {
  if (!rollbackFormRef.value) return
  
  await rollbackFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    rollingBack.value = true
    try {
      await systemConfigApi.rollback(rollbackForm.configId, rollbackForm.historyId, {
        changeReason: rollbackForm.changeReason
      })
      ElMessage.success('回滚成功')
      rollbackDialogVisible.value = false
      detailDialogVisible.value = false
      loadHistories()
    } catch (error: any) {
      ElMessage.error(error.response?.data?.message || '回滚失败')
    } finally {
      rollingBack.value = false
    }
  })
}

onMounted(() => {
  loadHistories()
})
</script>

<style scoped>
.system-history {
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

.value-text {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
}

.value-display {
  max-height: 200px;
  overflow: auto;
  background: #f5f7fa;
  padding: 8px;
  border-radius: 4px;
}

.value-display pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-all;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
}

.rollback-value {
  max-height: 150px;
  overflow: auto;
  background: #f5f7fa;
  padding: 8px;
  border-radius: 4px;
  width: 100%;
}

.rollback-value pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-all;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
}

.user-agent-text {
  font-size: 12px;
  word-break: break-all;
}
</style>
