<template>
  <div class="sms-template-list">
    <!-- Statistics Cards -->
    <el-row :gutter="20" class="stats-row">
      <el-col :span="4">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.total_templates }}</div>
            <div class="stat-label">模板总数</div>
          </div>
          <el-icon class="stat-icon" :size="40"><Document /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="4">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.enabled_templates }}</div>
            <div class="stat-label">已启用</div>
          </div>
          <el-icon class="stat-icon" :size="40"><CircleCheck /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="4">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.total_sent }}</div>
            <div class="stat-label">发送总数</div>
          </div>
          <el-icon class="stat-icon" :size="40"><Promotion /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="4">
        <el-card shadow="hover" class="stat-card success">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.success_sent }}</div>
            <div class="stat-label">发送成功</div>
          </div>
          <el-icon class="stat-icon" :size="40"><Select /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="4">
        <el-card shadow="hover" class="stat-card danger">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.failed_sent }}</div>
            <div class="stat-label">发送失败</div>
          </div>
          <el-icon class="stat-icon" :size="40"><CloseBold /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="4">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.today_sent }}</div>
            <div class="stat-label">今日发送</div>
          </div>
          <el-icon class="stat-icon" :size="40"><Calendar /></el-icon>
        </el-card>
      </el-col>
    </el-row>

    <!-- Tabs for Templates and Records -->
    <el-card class="list-card">
      <el-tabs v-model="activeTab" @tab-change="handleTabChange">
        <!-- SMS Templates Tab -->
        <el-tab-pane label="短信模板" name="templates">
          <template #label>
            <span><el-icon><Document /></el-icon> 短信模板</span>
          </template>
          
          <div class="tab-header">
            <el-form :inline="true" class="search-form">
              <el-form-item>
                <el-input
                  v-model="templateFilter.keyword"
                  placeholder="搜索模板名称/编码"
                  clearable
                  @keyup.enter="searchTemplates"
                  style="width: 200px"
                >
                  <template #prefix>
                    <el-icon><Search /></el-icon>
                  </template>
                </el-input>
              </el-form-item>
              <el-form-item>
                <el-select v-model="templateFilter.type" placeholder="模板类型" clearable style="width: 120px">
                  <el-option
                    v-for="(item, key) in SMS_TEMPLATE_TYPE_MAP"
                    :key="key"
                    :label="item.label"
                    :value="key"
                  />
                </el-select>
              </el-form-item>
              <el-form-item>
                <el-select v-model="templateFilter.status" placeholder="状态" clearable style="width: 120px">
                  <el-option
                    v-for="(item, key) in SMS_TEMPLATE_STATUS_MAP"
                    :key="key"
                    :label="item.label"
                    :value="key"
                  />
                </el-select>
              </el-form-item>
              <el-form-item>
                <el-button type="primary" @click="searchTemplates">搜索</el-button>
                <el-button @click="resetTemplateSearch">重置</el-button>
              </el-form-item>
            </el-form>
            <el-button type="primary" @click="showCreateDialog">
              <el-icon><Plus /></el-icon>
              添加模板
            </el-button>
          </div>

          <!-- Templates Table -->
          <el-table :data="templates" v-loading="templatesLoading" border>
            <el-table-column prop="name" label="模板名称" min-width="150">
              <template #default="{ row }">
                <div class="template-name">
                  <el-tag :color="getTypeColor(row.type)" effect="dark" size="small">
                    {{ getTypeLabel(row.type) }}
                  </el-tag>
                  <span class="name-text">{{ row.name }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column prop="code" label="模板编码" width="150" />
            <el-table-column prop="sign_name" label="签名" width="120" />
            <el-table-column prop="content" label="模板内容" min-width="250">
              <template #default="{ row }">
                <el-tooltip :content="row.content" placement="top" :show-after="500">
                  <span class="content-text">{{ row.content }}</span>
                </el-tooltip>
              </template>
            </el-table-column>
            <el-table-column prop="variables" label="变量" width="150">
              <template #default="{ row }">
                <el-tag v-for="v in row.variables" :key="v" size="small" class="var-tag">
                  {{ v }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="status" label="状态" width="100" align="center">
              <template #default="{ row }">
                <el-tag :type="getStatusType(row.status)" size="small">
                  {{ getStatusLabel(row.status) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="send_count" label="发送次数" width="100" align="center" />
            <el-table-column prop="created_at" label="创建时间" width="170">
              <template #default="{ row }">
                {{ formatDateTime(row.created_at) }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="180" fixed="right">
              <template #default="{ row }">
                <el-button size="small" type="primary" link @click="viewRecords(row)">
                  发送记录
                </el-button>
                <el-button size="small" type="primary" link @click="editTemplate(row)">
                  编辑
                </el-button>
                <el-button
                  size="small"
                  :type="row.status === 'enabled' ? 'warning' : 'success'"
                  link
                  @click="toggleStatus(row)"
                >
                  {{ row.status === 'enabled' ? '禁用' : '启用' }}
                </el-button>
                <el-popconfirm
                  title="确定要删除此模板吗？"
                  @confirm="handleDelete(row)"
                >
                  <template #reference>
                    <el-button size="small" type="danger" link>删除</el-button>
                  </template>
                </el-popconfirm>
              </template>
            </el-table-column>
          </el-table>

          <!-- Templates Pagination -->
          <div class="pagination-wrapper" v-if="templatesTotal > 0">
            <el-pagination
              v-model:current-page="templateFilter.page"
              v-model:page-size="templateFilter.per_page"
              :total="templatesTotal"
              :page-sizes="[10, 20, 50, 100]"
              layout="total, sizes, prev, pager, next, jumper"
              @size-change="loadTemplates"
              @current-change="loadTemplates"
            />
          </div>
        </el-tab-pane>

        <!-- SMS Records Tab -->
        <el-tab-pane label="发送记录" name="records">
          <template #label>
            <span><el-icon><List /></el-icon> 发送记录</span>
          </template>
          
          <div class="tab-header">
            <el-form :inline="true" class="search-form">
              <el-form-item>
                <el-input
                  v-model="recordFilter.phone"
                  placeholder="手机号"
                  clearable
                  @keyup.enter="searchRecords"
                  style="width: 150px"
                />
              </el-form-item>
              <el-form-item>
                <el-select v-model="recordFilter.template_id" placeholder="选择模板" clearable style="width: 180px">
                  <el-option
                    v-for="t in templates"
                    :key="t.id"
                    :label="t.name"
                    :value="t.id"
                  />
                </el-select>
              </el-form-item>
              <el-form-item>
                <el-select v-model="recordFilter.status" placeholder="发送状态" clearable style="width: 120px">
                  <el-option
                    v-for="(item, key) in SMS_RECORD_STATUS_MAP"
                    :key="key"
                    :label="item.label"
                    :value="key"
                  />
                </el-select>
              </el-form-item>
              <el-form-item>
                <el-date-picker
                  v-model="recordDateRange"
                  type="daterange"
                  range-separator="至"
                  start-placeholder="开始日期"
                  end-placeholder="结束日期"
                  value-format="YYYY-MM-DD"
                  style="width: 240px"
                />
              </el-form-item>
              <el-form-item>
                <el-button type="primary" @click="searchRecords">搜索</el-button>
                <el-button @click="resetRecordSearch">重置</el-button>
              </el-form-item>
            </el-form>
          </div>

          <!-- Records Table -->
          <el-table :data="records" v-loading="recordsLoading" border>
            <el-table-column prop="phone" label="手机号" width="130" />
            <el-table-column prop="template_name" label="模板名称" width="150" />
            <el-table-column prop="template_code" label="模板编码" width="130" />
            <el-table-column prop="content" label="发送内容" min-width="250">
              <template #default="{ row }">
                <el-tooltip :content="row.content" placement="top" :show-after="500">
                  <span class="content-text">{{ row.content }}</span>
                </el-tooltip>
              </template>
            </el-table-column>
            <el-table-column prop="status" label="状态" width="100" align="center">
              <template #default="{ row }">
                <el-tag :type="getRecordStatusType(row.status)" size="small">
                  {{ getRecordStatusLabel(row.status) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="error_message" label="错误信息" width="150">
              <template #default="{ row }">
                <el-tooltip v-if="row.error_message" :content="row.error_message" placement="top">
                  <span class="error-text">{{ row.error_message }}</span>
                </el-tooltip>
                <span v-else>-</span>
              </template>
            </el-table-column>
            <el-table-column prop="sent_at" label="发送时间" width="170">
              <template #default="{ row }">
                {{ row.sent_at ? formatDateTime(row.sent_at) : '-' }}
              </template>
            </el-table-column>
            <el-table-column prop="created_at" label="创建时间" width="170">
              <template #default="{ row }">
                {{ formatDateTime(row.created_at) }}
              </template>
            </el-table-column>
          </el-table>

          <!-- Records Pagination -->
          <div class="pagination-wrapper" v-if="recordsTotal > 0">
            <el-pagination
              v-model:current-page="recordFilter.page"
              v-model:page-size="recordFilter.per_page"
              :total="recordsTotal"
              :page-sizes="[10, 20, 50, 100]"
              layout="total, sizes, prev, pager, next, jumper"
              @size-change="loadRecords"
              @current-change="loadRecords"
            />
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- Template Form Dialog -->
    <el-dialog
      v-model="showFormDialog"
      :title="editingTemplate ? '编辑短信模板' : '添加短信模板'"
      width="600px"
      :close-on-click-modal="false"
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="formRules"
        label-width="100px"
      >
        <el-form-item label="模板名称" prop="name">
          <el-input v-model="formData.name" placeholder="请输入模板名称" maxlength="50" show-word-limit />
        </el-form-item>
        <el-form-item label="模板编码" prop="code">
          <el-input v-model="formData.code" placeholder="请输入模板编码（阿里云模板CODE）" maxlength="50" />
        </el-form-item>
        <el-form-item label="模板类型" prop="type">
          <el-select v-model="formData.type" placeholder="请选择模板类型" style="width: 100%">
            <el-option
              v-for="(item, key) in SMS_TEMPLATE_TYPE_MAP"
              :key="key"
              :label="item.label"
              :value="key"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="短信签名" prop="sign_name">
          <el-input v-model="formData.sign_name" placeholder="请输入短信签名" maxlength="20" />
        </el-form-item>
        <el-form-item label="模板内容" prop="content">
          <el-input
            v-model="formData.content"
            type="textarea"
            :rows="4"
            placeholder="请输入模板内容，变量使用 ${变量名} 格式"
            maxlength="500"
            show-word-limit
          />
          <div class="form-tip">
            变量格式：${code}、${name}、${amount} 等
          </div>
        </el-form-item>
        <el-form-item label="变量列表">
          <div class="variables-editor">
            <el-tag
              v-for="(v, index) in formData.variables"
              :key="index"
              closable
              @close="removeVariable(index)"
              class="var-tag"
            >
              {{ v }}
            </el-tag>
            <el-input
              v-if="showVariableInput"
              ref="variableInputRef"
              v-model="newVariable"
              size="small"
              style="width: 100px"
              @keyup.enter="addVariable"
              @blur="addVariable"
            />
            <el-button v-else size="small" @click="showVariableInput = true">
              + 添加变量
            </el-button>
          </div>
          <div class="form-tip">
            添加模板中使用的变量名（不含${}）
          </div>
        </el-form-item>
        <el-form-item label="备注说明">
          <el-input
            v-model="formData.description"
            type="textarea"
            :rows="2"
            placeholder="请输入备注说明（可选）"
            maxlength="200"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showFormDialog = false">取消</el-button>
        <el-button type="primary" :loading="formSubmitting" @click="submitForm">
          确定
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>


<script setup lang="ts">
import { ref, reactive, onMounted, nextTick } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import {
  Plus, Search, Document, CircleCheck, Promotion, Select, CloseBold, Calendar, List
} from '@element-plus/icons-vue'
import {
  getSmsTemplateList,
  getSmsTemplate,
  createSmsTemplate,
  updateSmsTemplate,
  deleteSmsTemplate,
  toggleSmsTemplateStatus,
  getSmsSendRecords,
  getSmsStatistics,
  SMS_TEMPLATE_TYPE_MAP,
  SMS_TEMPLATE_STATUS_MAP,
  SMS_RECORD_STATUS_MAP,
  getTypeLabel,
  getTypeColor,
  getStatusLabel,
  getStatusType,
  getRecordStatusLabel,
  getRecordStatusType,
  type SmsTemplate,
  type SmsSendRecord,
  type SmsStatistics,
  type SmsTemplateType
} from '@/api/smsTemplate'

// Active tab
const activeTab = ref('templates')

// Statistics
const statistics = ref<SmsStatistics>({
  total_templates: 0,
  enabled_templates: 0,
  total_sent: 0,
  success_sent: 0,
  failed_sent: 0,
  today_sent: 0
})

// Templates state
const templates = ref<SmsTemplate[]>([])
const templatesLoading = ref(false)
const templatesTotal = ref(0)
const templateFilter = reactive({
  keyword: '',
  type: '' as SmsTemplateType | '',
  status: '',
  page: 1,
  per_page: 20
})

// Records state
const records = ref<SmsSendRecord[]>([])
const recordsLoading = ref(false)
const recordsTotal = ref(0)
const recordDateRange = ref<[string, string] | null>(null)
const recordFilter = reactive({
  template_id: '',
  phone: '',
  status: '',
  page: 1,
  per_page: 20
})

// Form state
const showFormDialog = ref(false)
const editingTemplate = ref<SmsTemplate | null>(null)
const formRef = ref<FormInstance>()
const formSubmitting = ref(false)
const formData = reactive({
  name: '',
  code: '',
  type: '' as SmsTemplateType | '',
  sign_name: '',
  content: '',
  variables: [] as string[],
  description: ''
})

// Variable input
const showVariableInput = ref(false)
const newVariable = ref('')
const variableInputRef = ref<HTMLInputElement>()

const formRules: FormRules = {
  name: [
    { required: true, message: '请输入模板名称', trigger: 'blur' },
    { max: 50, message: '模板名称不能超过50个字符', trigger: 'blur' }
  ],
  code: [
    { required: true, message: '请输入模板编码', trigger: 'blur' },
    { max: 50, message: '模板编码不能超过50个字符', trigger: 'blur' }
  ],
  type: [
    { required: true, message: '请选择模板类型', trigger: 'change' }
  ],
  sign_name: [
    { required: true, message: '请输入短信签名', trigger: 'blur' },
    { max: 20, message: '短信签名不能超过20个字符', trigger: 'blur' }
  ],
  content: [
    { required: true, message: '请输入模板内容', trigger: 'blur' },
    { max: 500, message: '模板内容不能超过500个字符', trigger: 'blur' }
  ]
}

// Format date time
function formatDateTime(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

// Handle tab change
function handleTabChange(tab: string) {
  if (tab === 'records' && records.value.length === 0) {
    loadRecords()
  }
}

// Load statistics
async function loadStatistics() {
  try {
    statistics.value = await getSmsStatistics()
  } catch (error) {
    console.error('Failed to load statistics:', error)
  }
}

// Load templates
async function loadTemplates() {
  templatesLoading.value = true
  try {
    const params: any = {
      ...templateFilter,
      type: templateFilter.type || undefined,
      status: templateFilter.status || undefined,
      keyword: templateFilter.keyword || undefined
    }
    const result = await getSmsTemplateList(params)
    templates.value = result.data || []
    templatesTotal.value = result.total || 0
  } catch (error) {
    console.error('Failed to load templates:', error)
    templates.value = []
    templatesTotal.value = 0
  } finally {
    templatesLoading.value = false
  }
}

// Search templates
function searchTemplates() {
  templateFilter.page = 1
  loadTemplates()
}

function resetTemplateSearch() {
  templateFilter.keyword = ''
  templateFilter.type = ''
  templateFilter.status = ''
  templateFilter.page = 1
  loadTemplates()
}


// Load records
async function loadRecords() {
  recordsLoading.value = true
  try {
    const params: any = {
      ...recordFilter,
      template_id: recordFilter.template_id || undefined,
      phone: recordFilter.phone || undefined,
      status: recordFilter.status || undefined
    }
    if (recordDateRange.value) {
      params.start_date = recordDateRange.value[0]
      params.end_date = recordDateRange.value[1]
    }
    const result = await getSmsSendRecords(params)
    records.value = result.data || []
    recordsTotal.value = result.total || 0
  } catch (error) {
    console.error('Failed to load records:', error)
    records.value = []
    recordsTotal.value = 0
  } finally {
    recordsLoading.value = false
  }
}

// Search records
function searchRecords() {
  recordFilter.page = 1
  loadRecords()
}

function resetRecordSearch() {
  recordFilter.template_id = ''
  recordFilter.phone = ''
  recordFilter.status = ''
  recordDateRange.value = null
  recordFilter.page = 1
  loadRecords()
}

// View records for specific template
function viewRecords(template: SmsTemplate) {
  recordFilter.template_id = template.id
  activeTab.value = 'records'
  loadRecords()
}

// Show create dialog
function showCreateDialog() {
  editingTemplate.value = null
  resetForm()
  showFormDialog.value = true
}

// Edit template
async function editTemplate(template: SmsTemplate) {
  try {
    const detail = await getSmsTemplate(template.id)
    editingTemplate.value = detail
    formData.name = detail.name
    formData.code = detail.code
    formData.type = detail.type
    formData.sign_name = detail.sign_name
    formData.content = detail.content
    formData.variables = [...(detail.variables || [])]
    formData.description = detail.description || ''
    showFormDialog.value = true
  } catch (error) {
    ElMessage.error('获取模板详情失败')
  }
}

// Reset form
function resetForm() {
  formData.name = ''
  formData.code = ''
  formData.type = ''
  formData.sign_name = ''
  formData.content = ''
  formData.variables = []
  formData.description = ''
  formRef.value?.resetFields()
}

// Add variable
function addVariable() {
  const v = newVariable.value.trim()
  if (v && !formData.variables.includes(v)) {
    formData.variables.push(v)
  }
  newVariable.value = ''
  showVariableInput.value = false
}

// Remove variable
function removeVariable(index: number) {
  formData.variables.splice(index, 1)
}

// Submit form
async function submitForm() {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
  } catch {
    return
  }

  formSubmitting.value = true
  try {
    const data = {
      name: formData.name,
      code: formData.code,
      type: formData.type as SmsTemplateType,
      sign_name: formData.sign_name,
      content: formData.content,
      variables: formData.variables,
      description: formData.description || undefined
    }

    if (editingTemplate.value) {
      await updateSmsTemplate(editingTemplate.value.id, data)
      ElMessage.success('模板更新成功')
    } else {
      await createSmsTemplate(data)
      ElMessage.success('模板创建成功')
    }

    showFormDialog.value = false
    loadTemplates()
    loadStatistics()
  } catch (error: any) {
    const msg = error?.response?.data?.error || '操作失败'
    ElMessage.error(msg)
  } finally {
    formSubmitting.value = false
  }
}

// Toggle status
async function toggleStatus(template: SmsTemplate) {
  try {
    await toggleSmsTemplateStatus(template.id)
    ElMessage.success(template.status === 'enabled' ? '模板已禁用' : '模板已启用')
    loadTemplates()
    loadStatistics()
  } catch (error: any) {
    const msg = error?.response?.data?.error || '操作失败'
    ElMessage.error(msg)
  }
}

// Delete template
async function handleDelete(template: SmsTemplate) {
  try {
    await deleteSmsTemplate(template.id)
    ElMessage.success('模板删除成功')
    loadTemplates()
    loadStatistics()
  } catch (error: any) {
    const msg = error?.response?.data?.error || '删除失败'
    ElMessage.error(msg)
  }
}

// Initialize
onMounted(() => {
  loadStatistics()
  loadTemplates()
})
</script>


<style scoped>
.sms-template-list {
  padding: 20px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  position: relative;
  overflow: hidden;
}

.stat-card :deep(.el-card__body) {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px;
}

.stat-content {
  z-index: 1;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
}

.stat-label {
  font-size: 13px;
  color: #909399;
  margin-top: 4px;
}

.stat-icon {
  color: #409EFF;
  opacity: 0.3;
}

.stat-card.success .stat-icon {
  color: #67C23A;
}

.stat-card.danger .stat-icon {
  color: #F56C6C;
}

.list-card {
  margin-bottom: 20px;
}

.tab-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 16px;
}

.search-form {
  flex: 1;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.template-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.name-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.content-text {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  text-overflow: ellipsis;
}

.error-text {
  color: #F56C6C;
  display: -webkit-box;
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.var-tag {
  margin-right: 6px;
  margin-bottom: 4px;
}

.variables-editor {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

:deep(.el-tabs__item) {
  display: flex;
  align-items: center;
  gap: 4px;
}
</style>
