<template>
  <el-dialog
    v-model="visible"
    title="批量发货（厂家代发）"
    width="900px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div class="batch-shipment">
      <!-- Step indicator -->
      <el-steps :active="currentStep" finish-status="success" simple style="margin-bottom: 20px">
        <el-step title="下载模板" />
        <el-step title="上传文件" />
        <el-step title="数据预览" />
        <el-step title="发货结果" />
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
              <li>点击下载待发货订单模板，模板中包含所有待发货订单信息</li>
              <li>将模板发送给厂家，厂家填写快递公司和运单号</li>
              <li>厂家填写完成后，上传填写好的Excel文件</li>
              <li>系统会自动解析并批量更新发货状态</li>
            </ol>
          </template>
        </el-alert>

        <div class="download-section">
          <el-button type="primary" size="large" @click="downloadTemplate" :loading="downloading">
            <el-icon><Download /></el-icon>
            下载待发货订单模板
          </el-button>
          <p class="tip">模板包含 {{ pendingCount }} 个待发货订单</p>
        </div>

        <div class="action-buttons">
          <el-button @click="handleClose">取消</el-button>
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
          <el-table-column prop="order_no" label="订单号" width="180" />
          <el-table-column prop="receiver_name" label="收货人" width="100" />
          <el-table-column prop="express_company" label="快递公司" width="120">
            <template #default="{ row }">
              <span :class="{ 'text-danger': !row.express_company }">
                {{ row.express_company || '未填写' }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="express_no" label="运单号" width="180">
            <template #default="{ row }">
              <span :class="{ 'text-danger': !row.express_no }">
                {{ row.express_no || '未填写' }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="row.valid ? 'success' : 'danger'" size="small">
                {{ row.valid ? '有效' : '无效' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="error" label="错误原因">
            <template #default="{ row }">
              <span class="text-danger">{{ row.error || '-' }}</span>
            </template>
          </el-table-column>
        </el-table>

        <div class="action-buttons">
          <el-button @click="resetUpload">重新上传</el-button>
          <el-button 
            type="primary" 
            @click="submitBatchShip" 
            :loading="submitting"
            :disabled="validItems.length === 0"
          >
            确认发货 ({{ validItems.length }} 单)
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
              <el-table :data="failedItems" border max-height="300">
                <el-table-column prop="order_no" label="订单号" width="180" />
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
import { Download, UploadFilled } from '@element-plus/icons-vue'
import {
  getPendingShipmentOrders,
  batchShipOrders,
  type PendingShipmentOrder,
  type BatchShipItem
} from '@/api/order'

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

// Refs
const uploadRef = ref<UploadInstance>()
const currentStep = ref(0)
const downloading = ref(false)
const parsing = ref(false)
const submitting = ref(false)
const pendingCount = ref(0)
const selectedFile = ref<UploadRawFile | null>(null)
const pendingOrders = ref<PendingShipmentOrder[]>([])

// Preview data
interface PreviewItem {
  order_id: string
  order_no: string
  receiver_name: string
  express_company: string
  express_no: string
  valid: boolean
  error?: string
}

const previewData = ref<PreviewItem[]>([])
const parseErrors = ref<string[]>([])

// Result data
const shipResult = ref<{ success: number; failed: number } | null>(null)
const failedItems = ref<Array<{ order_no: string; reason: string }>>([])

// Computed
const validItems = computed(() => previewData.value.filter(item => item.valid))
const invalidItems = computed(() => previewData.value.filter(item => !item.valid))

const resultIcon = computed(() => {
  if (!shipResult.value) return 'info'
  if (shipResult.value.failed === 0) return 'success'
  if (shipResult.value.success === 0) return 'error'
  return 'warning'
})

const resultTitle = computed(() => {
  if (!shipResult.value) return ''
  if (shipResult.value.failed === 0) return '批量发货成功'
  if (shipResult.value.success === 0) return '批量发货失败'
  return '部分发货成功'
})

const resultSubTitle = computed(() => {
  if (!shipResult.value) return ''
  return `成功: ${shipResult.value.success} 单，失败: ${shipResult.value.failed} 单`
})

// Load pending orders count
async function loadPendingOrders() {
  try {
    const result = await getPendingShipmentOrders()
    pendingOrders.value = result || []
    pendingCount.value = pendingOrders.value.length
  } catch (error) {
    console.error('Failed to load pending orders:', error)
    pendingOrders.value = []
    pendingCount.value = 0
  }
}

// Download template
async function downloadTemplate() {
  if (!pendingOrders.value || pendingOrders.value.length === 0) {
    ElMessage.warning('没有待发货订单')
    return
  }

  downloading.value = true
  try {
    // Create workbook
    const wb = XLSX.utils.book_new()
    
    // Prepare data for export
    const exportData = pendingOrders.value.map(order => ({
      '订单号': order.order_no,
      '收货人': order.receiver_name,
      '收货电话': order.receiver_phone,
      '收货地址': order.receiver_address,
      '商品信息': order.product_info,
      '订单金额': order.total_amount,
      '下单时间': order.created_at,
      '快递公司': '',  // To be filled by factory
      '运单号': ''     // To be filled by factory
    }))

    // Create worksheet
    const ws = XLSX.utils.json_to_sheet(exportData)
    
    // Set column widths
    ws['!cols'] = [
      { wch: 20 },  // 订单号
      { wch: 10 },  // 收货人
      { wch: 15 },  // 收货电话
      { wch: 40 },  // 收货地址
      { wch: 30 },  // 商品信息
      { wch: 10 },  // 订单金额
      { wch: 20 },  // 下单时间
      { wch: 15 },  // 快递公司
      { wch: 20 }   // 运单号
    ]

    // Add worksheet to workbook
    XLSX.utils.book_append_sheet(wb, ws, '待发货订单')

    // Generate file and download
    const fileName = `待发货订单_${new Date().toISOString().slice(0, 10)}.xlsx`
    XLSX.writeFile(wb, fileName)
    
    ElMessage.success('模板下载成功')
  } catch (error) {
    console.error('Failed to download template:', error)
    ElMessage.error('模板下载失败')
  } finally {
    downloading.value = false
  }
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

  try {
    const data = await readExcelFile(selectedFile.value)
    
    if (data.length === 0) {
      ElMessage.error('文件中没有数据')
      return
    }

    // Create order map for validation
    const orderMap = new Map<string, PendingShipmentOrder>()
    pendingOrders.value.forEach(order => {
      orderMap.set(order.order_no, order)
    })

    // Parse and validate each row
    const results: PreviewItem[] = []
    
    for (let i = 0; i < data.length; i++) {
      const row = data[i]
      const orderNo = String(row['订单号'] || '').trim()
      const expressCompany = String(row['快递公司'] || '').trim()
      const expressNo = String(row['运单号'] || '').trim()
      
      const item: PreviewItem = {
        order_id: '',
        order_no: orderNo,
        receiver_name: String(row['收货人'] || ''),
        express_company: expressCompany,
        express_no: expressNo,
        valid: true
      }

      // Validate
      if (!orderNo) {
        item.valid = false
        item.error = '订单号为空'
      } else if (!orderMap.has(orderNo)) {
        item.valid = false
        item.error = '订单不存在或非待发货状态'
      } else if (!expressCompany) {
        item.valid = false
        item.error = '快递公司未填写'
      } else if (!expressNo) {
        item.valid = false
        item.error = '运单号未填写'
      } else {
        const order = orderMap.get(orderNo)!
        item.order_id = order.id
      }

      results.push(item)
    }

    previewData.value = results
    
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
function readExcelFile(file: File): Promise<any[]> {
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
  parseErrors.value = []
  uploadRef.value?.clearFiles()
  currentStep.value = 1
}

// Submit batch shipment
async function submitBatchShip() {
  if (validItems.value.length === 0) {
    ElMessage.warning('没有有效的发货数据')
    return
  }

  submitting.value = true
  try {
    const shipData: BatchShipItem[] = validItems.value.map(item => ({
      order_id: item.order_id,
      order_no: item.order_no,
      express_company: item.express_company,
      express_no: item.express_no
    }))

    const result = await batchShipOrders(shipData)
    
    shipResult.value = {
      success: result.success,
      failed: result.failed
    }
    failedItems.value = result.failed_items || []
    
    currentStep.value = 3
    
    if (result.success > 0) {
      emit('success')
    }
  } catch (error: any) {
    console.error('Failed to batch ship:', error)
    ElMessage.error(error?.response?.data?.message || '批量发货失败')
  } finally {
    submitting.value = false
  }
}

// Download failed list
async function downloadFailedList() {
  if (failedItems.value.length === 0) return

  const XLSX = await getXLSX()
  const wb = XLSX.utils.book_new()
  const exportData = failedItems.value.map(item => ({
    '订单号': item.order_no,
    '失败原因': item.reason
  }))
  
  const ws = XLSX.utils.json_to_sheet(exportData)
  ws['!cols'] = [{ wch: 20 }, { wch: 40 }]
  
  XLSX.utils.book_append_sheet(wb, ws, '发货失败记录')
  XLSX.writeFile(wb, `发货失败记录_${new Date().toISOString().slice(0, 10)}.xlsx`)
}

// Close handler
function handleClose() {
  visible.value = false
  resetState()
}

// Reset state
function resetState() {
  currentStep.value = 0
  selectedFile.value = null
  previewData.value = []
  parseErrors.value = []
  shipResult.value = null
  failedItems.value = []
  uploadRef.value?.clearFiles()
}

// Watch for dialog open
watch(() => props.modelValue, (val) => {
  if (val) {
    resetState()
    loadPendingOrders()
  }
})
</script>

<style scoped>
.batch-shipment {
  min-height: 400px;
}

.step-content {
  padding: 20px 0;
}

.download-section {
  text-align: center;
  padding: 40px 0;
}

.download-section .tip {
  margin-top: 15px;
  color: #909399;
  font-size: 14px;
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
}

.result-actions {
  display: flex;
  gap: 10px;
  justify-content: center;
}
</style>
