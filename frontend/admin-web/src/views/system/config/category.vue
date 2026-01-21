<template>
  <div class="system-config-category">
    <!-- 面包屑导航 -->
    <el-breadcrumb separator="/" class="breadcrumb">
      <el-breadcrumb-item :to="{ path: '/system/config' }">配置管理</el-breadcrumb-item>
      <el-breadcrumb-item>{{ categoryLabel }}</el-breadcrumb-item>
    </el-breadcrumb>

    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ categoryLabel }}</span>
          <div class="header-actions">
            <el-input
              v-model="searchKey"
              placeholder="搜索配置键或描述"
              clearable
              style="width: 250px"
              @keyup.enter="handleSearch"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <el-button type="primary" @click="showCreateDialog">
              <el-icon><Plus /></el-icon>
              新增配置
            </el-button>
          </div>
        </div>
      </template>

      <!-- 配置表格 -->
      <el-table :data="filteredConfigs" v-loading="loading" style="width: 100%">
        <el-table-column prop="key" label="配置键" width="200">
          <template #default="{ row }">
            <el-text truncated>{{ row.key }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="description" label="描述" min-width="200">
          <template #default="{ row }">
            <el-text truncated>{{ row.description || '-' }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="valueType" label="类型" width="100">
          <template #default="{ row }">
            <el-tag size="small" type="info">{{ getValueTypeLabel(row.valueType) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="value" label="当前值" width="200">
          <template #default="{ row }">
            <span v-if="row.isEncrypted" class="encrypted-value">********</span>
            <el-text v-else truncated>{{ formatDisplayValue(row) }}</el-text>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="150">
          <template #default="{ row }">
            <el-tag v-if="row.isRequired" type="danger" size="small" class="status-tag">必需</el-tag>
            <el-tag v-if="row.isReadonly" type="info" size="small" class="status-tag">只读</el-tag>
            <el-tag v-if="row.isEncrypted" type="warning" size="small" class="status-tag">加密</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="updatedAt" label="更新时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.updatedAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="editConfig(row)">
              编辑
            </el-button>
            <el-button size="small" type="info" link @click="viewHistory(row)">
              历史
            </el-button>
            <el-button 
              size="small" 
              type="danger" 
              link 
              @click="deleteConfig(row)"
              :disabled="row.isRequired"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 空状态 -->
      <el-empty v-if="!loading && configs.length === 0" description="暂无配置项">
        <el-button type="primary" @click="showCreateDialog">新增配置</el-button>
      </el-empty>
    </el-card>

    <!-- 编辑/新增配置弹窗 -->
    <el-dialog 
      v-model="editDialogVisible" 
      :title="isEditing ? '编辑配置' : '新增配置'" 
      width="600px"
    >
      <el-form 
        :model="editForm" 
        :rules="editRules" 
        ref="editFormRef" 
        label-width="100px"
      >
        <el-form-item label="配置键" prop="key">
          <el-input 
            v-model="editForm.key" 
            placeholder="请输入配置键" 
            :disabled="isEditing"
          />
        </el-form-item>
        <el-form-item label="值类型" prop="valueType">
          <el-select 
            v-model="editForm.valueType" 
            placeholder="请选择值类型" 
            style="width: 100%"
            :disabled="isEditing"
          >
            <el-option label="字符串" value="STRING" />
            <el-option label="整数" value="INTEGER" />
            <el-option label="浮点数" value="FLOAT" />
            <el-option label="布尔值" value="BOOLEAN" />
            <el-option label="JSON" value="JSON" />
            <el-option label="数组" value="ARRAY" />
          </el-select>
        </el-form-item>
        <el-form-item label="配置值" prop="value">
          <!-- 字符串输入 -->
          <el-input 
            v-if="editForm.valueType === 'STRING'" 
            v-model="editForm.value" 
            :type="editForm.isEncrypted ? 'password' : 'text'"
            :placeholder="editForm.isEncrypted && isEditing ? '留空则保持原值' : '请输入配置值'"
            show-password
          />
          <!-- 整数输入 -->
          <el-input-number 
            v-else-if="editForm.valueType === 'INTEGER'" 
            v-model="editForm.numberValue" 
            :precision="0"
            style="width: 100%"
          />
          <!-- 浮点数输入 -->
          <el-input-number 
            v-else-if="editForm.valueType === 'FLOAT'" 
            v-model="editForm.numberValue" 
            :precision="6"
            style="width: 100%"
          />
          <!-- 布尔值开关 -->
          <el-switch 
            v-else-if="editForm.valueType === 'BOOLEAN'" 
            v-model="editForm.boolValue"
            active-text="是"
            inactive-text="否"
          />
          <!-- JSON/数组编辑器 -->
          <el-input 
            v-else 
            v-model="editForm.value" 
            type="textarea" 
            :rows="6"
            placeholder="请输入 JSON 格式的配置值"
            class="json-editor"
          />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input 
            v-model="editForm.description" 
            type="textarea" 
            :rows="2"
            placeholder="请输入配置描述" 
          />
        </el-form-item>
        <el-form-item label="配置选项" v-if="!isEditing">
          <el-checkbox v-model="editForm.isEncrypted">加密存储</el-checkbox>
          <el-checkbox v-model="editForm.isRequired">必需配置</el-checkbox>
          <el-checkbox v-model="editForm.isReadonly">只读配置</el-checkbox>
        </el-form-item>
        <el-form-item label="变更原因" prop="changeReason" v-if="isEditing">
          <el-input 
            v-model="editForm.changeReason" 
            type="textarea" 
            :rows="2"
            placeholder="请输入变更原因（必填）" 
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSave" :loading="saving">保存</el-button>
      </template>
    </el-dialog>

    <!-- 历史记录弹窗 -->
    <el-dialog v-model="historyDialogVisible" title="变更历史" width="800px">
      <el-table :data="historyList" v-loading="loadingHistory" max-height="400">
        <el-table-column prop="changedAt" label="变更时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.changedAt) }}
          </template>
        </el-table-column>
        <el-table-column prop="oldValue" label="原值" min-width="150">
          <template #default="{ row }">
            <el-text truncated>{{ row.oldValue || '-' }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="newValue" label="新值" min-width="150">
          <template #default="{ row }">
            <el-text truncated>{{ row.newValue || '-' }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="changeReason" label="变更原因" min-width="150">
          <template #default="{ row }">
            <el-text truncated>{{ row.changeReason || '-' }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="changedBy" label="操作者" width="120" />
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button 
              size="small" 
              type="warning" 
              link 
              @click="rollbackToHistory(row)"
              :disabled="currentConfig?.isReadonly"
            >
              回滚
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="history-pagination" v-if="historyTotal > 10">
        <el-pagination
          v-model:current-page="historyPage"
          :page-size="10"
          :total="historyTotal"
          layout="prev, pager, next"
          @current-change="loadHistory"
        />
      </div>
    </el-dialog>

    <!-- 回滚确认弹窗 -->
    <el-dialog v-model="rollbackDialogVisible" title="确认回滚" width="500px">
      <el-form :model="rollbackForm" :rules="rollbackRules" ref="rollbackFormRef" label-width="100px">
        <el-form-item label="回滚到值">
          <el-text>{{ rollbackForm.targetValue }}</el-text>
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
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Search } from '@element-plus/icons-vue'
import { 
  systemConfigApi, 
  CategoryLabels,
  ConfigValueType,
  type SystemConfig,
  type SystemConfigHistory,
  type UpdateSystemConfigRequest
} from '@/api/systemConfig'
import { formatDateTime } from '@/utils/date'

const route = useRoute()

// 当前分类
const category = computed(() => route.params.category as string)
const categoryLabel = computed(() => CategoryLabels[category.value] || category.value)

// 状态
const loading = ref(false)
const saving = ref(false)
const loadingHistory = ref(false)
const rollingBack = ref(false)
const configs = ref<SystemConfig[]>([])
const searchKey = ref('')
const editDialogVisible = ref(false)
const historyDialogVisible = ref(false)
const rollbackDialogVisible = ref(false)
const editFormRef = ref<FormInstance>()
const rollbackFormRef = ref<FormInstance>()
const isEditing = ref(false)
const currentConfig = ref<SystemConfig | null>(null)
const historyList = ref<SystemConfigHistory[]>([])
const historyPage = ref(1)
const historyTotal = ref(0)

// 过滤后的配置列表
const filteredConfigs = computed(() => {
  if (!searchKey.value) return configs.value
  const key = searchKey.value.toLowerCase()
  return configs.value.filter(c => 
    c.key.toLowerCase().includes(key) || 
    (c.description && c.description.toLowerCase().includes(key))
  )
})

// 编辑表单
const editForm = reactive({
  key: '',
  value: '',
  valueType: 'STRING' as string,
  description: '',
  isEncrypted: false,
  isRequired: false,
  isReadonly: false,
  changeReason: '',
  boolValue: false,
  numberValue: 0
})

// 回滚表单
const rollbackForm = reactive({
  historyId: '',
  targetValue: '',
  changeReason: ''
})

// 表单验证规则
const editRules: FormRules = {
  key: [
    { required: true, message: '请输入配置键', trigger: 'blur' },
    { pattern: /^[a-z][a-z0-9_]*$/, message: '配置键只能包含小写字母、数字和下划线，且以字母开头', trigger: 'blur' }
  ],
  valueType: [{ required: true, message: '请选择值类型', trigger: 'change' }],
  changeReason: [{ required: true, message: '请输入变更原因', trigger: 'blur' }]
}

const rollbackRules: FormRules = {
  changeReason: [{ required: true, message: '请输入回滚原因', trigger: 'blur' }]
}

// 值类型标签
const valueTypeLabels: Record<string, string> = {
  STRING: '字符串',
  INTEGER: '整数',
  FLOAT: '浮点数',
  BOOLEAN: '布尔值',
  JSON: 'JSON',
  ARRAY: '数组'
}

function getValueTypeLabel(type: string): string {
  return valueTypeLabels[type] || type
}

// 格式化显示值
function formatDisplayValue(config: SystemConfig): string {
  if (config.isEncrypted) return '********'
  
  switch (config.valueType) {
    case ConfigValueType.BOOLEAN:
      return config.value === 'true' ? '是' : '否'
    case ConfigValueType.JSON:
    case ConfigValueType.ARRAY:
      try {
        const parsed = JSON.parse(config.value)
        return JSON.stringify(parsed)
      } catch {
        return config.value
      }
    default:
      return config.value || '-'
  }
}

// 格式化日期
function formatDate(dateStr: string): string {
  return formatDateTime(dateStr)
}

// 加载配置列表
async function loadConfigs() {
  loading.value = true
  try {
    const res = await systemConfigApi.getByCategory(category.value)
    configs.value = res.data || []
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '加载配置失败')
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  // 本地过滤，无需请求
}

// 显示新增弹窗
function showCreateDialog() {
  isEditing.value = false
  currentConfig.value = null
  editForm.key = ''
  editForm.value = ''
  editForm.valueType = 'STRING'
  editForm.description = ''
  editForm.isEncrypted = false
  editForm.isRequired = false
  editForm.isReadonly = false
  editForm.changeReason = ''
  editForm.boolValue = false
  editForm.numberValue = 0
  editDialogVisible.value = true
}

// 编辑配置
function editConfig(config: SystemConfig) {
  if (config.isReadonly) {
    ElMessage.warning('只读配置不能编辑')
    return
  }
  
  isEditing.value = true
  currentConfig.value = config
  editForm.key = config.key
  editForm.valueType = config.valueType
  editForm.description = config.description
  editForm.isEncrypted = config.isEncrypted
  editForm.isRequired = config.isRequired
  editForm.isReadonly = config.isReadonly
  editForm.changeReason = ''
  
  // 根据类型设置值
  if (config.valueType === 'BOOLEAN') {
    editForm.boolValue = config.value === 'true'
    editForm.value = ''
  } else if (config.valueType === 'INTEGER' || config.valueType === 'FLOAT') {
    editForm.numberValue = parseFloat(config.value) || 0
    editForm.value = ''
  } else {
    editForm.value = config.isEncrypted ? '' : config.value
  }
  
  editDialogVisible.value = true
}

// 保存配置
async function handleSave() {
  if (!editFormRef.value) return
  
  await editFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    saving.value = true
    try {
      // 构建值
      let value = editForm.value
      if (editForm.valueType === 'BOOLEAN') {
        value = editForm.boolValue ? 'true' : 'false'
      } else if (editForm.valueType === 'INTEGER' || editForm.valueType === 'FLOAT') {
        value = String(editForm.numberValue)
      }
      
      // 验证 JSON 格式
      if (editForm.valueType === 'JSON' || editForm.valueType === 'ARRAY') {
        try {
          JSON.parse(value)
        } catch {
          ElMessage.error('请输入有效的 JSON 格式')
          saving.value = false
          return
        }
      }
      
      if (isEditing.value && currentConfig.value) {
        // 更新配置
        const updateData: UpdateSystemConfigRequest = {
          changeReason: editForm.changeReason
        }
        
        // 只有非加密或有新值时才更新值
        if (!editForm.isEncrypted || value) {
          updateData.value = value
        }
        updateData.description = editForm.description
        
        await systemConfigApi.update(currentConfig.value.id, updateData)
        ElMessage.success('更新成功')
      } else {
        // 创建配置
        await systemConfigApi.create({
          category: category.value,
          key: editForm.key,
          value,
          valueType: editForm.valueType as any,
          description: editForm.description,
          isEncrypted: editForm.isEncrypted,
          isRequired: editForm.isRequired,
          isReadonly: editForm.isReadonly
        })
        ElMessage.success('创建成功')
      }
      
      editDialogVisible.value = false
      loadConfigs()
    } catch (error: any) {
      ElMessage.error(error.response?.data?.message || '保存失败')
    } finally {
      saving.value = false
    }
  })
}

// 删除配置
async function deleteConfig(config: SystemConfig) {
  if (config.isRequired) {
    ElMessage.warning('必需配置不能删除')
    return
  }
  
  try {
    const { value: reason } = await ElMessageBox.prompt(
      `确定要删除配置 "${config.key}" 吗？`,
      '确认删除',
      {
        confirmButtonText: '删除',
        cancelButtonText: '取消',
        inputPlaceholder: '请输入删除原因',
        inputValidator: (val) => !!val || '请输入删除原因',
        type: 'warning'
      }
    )
    
    await systemConfigApi.delete(config.id, reason)
    ElMessage.success('删除成功')
    loadConfigs()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '删除失败')
    }
  }
}

// 查看历史
async function viewHistory(config: SystemConfig) {
  currentConfig.value = config
  historyPage.value = 1
  historyDialogVisible.value = true
  await loadHistory()
}

// 加载历史记录
async function loadHistory() {
  if (!currentConfig.value) return
  
  loadingHistory.value = true
  try {
    const res = await systemConfigApi.getHistory(currentConfig.value.id, {
      page: historyPage.value,
      per_page: 10
    })
    historyList.value = res.data || []
    historyTotal.value = res.total || 0
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '加载历史记录失败')
  } finally {
    loadingHistory.value = false
  }
}

// 回滚到历史版本
function rollbackToHistory(history: SystemConfigHistory) {
  if (currentConfig.value?.isReadonly) {
    ElMessage.warning('只读配置不能回滚')
    return
  }
  
  rollbackForm.historyId = history.id
  rollbackForm.targetValue = history.oldValue
  rollbackForm.changeReason = ''
  rollbackDialogVisible.value = true
}

// 确认回滚
async function confirmRollback() {
  if (!rollbackFormRef.value || !currentConfig.value) return
  
  await rollbackFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    rollingBack.value = true
    try {
      await systemConfigApi.rollback(currentConfig.value!.id, rollbackForm.historyId, {
        changeReason: rollbackForm.changeReason
      })
      ElMessage.success('回滚成功')
      rollbackDialogVisible.value = false
      historyDialogVisible.value = false
      loadConfigs()
    } catch (error: any) {
      ElMessage.error(error.response?.data?.message || '回滚失败')
    } finally {
      rollingBack.value = false
    }
  })
}

// 监听路由变化
watch(category, () => {
  loadConfigs()
})

// 监听路由查询参数
watch(() => route.query.search, (newSearch) => {
  if (newSearch && typeof newSearch === 'string') {
    searchKey.value = newSearch
  }
}, { immediate: true })

onMounted(() => {
  // 检查是否有搜索参数
  if (route.query.search && typeof route.query.search === 'string') {
    searchKey.value = route.query.search
  }
  loadConfigs()
})
</script>


<style scoped>
.system-config-category {
  padding: 20px;
}

.breadcrumb {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

.header-actions {
  display: flex;
  gap: 12px;
  align-items: center;
}

.status-tag {
  margin-right: 4px;
}

.encrypted-value {
  color: #909399;
  font-style: italic;
}

.json-editor {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
}

.history-pagination {
  display: flex;
  justify-content: center;
  margin-top: 16px;
}

:deep(.el-checkbox) {
  margin-right: 20px;
}

:deep(.el-table .el-button + .el-button) {
  margin-left: 8px;
}
</style>
