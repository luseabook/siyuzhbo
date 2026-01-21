<template>
  <div class="sku-editor">
    <!-- 规格属性管理 -->
    <div class="spec-section">
      <div class="section-header">
        <span class="section-title">商品规格</span>
        <el-button type="primary" size="small" @click="addSpec" :disabled="specs.length >= 3">
          <el-icon><Plus /></el-icon>
          添加规格
        </el-button>
      </div>

      <div class="spec-list">
        <div v-for="(spec, specIndex) in specs" :key="specIndex" class="spec-item">
          <div class="spec-header">
            <el-input
              v-model="spec.name"
              placeholder="规格名称，如：颜色、尺码"
              style="width: 200px"
              @change="generateSkuList"
            />
            <el-button type="danger" text @click="removeSpec(specIndex)">
              <el-icon><Delete /></el-icon>
              删除规格
            </el-button>
          </div>
          <div class="spec-values">
            <el-tag
              v-for="(value, valueIndex) in spec.values"
              :key="valueIndex"
              closable
              @close="removeSpecValue(specIndex, valueIndex)"
              class="spec-value-tag"
            >
              {{ value }}
            </el-tag>
            <el-input
              v-model="spec.newValue"
              placeholder="输入规格值后回车"
              size="small"
              style="width: 150px"
              @keyup.enter="addSpecValue(specIndex)"
            >
              <template #append>
                <el-button @click="addSpecValue(specIndex)">
                  <el-icon><Plus /></el-icon>
                </el-button>
              </template>
            </el-input>
          </div>
        </div>
      </div>

      <el-empty v-if="specs.length === 0" description="暂无规格，点击上方按钮添加" :image-size="60" />
    </div>

    <!-- SKU列表 -->
    <div class="sku-section" v-if="skuList.length > 0">
      <div class="section-header">
        <span class="section-title">SKU列表</span>
        <div class="batch-actions">
          <el-button size="small" @click="showBatchPriceDialog = true">批量设置价格</el-button>
          <el-button size="small" @click="showBatchStockDialog = true">批量设置库存</el-button>
        </div>
      </div>

      <el-table :data="skuList" border style="width: 100%">
        <el-table-column label="规格" min-width="200">
          <template #default="{ row }">
            <span>{{ getSpecDisplay(row.spec_values) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="SKU图片" width="120">
          <template #default="{ row, $index }">
            <div class="sku-image-cell">
              <el-upload
                v-if="!row.image"
                class="sku-image-uploader"
                :show-file-list="false"
                :http-request="(options: UploadRequestOptions) => handleSkuImageUpload($index, options)"
                accept="image/*"
              >
                <el-icon class="upload-icon"><Upload /></el-icon>
              </el-upload>
              <div v-else class="sku-image-preview">
                <img :src="row.image" class="sku-image" />
                <el-icon class="remove-icon" @click="removeSkuImage($index)"><Delete /></el-icon>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="价格" width="150">
          <template #default="{ row, $index }">
            <el-input-number
              v-model="row.price"
              :min="0"
              :precision="2"
              :step="1"
              size="small"
              controls-position="right"
              @change="(val: number) => handleSkuPriceChange($index, val)"
            />
          </template>
        </el-table-column>
        <el-table-column label="库存" width="150">
          <template #default="{ row, $index }">
            <el-input-number
              v-model="row.stock"
              :min="0"
              :step="1"
              size="small"
              controls-position="right"
              @change="(val: number) => handleSkuStockChange($index, val)"
            />
          </template>
        </el-table-column>
        <el-table-column label="SKU编码" width="150">
          <template #default="{ row }">
            <el-input v-model="row.sku_code" placeholder="可选" size="small" @change="emitSkuChange" />
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 批量设置价格弹窗 -->
    <el-dialog v-model="showBatchPriceDialog" title="批量设置价格" width="400px">
      <el-form>
        <el-form-item label="统一价格">
          <el-input-number v-model="batchPrice" :min="0" :precision="2" :step="1" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showBatchPriceDialog = false">取消</el-button>
        <el-button type="primary" @click="applyBatchPrice">确定</el-button>
      </template>
    </el-dialog>

    <!-- 批量设置库存弹窗 -->
    <el-dialog v-model="showBatchStockDialog" title="批量设置库存" width="400px">
      <el-form>
        <el-form-item label="统一库存">
          <el-input-number v-model="batchStock" :min="0" :step="1" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showBatchStockDialog = false">取消</el-button>
        <el-button type="primary" @click="applyBatchStock">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Delete, Upload } from '@element-plus/icons-vue'
import type { UploadRequestOptions } from 'element-plus'
import { uploadImage } from '@/api/product'

// Types
export interface SpecItem {
  name: string
  values: string[]
  newValue?: string
}

export interface SkuItem {
  id?: string
  sku_code?: string
  spec_values: Record<string, string>
  price: number
  stock: number
  image?: string
}

// Props
const props = defineProps<{
  modelValue: SkuItem[]
  initialSpecs?: SpecItem[]
}>()

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: SkuItem[]): void
  (e: 'specsChange', specs: SpecItem[]): void
}>()

// Reactive data
const specs = ref<SpecItem[]>([])
const skuList = ref<SkuItem[]>([])
const showBatchPriceDialog = ref(false)
const showBatchStockDialog = ref(false)
const batchPrice = ref<number>(0)
const batchStock = ref<number>(0)

// Initialize specs from props
onMounted(() => {
  if (props.initialSpecs && props.initialSpecs.length > 0) {
    specs.value = props.initialSpecs.map(spec => ({
      name: spec.name,
      values: [...spec.values],
      newValue: ''
    }))
  }
  if (props.modelValue && props.modelValue.length > 0) {
    skuList.value = [...props.modelValue]
  }
})

// Watch for external changes
watch(() => props.modelValue, (newVal) => {
  if (newVal && JSON.stringify(newVal) !== JSON.stringify(skuList.value)) {
    skuList.value = [...newVal]
  }
}, { deep: true })

// Add a new spec group
function addSpec() {
  if (specs.value.length >= 3) {
    ElMessage.warning('最多支持3个规格')
    return
  }
  specs.value.push({
    name: '',
    values: [],
    newValue: ''
  })
}

// Remove a spec group
function removeSpec(index: number) {
  specs.value.splice(index, 1)
  generateSkuList()
  emitSpecsChange()
}

// Add a value to a spec group
function addSpecValue(specIndex: number) {
  const spec = specs.value[specIndex]
  const value = spec.newValue?.trim()
  
  if (!value) {
    ElMessage.warning('请输入规格值')
    return
  }
  
  if (spec.values.includes(value)) {
    ElMessage.warning('该规格值已存在')
    return
  }
  
  spec.values.push(value)
  spec.newValue = ''
  generateSkuList()
  emitSpecsChange()
}

// Remove a value from a spec group
function removeSpecValue(specIndex: number, valueIndex: number) {
  specs.value[specIndex].values.splice(valueIndex, 1)
  generateSkuList()
  emitSpecsChange()
}

// Generate SKU combinations from specs
function generateSkuList() {
  const validSpecs = specs.value.filter(spec => spec.name && spec.values.length > 0)
  
  if (validSpecs.length === 0) {
    skuList.value = []
    emitSkuChange()
    return
  }
  
  // Generate all combinations using cartesian product
  const combinations = cartesianProduct(validSpecs.map(spec => spec.values))
  
  // Create SKU items, preserving existing data where possible
  const newSkuList: SkuItem[] = combinations.map(combination => {
    const specValues: Record<string, string> = {}
    validSpecs.forEach((spec, index) => {
      specValues[spec.name] = combination[index]
    })
    
    // Try to find existing SKU with same spec values
    const existingSku = skuList.value.find(sku => 
      JSON.stringify(sku.spec_values) === JSON.stringify(specValues)
    )
    
    if (existingSku) {
      return { ...existingSku }
    }
    
    return {
      spec_values: specValues,
      price: 0,
      stock: 0,
      image: ''
    }
  })
  
  skuList.value = newSkuList
  emitSkuChange()
}

// Cartesian product helper function
function cartesianProduct(arrays: string[][]): string[][] {
  if (arrays.length === 0) return [[]]
  if (arrays.length === 1) return arrays[0].map(item => [item])
  
  return arrays.reduce((acc, curr) => {
    const result: string[][] = []
    acc.forEach(a => {
      curr.forEach(b => {
        result.push([...a, b])
      })
    })
    return result
  }, [[]] as string[][])
}

// Get spec value display text for a SKU
function getSpecDisplay(specValues: Record<string, string>): string {
  return Object.entries(specValues).map(([key, value]) => `${key}: ${value}`).join(' / ')
}

// Handle SKU price change
function handleSkuPriceChange(index: number, value: number) {
  skuList.value[index].price = value
  emitSkuChange()
}

// Handle SKU stock change
function handleSkuStockChange(index: number, value: number) {
  skuList.value[index].stock = value
  emitSkuChange()
}

// Handle SKU image upload
async function handleSkuImageUpload(index: number, options: UploadRequestOptions) {
  try {
    const res = await uploadImage(options.file as File)
    skuList.value[index].image = res.url
    emitSkuChange()
    ElMessage.success('图片上传成功')
  } catch (error) {
    ElMessage.error('图片上传失败')
    console.error('Upload failed:', error)
  }
}

// Remove SKU image
function removeSkuImage(index: number) {
  skuList.value[index].image = ''
  emitSkuChange()
}

// Batch set price
function applyBatchPrice() {
  if (batchPrice.value < 0) {
    ElMessage.warning('价格不能为负数')
    return
  }
  skuList.value.forEach(sku => {
    sku.price = batchPrice.value
  })
  showBatchPriceDialog.value = false
  emitSkuChange()
  ElMessage.success('批量设置价格成功')
}

// Batch set stock
function applyBatchStock() {
  if (batchStock.value < 0) {
    ElMessage.warning('库存不能为负数')
    return
  }
  skuList.value.forEach(sku => {
    sku.stock = batchStock.value
  })
  showBatchStockDialog.value = false
  emitSkuChange()
  ElMessage.success('批量设置库存成功')
}

// Emit SKU changes
function emitSkuChange() {
  emit('update:modelValue', skuList.value)
}

// Emit specs changes
function emitSpecsChange() {
  const cleanSpecs = specs.value
    .filter(spec => spec.name && spec.values.length > 0)
    .map(spec => ({
      name: spec.name,
      values: [...spec.values]
    }))
  emit('specsChange', cleanSpecs)
}

// Expose methods for parent component
defineExpose({
  getSpecs: () => specs.value.filter(spec => spec.name && spec.values.length > 0).map(spec => ({
    name: spec.name,
    values: [...spec.values]
  })),
  getSkuList: () => skuList.value,
  setSpecs: (newSpecs: SpecItem[]) => {
    specs.value = newSpecs.map(spec => ({
      name: spec.name,
      values: [...spec.values],
      newValue: ''
    }))
    generateSkuList()
  },
  setSkuList: (newSkuList: SkuItem[]) => {
    skuList.value = [...newSkuList]
  }
})
</script>


<style scoped>
.sku-editor {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.spec-section {
  background: #fafafa;
  padding: 16px;
  border-radius: 8px;
}

.spec-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.spec-item {
  background: #fff;
  padding: 16px;
  border-radius: 6px;
  border: 1px solid #ebeef5;
}

.spec-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.spec-values {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.spec-value-tag {
  margin-right: 0;
}

.sku-section {
  background: #fff;
  padding: 16px;
  border-radius: 8px;
  border: 1px solid #ebeef5;
}

.batch-actions {
  display: flex;
  gap: 8px;
}

.sku-image-cell {
  display: flex;
  justify-content: center;
  align-items: center;
}

.sku-image-uploader {
  width: 60px;
  height: 60px;
  border: 1px dashed #d9d9d9;
  border-radius: 4px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: border-color 0.3s;
}

.sku-image-uploader:hover {
  border-color: #409eff;
}

.upload-icon {
  font-size: 20px;
  color: #8c939d;
}

.sku-image-preview {
  position: relative;
  width: 60px;
  height: 60px;
}

.sku-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  border-radius: 4px;
}

.remove-icon {
  position: absolute;
  top: -8px;
  right: -8px;
  width: 18px;
  height: 18px;
  background: #f56c6c;
  color: #fff;
  border-radius: 50%;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
}

.remove-icon:hover {
  background: #f78989;
}

:deep(.el-input-number--small) {
  width: 100%;
}

:deep(.el-table .cell) {
  padding: 8px;
}
</style>
