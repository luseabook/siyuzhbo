<template>
  <div class="system-config">
    <!-- 操作栏 -->
    <el-card class="toolbar-card">
      <div class="toolbar">
        <div class="toolbar-left">
          <el-input
            v-model="searchKey"
            placeholder="搜索配置键或描述"
            clearable
            style="width: 300px"
            @keyup.enter="handleSearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
        </div>
        <div class="toolbar-right">
          <el-button type="primary" @click="showCreateDialog">
            <el-icon><Plus /></el-icon>
            新增配置
          </el-button>
          <el-button @click="initializeDefaults" :loading="initializing">
            <el-icon><Setting /></el-icon>
            初始化默认配置
          </el-button>
          <el-button @click="exportConfigs" :loading="exporting">
            <el-icon><Download /></el-icon>
            导出配置
          </el-button>
          <el-upload
            :show-file-list="false"
            :before-upload="handleImportFile"
            accept=".json"
          >
            <el-button :loading="importing">
              <el-icon><Upload /></el-icon>
              导入配置
            </el-button>
          </el-upload>
        </div>
      </div>
    </el-card>

    <!-- 分类卡片 -->
    <el-row :gutter="20" class="category-cards" v-loading="loading">
      <el-col :xs="24" :sm="12" :md="8" :lg="6" v-for="category in categories" :key="category.name">
        <el-card 
          class="category-card" 
          shadow="hover"
          @click="goToCategory(category.name)"
        >
          <div class="card-content">
            <div class="card-icon">
              <el-icon :size="40" :color="getCategoryColor(category.name)">
                <component :is="getCategoryIcon(category.name)" />
              </el-icon>
            </div>
            <div class="card-info">
              <div class="card-title">{{ category.label }}</div>
              <div class="card-stats">
                <span class="stat-item">
                  <el-icon><Document /></el-icon>
                  {{ category.count }} 项配置
                </span>
              </div>
              <div class="card-time" v-if="category.lastUpdated">
                最后更新: {{ formatDate(category.lastUpdated) }}
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 空状态 -->
    <el-empty 
      v-if="!loading && categories.length === 0" 
      description="暂无配置分类，请先初始化默认配置"
    >
      <el-button type="primary" @click="initializeDefaults">初始化默认配置</el-button>
    </el-empty>

    <!-- 新增配置弹窗 -->
    <el-dialog v-model="createDialogVisible" title="新增配置" width="600px">
      <el-form 
        :model="createForm" 
        :rules="createRules" 
        ref="createFormRef" 
        label-width="100px"
      >
        <el-form-item label="配置分类" prop="category">
          <el-select v-model="createForm.category" placeholder="请选择配置分类" style="width: 100%">
            <el-option 
              v-for="cat in allCategories" 
              :key="cat.value" 
              :label="cat.label" 
              :value="cat.value" 
            />
          </el-select>
        </el-form-item>
        <el-form-item label="配置键" prop="key">
          <el-input v-model="createForm.key" placeholder="请输入配置键，如 platform_name" />
        </el-form-item>
        <el-form-item label="值类型" prop="valueType">
          <el-select v-model="createForm.valueType" placeholder="请选择值类型" style="width: 100%">
            <el-option label="字符串" value="STRING" />
            <el-option label="整数" value="INTEGER" />
            <el-option label="浮点数" value="FLOAT" />
            <el-option label="布尔值" value="BOOLEAN" />
            <el-option label="JSON" value="JSON" />
            <el-option label="数组" value="ARRAY" />
          </el-select>
        </el-form-item>
        <el-form-item label="配置值" prop="value">
          <el-input 
            v-if="createForm.valueType === 'STRING'" 
            v-model="createForm.value" 
            placeholder="请输入配置值" 
          />
          <el-input-number 
            v-else-if="createForm.valueType === 'INTEGER'" 
            v-model.number="createForm.value" 
            :precision="0"
            style="width: 100%"
          />
          <el-input-number 
            v-else-if="createForm.valueType === 'FLOAT'" 
            v-model.number="createForm.value" 
            style="width: 100%"
          />
          <el-switch 
            v-else-if="createForm.valueType === 'BOOLEAN'" 
            v-model="createForm.boolValue"
          />
          <el-input 
            v-else 
            v-model="createForm.value" 
            type="textarea" 
            :rows="4"
            placeholder="请输入 JSON 格式的配置值" 
          />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input 
            v-model="createForm.description" 
            type="textarea" 
            :rows="2"
            placeholder="请输入配置描述" 
          />
        </el-form-item>
        <el-form-item label="配置选项">
          <el-checkbox v-model="createForm.isEncrypted">加密存储</el-checkbox>
          <el-checkbox v-model="createForm.isRequired">必需配置</el-checkbox>
          <el-checkbox v-model="createForm.isReadonly">只读配置</el-checkbox>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="creating">确定</el-button>
      </template>
    </el-dialog>

    <!-- 导入配置弹窗 -->
    <el-dialog v-model="importDialogVisible" title="导入配置" width="500px">
      <el-form label-width="100px">
        <el-form-item label="导入文件">
          <span>{{ importFileName }}</span>
        </el-form-item>
        <el-form-item label="配置数量">
          <span>{{ importConfigs.length }} 项</span>
        </el-form-item>
        <el-form-item label="覆盖选项">
          <el-checkbox v-model="importOverwrite">覆盖已存在的配置</el-checkbox>
          <div class="form-tip">勾选后，已存在的配置将被导入的配置覆盖</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="importDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmImport" :loading="importing">确认导入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed, markRaw, type Component } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { 
  Plus, 
  Search, 
  Setting, 
  Download, 
  Upload, 
  Document,
  Platform,
  Lock,
  Coin,
  Connection,
  Key,
  Box,
  Message,
  Odometer,
  DataAnalysis,
  Flag
} from '@element-plus/icons-vue'
import { 
  systemConfigApi, 
  CategoryLabels,
  type ConfigCategoryInfo,
  type SystemConfig,
  type CreateSystemConfigRequest
} from '@/api/systemConfig'
import { formatDateTime } from '@/utils/date'

const router = useRouter()

// 状态
const loading = ref(false)
const creating = ref(false)
const exporting = ref(false)
const importing = ref(false)
const initializing = ref(false)
const categories = ref<ConfigCategoryInfo[]>([])
const searchKey = ref('')
const createDialogVisible = ref(false)
const createFormRef = ref<FormInstance>()
const importDialogVisible = ref(false)
const importFileName = ref('')
const importConfigs = ref<SystemConfig[]>([])
const importOverwrite = ref(false)

// 所有分类选项
const allCategories = computed(() => {
  return Object.entries(CategoryLabels).map(([value, label]) => ({
    value,
    label
  }))
})

// 创建表单
const createForm = reactive<CreateSystemConfigRequest & { boolValue: boolean }>({
  category: '',
  key: '',
  value: '',
  valueType: 'STRING',
  description: '',
  isEncrypted: false,
  isRequired: false,
  isReadonly: false,
  boolValue: false
})

// 表单验证规则
const createRules: FormRules = {
  category: [{ required: true, message: '请选择配置分类', trigger: 'change' }],
  key: [
    { required: true, message: '请输入配置键', trigger: 'blur' },
    { pattern: /^[a-z][a-z0-9_]*$/, message: '配置键只能包含小写字母、数字和下划线，且以字母开头', trigger: 'blur' }
  ],
  valueType: [{ required: true, message: '请选择值类型', trigger: 'change' }]
}

// 分类图标映射
const categoryIcons: Record<string, Component> = {
  PLATFORM: markRaw(Platform),
  SECURITY: markRaw(Lock),
  DATABASE: markRaw(Coin),
  REDIS: markRaw(Connection),
  JWT: markRaw(Key),
  OSS: markRaw(Box),
  SMS: markRaw(Message),
  RATE_LIMIT: markRaw(Odometer),
  MONITORING: markRaw(DataAnalysis),
  FEATURE_FLAGS: markRaw(Flag)
}

// 分类颜色映射
const categoryColors: Record<string, string> = {
  PLATFORM: '#409EFF',
  SECURITY: '#E6A23C',
  DATABASE: '#67C23A',
  REDIS: '#F56C6C',
  JWT: '#909399',
  OSS: '#9B59B6',
  SMS: '#1ABC9C',
  RATE_LIMIT: '#3498DB',
  MONITORING: '#E74C3C',
  FEATURE_FLAGS: '#2ECC71'
}

// 获取分类图标
function getCategoryIcon(category: string): Component {
  return categoryIcons[category] || markRaw(Document)
}

// 获取分类颜色
function getCategoryColor(category: string): string {
  return categoryColors[category] || '#409EFF'
}

// 格式化日期
function formatDate(dateStr: string): string {
  return formatDateTime(dateStr)
}

// 加载分类列表
async function loadCategories() {
  loading.value = true
  try {
    const res = await systemConfigApi.getCategories()
    categories.value = res.data || []
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '加载配置分类失败')
  } finally {
    loading.value = false
  }
}

// 搜索 - 跳转到第一个匹配的分类
function handleSearch() {
  if (searchKey.value) {
    // 如果有搜索关键词，跳转到第一个分类进行搜索
    if (categories.value.length > 0) {
      router.push({
        path: `/system/config/${categories.value[0].name}`,
        query: { search: searchKey.value }
      })
    }
  }
}

// 跳转到分类详情
function goToCategory(category: string) {
  router.push(`/system/config/${category}`)
}

// 显示新增弹窗
function showCreateDialog() {
  createForm.category = ''
  createForm.key = ''
  createForm.value = ''
  createForm.valueType = 'STRING'
  createForm.description = ''
  createForm.isEncrypted = false
  createForm.isRequired = false
  createForm.isReadonly = false
  createForm.boolValue = false
  createDialogVisible.value = true
}

// 创建配置
async function handleCreate() {
  if (!createFormRef.value) return
  
  await createFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    creating.value = true
    try {
      // 处理布尔值
      let value = createForm.value
      if (createForm.valueType === 'BOOLEAN') {
        value = createForm.boolValue ? 'true' : 'false'
      } else if (createForm.valueType === 'INTEGER' || createForm.valueType === 'FLOAT') {
        value = String(createForm.value)
      }
      
      await systemConfigApi.create({
        category: createForm.category,
        key: createForm.key,
        value,
        valueType: createForm.valueType as any,
        description: createForm.description,
        isEncrypted: createForm.isEncrypted,
        isRequired: createForm.isRequired,
        isReadonly: createForm.isReadonly
      })
      ElMessage.success('创建成功')
      createDialogVisible.value = false
      loadCategories()
    } catch (error: any) {
      ElMessage.error(error.response?.data?.message || '创建失败')
    } finally {
      creating.value = false
    }
  })
}

// 初始化默认配置
async function initializeDefaults() {
  try {
    await ElMessageBox.confirm(
      '确定要初始化默认配置吗？已存在的配置不会被覆盖。',
      '确认初始化',
      { type: 'info' }
    )
    
    initializing.value = true
    const res = await systemConfigApi.initialize()
    ElMessage.success(`初始化完成：创建 ${res.created} 项，跳过 ${res.skipped} 项`)
    loadCategories()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '初始化失败')
    }
  } finally {
    initializing.value = false
  }
}

// 导出配置
async function exportConfigs() {
  exporting.value = true
  try {
    const res = await systemConfigApi.export()
    const blob = new Blob([JSON.stringify(res.configs, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `system-configs-${new Date().toISOString().slice(0, 10)}.json`
    link.click()
    URL.revokeObjectURL(url)
    ElMessage.success(`导出成功：共 ${res.count} 项配置`)
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '导出失败')
  } finally {
    exporting.value = false
  }
}

// 处理导入文件
function handleImportFile(file: File): boolean {
  const reader = new FileReader()
  reader.onload = (e) => {
    try {
      const content = e.target?.result as string
      const data = JSON.parse(content)
      
      // 支持两种格式：直接数组或 { configs: [] }
      const configs = Array.isArray(data) ? data : data.configs
      
      if (!Array.isArray(configs)) {
        ElMessage.error('无效的配置文件格式')
        return
      }
      
      importFileName.value = file.name
      importConfigs.value = configs
      importOverwrite.value = false
      importDialogVisible.value = true
    } catch (error) {
      ElMessage.error('解析配置文件失败，请确保是有效的 JSON 格式')
    }
  }
  reader.readAsText(file)
  return false // 阻止自动上传
}

// 确认导入
async function confirmImport() {
  importing.value = true
  try {
    const res = await systemConfigApi.import({
      configs: importConfigs.value,
      overwrite: importOverwrite.value
    })
    ElMessage.success(
      `导入完成：创建 ${res.created} 项，更新 ${res.updated} 项，跳过 ${res.skipped} 项`
    )
    importDialogVisible.value = false
    loadCategories()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '导入失败')
  } finally {
    importing.value = false
  }
}

onMounted(() => {
  loadCategories()
})
</script>


<style scoped>
.system-config {
  padding: 20px;
}

.toolbar-card {
  margin-bottom: 20px;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

.toolbar-left {
  display: flex;
  gap: 12px;
  align-items: center;
}

.toolbar-right {
  display: flex;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
}

.category-cards {
  margin-top: 20px;
}

.category-card {
  margin-bottom: 20px;
  cursor: pointer;
  transition: all 0.3s;
}

.category-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.card-content {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.card-icon {
  flex-shrink: 0;
  width: 60px;
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f7fa;
  border-radius: 8px;
}

.card-info {
  flex: 1;
  min-width: 0;
}

.card-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 8px;
}

.card-stats {
  display: flex;
  gap: 16px;
  margin-bottom: 8px;
}

.stat-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 14px;
  color: #606266;
}

.card-time {
  font-size: 12px;
  color: #909399;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

:deep(.el-checkbox) {
  margin-right: 20px;
}
</style>
