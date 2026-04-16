<template>
  <el-dialog
    v-model="visible"
    title="批量导入会员"
    width="900px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div class="member-import">
      <!-- Import Mode Selection -->
      <div v-show="currentStep === -1" class="step-content">
        <el-alert
          title="选择导入模式"
          type="info"
          :closable="false"
          show-icon
          style="margin-bottom: 20px"
        >
          <template #default>
            <p style="margin: 5px 0 0 0;">请选择您要进行的操作类型</p>
          </template>
        </el-alert>

        <div class="mode-selection">
          <el-card class="mode-card" shadow="hover" @click="selectMode('create')">
            <div class="mode-icon">
              <el-icon size="48" color="#409EFF"><Plus /></el-icon>
            </div>
            <h3>新增会员</h3>
            <p>批量创建新会员，需要填写昵称、手机号等基本信息</p>
          </el-card>

          <el-card class="mode-card" shadow="hover" @click="selectMode('update')">
            <div class="mode-icon">
              <el-icon size="48" color="#67C23A"><Edit /></el-icon>
            </div>
            <h3>更新等级</h3>
            <p>批量更新现有会员的等级信息（不可修改余额和积分）</p>
          </el-card>
        </div>

        <div class="action-buttons">
          <el-button @click="handleClose">取消</el-button>
        </div>
      </div>

      <!-- Step indicator -->
      <el-steps v-show="currentStep >= 0" :active="currentStep" finish-status="success" simple style="margin-bottom: 20px">
        <el-step title="下载模板" />
        <el-step title="上传文件" />
        <el-step title="数据预览" />
        <el-step title="导入结果" />
      </el-steps>

      <!-- Step 1: Download Template -->
      <div v-show="currentStep === 0" class="step-content">
        <el-alert
          title="操作说明"
          type="info"
          :closable="false"
          show-icon
          style="margin-bottom: 20px"
        >
          <template #default>
            <ol style="margin: 10px 0 0 0; padding-left: 20px;">
              <li>点击下载会员导入模板</li>
              <li>按照模板格式填写会员信息</li>
              <li>上传填写好的Excel文件</li>
              <li>系统会自动解析并批量导入会员</li>
            </ol>
          </template>
        </el-alert>

        <!-- Security warning for update mode -->
        <el-alert
          v-if="importMode === 'update'"
          title="安全提示"
          type="warning"
          :closable="false"
          show-icon
          style="margin-bottom: 20px"
        >
          <template #default>
            <p style="margin: 5px 0 0 0;">
              为保障数据安全，导入更新功能仅支持修改会员等级，不支持修改余额和积分。
            </p>
          </template>
        </el-alert>

        <div class="template-info">
          <h4>模板字段说明：</h4>
          <el-table :data="currentTemplateFields" border size="small" style="margin-top: 10px">
            <el-table-column prop="field" label="字段名" width="120" />
            <el-table-column prop="required" label="是否必填" width="100">
              <template #default="{ row }">
                <el-tag :type="row.required ? 'danger' : 'info'" size="small">
                  {{ row.required ? '必填' : '选填' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="description" label="说明" />
            <el-table-column prop="example" label="示例" width="150" />
          </el-table>
        </div>

        <div class="download-section">
          <el-button type="primary" size="large" @click="downloadTemplate">
            <el-icon><Download /></el-icon>
            下载导入模板
          </el-button>
        </div>

        <div class="action-buttons">
          <el-button @click="currentStep = -1">返回选择</el-button>
          <el-button type="primary" @click="currentStep = 1">下一步：上传文件</el-button>
        </div>
      </div>

      <!-- Step 2: Upload File -->
      <div v-show="currentStep === 1" class="step-content">
        <el-upload
          ref="uploadRef"
          class="upload-area"
          drag
          :auto-upload="false"
          :limit="1"
          accept=".xlsx,.xls"
          :on-change="handleFileChange"
          :on-exceed="handleExceed"
        >
          <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
          <div class="el-upload__text">
            将文件拖到此处，或<em>点击上传</em>
          </div>
          <template #tip>
            <div class="el-upload__tip">
              只能上传 xlsx/xls 文件，文件大小不超过 10MB
            </div>
          </template>
        </el-upload>

        <div class="action-buttons">
          <el-button @click="currentStep = 0">上一步</el-button>
          <el-button type="primary" @click="parseFile" :loading="parsing" :disabled="!selectedFile">
            解析文件
          </el-button>
        </div>
      </div>

      <!-- Step 3: Preview Data -->
      <div v-show="currentStep === 2" class="step-content">
        <el-alert
          v-if="parseErrors.length > 0"
          title="解析警告"
          type="warning"
          :closable="false"
          show-icon
          style="margin-bottom: 15px"
        >
          <template #default>
            <ul style="margin: 5px 0 0 0; padding-left: 20px;">
              <li v-for="(error, index) in parseErrors" :key="index">{{ error }}</li>
            </ul>
          </template>
        </el-alert>

        <div class="preview-stats">
          <el-tag type="success">有效数据: {{ validItems.length }} 条</el-tag>
          <el-tag type="danger" v-if="invalidItems.length > 0">无效数据: {{ invalidItems.length }} 条</el-tag>
        </div>

        <el-table :data="previewData" border max-height="400" style="margin-top: 15px">
          <el-table-column type="index" label="序号" width="60" />
          <el-table-column prop="nickname" label="昵称" width="120">
            <template #default="{ row }">
              <span :class="{ 'text-danger': !row.nickname }">
                {{ row.nickname || '未填写' }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="phone" label="手机号" width="130" />
          <el-table-column prop="level" label="等级" width="100">
            <template #default="{ row }">
              {{ getLevelLabel(row.level) }}
            </template>
          </el-table-column>
          <el-table-column prop="valid" label="状态" width="80">
            <template #default="{ row }">
              <el-tag :type="row.valid ? 'success' : 'danger'" size="small">
                {{ row.valid ? '有效' : '无效' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="error" label="错误原因" min-width="150">
            <template #default="{ row }">
              <span class="text-danger">{{ row.error || '-' }}</span>
            </template>
          </el-table-column>
        </el-table>

        <div class="action-buttons">
          <el-button @click="resetUpload">重新上传</el-button>
          <el-button 
            type="primary" 
            @click="submitImport" 
            :loading="submitting"
            :disabled="validItems.length === 0"
          >
            确认导入 ({{ validItems.length }} 条)
          </el-button>
        </div>
      </div>

      <!-- Step 4: Result -->
      <div v-show="currentStep === 3" class="step-content">
        <el-result
          :icon="resultIcon"
          :title="resultTitle"
          :sub-title="resultSubTitle"
        >
          <template #extra>
            <div v-if="failedItems.length > 0" class="failed-list">
              <h4 style="margin-bottom: 10px">失败记录：</h4>
              <el-table :data="failedItems" border max-height="300">
                <el-table-column type="index" label="序号" width="60" />
                <el-table-column prop="nickname" label="昵称" width="120" />
                <el-table-column prop="phone" label="手机号" width="130" />
                <el-table-column prop="reason" label="失败原因" />
              </el-table>
            </div>
            <div class="result-actions">
              <el-button v-if="failedItems.length > 0" @click="downloadFailedList">
                下载失败记录
              </el-button>
              <el-button type="primary" @click="handleClose">完成</el-button>
            </div>
          </template>
        </el-result>
      </div>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage, type UploadInstance, type UploadFile, type UploadRawFile } from 'element-plus'
import { Download, UploadFilled, Plus, Edit } from '@element-plus/icons-vue'
import { importMembers, importMembersPreview, importMembersConfirm, getLevelLabel, type MemberImportItem, type MemberImportUpdateItem, type MemberLevel } from '@/api/member'

async function getXLSX() {
  return import('xlsx')
}

// Props
const props = defineProps<{
  modelValue: boolean
}>()

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

// Computed
const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

// Import mode: 'create' for new members, 'update' for level updates
const importMode = ref<'create' | 'update'>('create')

// Template fields for create mode - matches export format
const createTemplateFields = [
  { field: '会员ID', required: false, description: '导入时忽略，仅用于与导出格式一致', example: '' },
  { field: '昵称', required: true, description: '会员昵称，用于显示', example: '张三' },
  { field: '手机号', required: false, description: '11位手机号码', example: '13800138000' },
  { field: '等级', required: false, description: 'normal/silver/gold/platinum/diamond', example: 'normal' },
  { field: '累计消费', required: false, description: '导入时忽略，仅用于与导出格式一致', example: '' },
  { field: '积分', required: false, description: '导入时忽略，仅用于与导出格式一致', example: '' },
  { field: '注册时间', required: false, description: '导入时忽略，仅用于与导出格式一致', example: '' },
  { field: '上级推荐人', required: false, description: '导入时忽略，仅用于与导出格式一致', example: '' }
]

// Template fields for update mode
const updateTemplateFields = [
  { field: '会员ID', required: true, description: '会员唯一标识', example: 'abc123-def456' },
  { field: '等级', required: true, description: 'normal/silver/gold/platinum/diamond', example: 'gold' },
  { field: '备注', required: false, description: '更新备注', example: '批量升级' }
]

// Current template fields based on mode
const currentTemplateFields = computed(() => 
  importMode.value === 'create' ? createTemplateFields : updateTemplateFields
)

// Refs
const uploadRef = ref<UploadInstance>()
const currentStep = ref(-1) // Start with mode selection
const parsing = ref(false)
const submitting = ref(false)
const selectedFile = ref<UploadRawFile | null>(null)

// Preview data for create mode
interface PreviewItem {
  nickname: string
  phone?: string
  level?: MemberLevel
  valid: boolean
  error?: string
}

// Preview data for update mode
interface UpdatePreviewItem {
  member_id: string
  nickname?: string
  current_level?: string
  new_level: string
  valid: boolean
  error?: string
}

const previewData = ref<PreviewItem[]>([])
const updatePreviewData = ref<UpdatePreviewItem[]>([])
const parseErrors = ref<string[]>([])

// Result data
const importResult = ref<{ success: number; failed: number } | null>(null)
const failedItems = ref<Array<{ nickname: string; phone?: string; member_id?: string; reason: string }>>([])

// Mode selection
function selectMode(mode: 'create' | 'update') {
  importMode.value = mode
  currentStep.value = 0
}

// Computed
const validItems = computed(() => 
  importMode.value === 'create' 
    ? previewData.value.filter(item => item.valid)
    : updatePreviewData.value.filter(item => item.valid)
)
const invalidItems = computed(() => 
  importMode.value === 'create'
    ? previewData.value.filter(item => !item.valid)
    : updatePreviewData.value.filter(item => !item.valid)
)

const resultIcon = computed(() => {
  if (!importResult.value) return 'info'
  if (importResult.value.failed === 0) return 'success'
  if (importResult.value.success === 0) return 'error'
  return 'warning'
})

const resultTitle = computed(() => {
  if (!importResult.value) return ''
  if (importResult.value.failed === 0) return '导入成功'
  if (importResult.value.success === 0) return '导入失败'
  return '部分导入成功'
})

const resultSubTitle = computed(() => {
  if (!importResult.value) return ''
  return `成功: ${importResult.value.success} 条，失败: ${importResult.value.failed} 条`
})

// Download template
async function downloadTemplate() {
  const XLSX = await getXLSX()
  const wb = XLSX.utils.book_new()
  
  if (importMode.value === 'create') {
    // Sample data for create template - matches export format
    const sampleData = [
      {
        '会员ID': '',
        '昵称': '示例用户1',
        '手机号': '13800138001',
        '等级': 'normal',
        '累计消费': '',
        '积分': '',
        '注册时间': '',
        '上级推荐人': ''
      },
      {
        '会员ID': '',
        '昵称': '示例用户2',
        '手机号': '13800138002',
        '等级': 'silver',
        '累计消费': '',
        '积分': '',
        '注册时间': '',
        '上级推荐人': ''
      }
    ]

    const ws = XLSX.utils.json_to_sheet(sampleData)
    ws['!cols'] = [
      { wch: 36 },  // 会员ID
      { wch: 15 },  // 昵称
      { wch: 15 },  // 手机号
      { wch: 12 },  // 等级
      { wch: 12 },  // 累计消费
      { wch: 10 },  // 积分
      { wch: 20 },  // 注册时间
      { wch: 15 }   // 上级推荐人
    ]
    XLSX.utils.book_append_sheet(wb, ws, '会员导入模板')
    const fileName = `会员导入模板_${new Date().toISOString().slice(0, 10)}.xlsx`
    XLSX.writeFile(wb, fileName)
  } else {
    // Sample data for update template
    const sampleData = [
      {
        '会员ID': 'abc123-def456-ghi789',
        '等级': 'gold',
        '备注': '批量升级'
      },
      {
        '会员ID': 'xyz789-uvw456-rst123',
        '等级': 'platinum',
        '备注': ''
      }
    ]

    const ws = XLSX.utils.json_to_sheet(sampleData)
    ws['!cols'] = [
      { wch: 36 },  // 会员ID
      { wch: 12 },  // 等级
      { wch: 20 }   // 备注
    ]
    XLSX.utils.book_append_sheet(wb, ws, '会员等级更新模板')
    const fileName = `会员等级更新模板_${new Date().toISOString().slice(0, 10)}.xlsx`
    XLSX.writeFile(wb, fileName)
  }
  
  ElMessage.success('模板下载成功')
}

// Handle file selection
function handleFileChange(file: UploadFile) {
  selectedFile.value = file.raw || null
}

function handleExceed() {
  ElMessage.warning('只能上传一个文件，请先删除已选文件')
}

// Parse uploaded file
async function parseFile() {
  if (!selectedFile.value) {
    ElMessage.warning('请先选择文件')
    return
  }

  parsing.value = true
  parseErrors.value = []
  previewData.value = []
  updatePreviewData.value = []

  try {
    const data = await readExcelFile(selectedFile.value)
    
    if (data.length === 0) {
      ElMessage.error('文件中没有数据')
      return
    }

    if (importMode.value === 'create') {
      // Parse for create mode - matches export format
      const results: PreviewItem[] = []
      const phoneSet = new Set<string>()
      const validLevels = ['normal', 'silver', 'gold', 'platinum', 'diamond']
      
      for (let i = 0; i < data.length; i++) {
        const row = data[i]
        const nickname = String(row['昵称'] || '').trim()
        const phone = String(row['手机号'] || '').trim()
        const levelStr = String(row['等级'] || '').trim().toLowerCase()
        
        // Determine level - default to 'normal' if not specified or invalid
        let level: MemberLevel = 'normal'
        if (levelStr && validLevels.includes(levelStr)) {
          level = levelStr as MemberLevel
        }
        
        const item: PreviewItem = {
          nickname,
          phone: phone || undefined,
          level,
          valid: true
        }

        if (!nickname) {
          item.valid = false
          item.error = '昵称不能为空'
        } else if (phone && !/^1[3-9]\d{9}$/.test(phone)) {
          item.valid = false
          item.error = '手机号格式不正确'
        } else if (phone && phoneSet.has(phone)) {
          item.valid = false
          item.error = '手机号重复'
        }

        if (phone) {
          phoneSet.add(phone)
        }

        results.push(item)
      }

      previewData.value = results
    } else {
      // Parse for update mode
      const validLevels = ['normal', 'silver', 'gold', 'platinum', 'diamond']
      const results: UpdatePreviewItem[] = []
      const memberIdSet = new Set<string>()
      
      for (let i = 0; i < data.length; i++) {
        const row = data[i]
        const memberId = String(row['会员ID'] || '').trim()
        const level = String(row['等级'] || '').trim().toLowerCase()
        
        const item: UpdatePreviewItem = {
          member_id: memberId,
          new_level: level,
          valid: true
        }

        if (!memberId) {
          item.valid = false
          item.error = '会员ID不能为空'
        } else if (memberIdSet.has(memberId)) {
          item.valid = false
          item.error = '会员ID重复'
        } else if (!level) {
          item.valid = false
          item.error = '等级不能为空'
        } else if (!validLevels.includes(level)) {
          item.valid = false
          item.error = '无效的等级值，应为: normal/silver/gold/platinum/diamond'
        }

        if (memberId) {
          memberIdSet.add(memberId)
        }

        results.push(item)
      }

      updatePreviewData.value = results
      
      // Call preview API to validate member IDs
      if (results.filter(r => r.valid).length > 0) {
        try {
          const previewReq = results.filter(r => r.valid).map(r => ({
            member_id: r.member_id,
            level: r.new_level as MemberLevel
          }))
          const previewResult = await importMembersPreview(previewReq)
          
          // Update preview data with server validation results
          previewResult.items.forEach(serverItem => {
            const localItem = updatePreviewData.value.find(i => i.member_id === serverItem.member_id)
            if (localItem) {
              localItem.nickname = serverItem.nickname
              localItem.current_level = serverItem.current_level
              if (serverItem.status !== 'valid') {
                localItem.valid = false
                localItem.error = serverItem.error || '会员不存在'
              }
            }
          })
        } catch (err) {
          console.error('Preview API error:', err)
        }
      }
    }
    
    if (invalidItems.value.length > 0) {
      parseErrors.value.push(`${invalidItems.value.length} 条数据存在问题，请检查`)
    }

    currentStep.value = 2
  } catch (error: any) {
    console.error('Failed to parse file:', error)
    ElMessage.error(error.message || '文件解析失败')
  } finally {
    parsing.value = false
  }
}

// Read Excel file
async function readExcelFile(file: File): Promise<any[]> {
  const XLSX = await getXLSX()

  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    
    reader.onload = (e) => {
      try {
        const data = e.target?.result
        const workbook = XLSX.read(data, { type: 'binary' })
        const sheetName = workbook.SheetNames[0]
        const worksheet = workbook.Sheets[sheetName]
        const jsonData = XLSX.utils.sheet_to_json(worksheet)
        resolve(jsonData)
      } catch {
        reject(new Error('Excel文件解析失败，请检查文件格式'))
      }
    }
    
    reader.onerror = () => {
      reject(new Error('文件读取失败'))
    }
    
    reader.readAsBinaryString(file)
  })
}

// Reset upload
function resetUpload() {
  selectedFile.value = null
  previewData.value = []
  updatePreviewData.value = []
  parseErrors.value = []
  uploadRef.value?.clearFiles()
  currentStep.value = 1
}

// Submit import
async function submitImport() {
  if (validItems.value.length === 0) {
    ElMessage.warning('没有有效的导入数据')
    return
  }

  submitting.value = true
  try {
    if (importMode.value === 'create') {
      // Create mode - import new members
      const importData: MemberImportItem[] = (validItems.value as PreviewItem[]).map(item => ({
        nickname: item.nickname,
        phone: item.phone,
        level: item.level
      }))

      const result = await importMembers(importData)
      
      importResult.value = {
        success: result.success,
        failed: result.failed
      }
      
      failedItems.value = []
      if (result.errors && result.errors.length > 0) {
        result.errors.forEach((error, index) => {
          const item = validItems.value[index] as PreviewItem
          if (item) {
            failedItems.value.push({
              nickname: item.nickname,
              phone: item.phone,
              reason: error
            })
          }
        })
      }
    } else {
      // Update mode - update member levels
      const updateData: MemberImportUpdateItem[] = (validItems.value as UpdatePreviewItem[]).map(item => ({
        member_id: item.member_id,
        level: item.new_level as MemberLevel
      }))

      const result = await importMembersConfirm(updateData)
      
      importResult.value = {
        success: result.success,
        failed: result.failed
      }
      
      failedItems.value = []
      if (result.errors && result.errors.length > 0) {
        result.errors.forEach((error, index) => {
          const item = validItems.value[index] as UpdatePreviewItem
          if (item) {
            failedItems.value.push({
              nickname: item.nickname || '',
              member_id: item.member_id,
              reason: error
            })
          }
        })
      }
    }
    
    currentStep.value = 3
    
    if (importResult.value && importResult.value.success > 0) {
      emit('success')
    }
  } catch (error: any) {
    console.error('Failed to import members:', error)
    ElMessage.error(error?.response?.data?.message || '导入失败')
  } finally {
    submitting.value = false
  }
}

// Download failed list
async function downloadFailedList() {
  if (failedItems.value.length === 0) return

  const XLSX = await getXLSX()
  const wb = XLSX.utils.book_new()
  
  if (importMode.value === 'create') {
    const exportData = failedItems.value.map(item => ({
      '昵称': item.nickname,
      '手机号': item.phone || '',
      '失败原因': item.reason
    }))
    
    const ws = XLSX.utils.json_to_sheet(exportData)
    ws['!cols'] = [{ wch: 15 }, { wch: 15 }, { wch: 40 }]
    
    XLSX.utils.book_append_sheet(wb, ws, '导入失败记录')
  } else {
    const exportData = failedItems.value.map(item => ({
      '会员ID': item.member_id || '',
      '昵称': item.nickname,
      '失败原因': item.reason
    }))
    
    const ws = XLSX.utils.json_to_sheet(exportData)
    ws['!cols'] = [{ wch: 36 }, { wch: 15 }, { wch: 40 }]
    
    XLSX.utils.book_append_sheet(wb, ws, '更新失败记录')
  }
  
  XLSX.writeFile(wb, `会员导入失败记录_${new Date().toISOString().slice(0, 10)}.xlsx`)
}

// Close handler
function handleClose() {
  visible.value = false
  resetState()
}

// Reset state
function resetState() {
  currentStep.value = -1 // Start with mode selection
  importMode.value = 'create'
  selectedFile.value = null
  previewData.value = []
  updatePreviewData.value = []
  parseErrors.value = []
  importResult.value = null
  failedItems.value = []
  uploadRef.value?.clearFiles()
}

// Watch for dialog open
watch(() => props.modelValue, (val) => {
  if (val) {
    resetState()
  }
})
</script>

<style scoped>
.member-import {
  min-height: 400px;
}

.step-content {
  padding: 20px 0;
}

.mode-selection {
  display: flex;
  gap: 20px;
  justify-content: center;
  margin: 30px 0;
}

.mode-card {
  width: 280px;
  cursor: pointer;
  text-align: center;
  transition: all 0.3s;
}

.mode-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.mode-icon {
  margin-bottom: 15px;
}

.mode-card h3 {
  margin: 0 0 10px 0;
  font-size: 18px;
  color: #303133;
}

.mode-card p {
  margin: 0;
  font-size: 14px;
  color: #909399;
  line-height: 1.5;
}

.template-info {
  margin-bottom: 20px;
}

.template-info h4 {
  margin: 0;
  font-size: 14px;
  color: #606266;
}

.download-section {
  text-align: center;
  padding: 30px 0;
}

.upload-area {
  width: 100%;
}

.upload-area :deep(.el-upload-dragger) {
  width: 100%;
}

.preview-stats {
  display: flex;
  gap: 10px;
}

.action-buttons {
  margin-top: 30px;
  display: flex;
  justify-content: center;
  gap: 15px;
}

.text-danger {
  color: #f56c6c;
}

.failed-list {
  margin-bottom: 20px;
  width: 100%;
  text-align: left;
}

.failed-list h4 {
  margin: 0;
  font-size: 14px;
  color: #606266;
}

.result-actions {
  display: flex;
  gap: 10px;
  justify-content: center;
}
</style>
