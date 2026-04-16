<template>
  <div class="product-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>商品列表</span>
          <div>
            <el-button @click="handleExportProducts" :loading="exporting">
              <el-icon><Download /></el-icon>
              导出Excel
            </el-button>
            <el-button type="primary" @click="handleCreate">添加商品</el-button>
          </div>
        </div>
      </template>

      <!-- 筛选区域 -->
      <div class="filter-container">
        <el-form :inline="true" :model="filterForm" class="filter-form">
          <el-form-item label="商品名称">
            <el-input v-model="filterForm.name" placeholder="请输入商品名称" clearable @keyup.enter="handleSearch" />
          </el-form-item>
          <el-form-item label="商品分类">
            <el-select v-model="filterForm.category_id" placeholder="请选择分类" clearable style="width: 160px">
              <el-option v-for="cat in categories" :key="cat.id" :label="cat.name" :value="cat.id" />
            </el-select>
          </el-form-item>
          <el-form-item label="商品状态">
            <el-select v-model="filterForm.status" placeholder="请选择状态" clearable style="width: 140px">
              <el-option label="上架" value="online" />
              <el-option label="下架" value="offline" />
              <el-option label="草稿" value="draft" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">搜索</el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 批量操作 -->
      <div class="batch-actions" v-if="selectedIds.length > 0">
        <span class="selected-count">已选择 {{ selectedIds.length }} 项</span>
        <el-button size="small" @click="handleBatchOnline">批量上架</el-button>
        <el-button size="small" @click="handleBatchOffline">批量下架</el-button>
        <el-button size="small" @click="handleBatchLabels">批量打标签</el-button>
        <el-button size="small" @click="handleBatchCategory">批量修改分类</el-button>
        <el-button size="small" type="danger" @click="handleBatchDelete">批量删除</el-button>
      </div>

      <!-- 商品表格 -->
      <el-table 
        :data="products" 
        v-loading="loading"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column label="序号" width="70" align="center">
          <template #default="{ $index }">
            {{ (pagination.page - 1) * pagination.per_page + $index + 1 }}
          </template>
        </el-table-column>
        <el-table-column label="商品图片" width="100">
          <template #default="{ row }">
            <el-image 
              v-if="row.main_image" 
              :src="row.main_image" 
              :preview-src-list="[row.main_image]"
              preview-teleported
              fit="cover"
              style="width: 60px; height: 60px; border-radius: 4px;"
            />
            <span v-else class="no-image">暂无图片</span>
          </template>
        </el-table-column>
        <el-table-column prop="name" label="商品名称" min-width="200" show-overflow-tooltip />
        <el-table-column prop="category_name" label="分类" width="100" />
        <el-table-column label="售价" width="100" align="right">
          <template #default="{ row }">
            <span class="price">¥{{ row.price.toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="原价" width="100" align="right">
          <template #default="{ row }">
            <span v-if="row.original_price" class="original-price">¥{{ row.original_price.toFixed(2) }}</span>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column prop="stock" label="库存" width="80" />
        <el-table-column prop="sales" label="销量" width="80" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ getStatusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="推荐" width="120">
          <template #default="{ row }">
            <el-tag v-if="row.is_hot" type="danger" size="small">热卖</el-tag>
            <el-tag v-if="row.is_new" type="success" size="small">新品</el-tag>
            <el-tag v-if="row.is_recommend" type="warning" size="small">推荐</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="handleEdit(row)">编辑</el-button>
            <el-button link type="primary" @click="handleCopy(row)">复制</el-button>
            <el-button link type="success" @click="handleShowQrcode(row)">推广</el-button>
            <el-button 
              link 
              :type="row.status === 'online' ? 'warning' : 'success'" 
              @click="handleToggleStatus(row)"
            >
              {{ row.status === 'online' ? '下架' : '上架' }}
            </el-button>
            <el-button link type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.per_page"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>

    <!-- 商品表单弹窗 -->
    <ProductForm
      v-model="formVisible"
      :product-id="editingProductId"
      @success="handleFormSuccess"
    />

    <!-- 批量打标签弹窗 -->
    <el-dialog
      v-model="batchLabelsVisible"
      title="批量打标签"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form label-width="80px">
        <el-form-item label="选择标签">
          <el-select
            v-model="batchLabelsForm.labels"
            multiple
            filterable
            placeholder="请选择标签"
            style="width: 100%"
          >
            <el-option
              v-for="label in productLabels"
              :key="label.id"
              :label="label.name"
              :value="label.id"
            >
              <span :style="{ color: label.color || '#409eff' }">{{ label.name }}</span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-text type="info" size="small">
            将为选中的 {{ selectedIds.length }} 个商品设置标签，原有标签将被替换
          </el-text>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="batchLabelsVisible = false">取消</el-button>
        <el-button type="primary" :loading="batchLabelsLoading" @click="confirmBatchLabels">确定</el-button>
      </template>
    </el-dialog>

    <!-- 批量修改分类弹窗 -->
    <el-dialog
      v-model="batchCategoryVisible"
      title="批量修改分类"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form label-width="80px">
        <el-form-item label="选择分类">
          <el-select
            v-model="batchCategoryForm.categoryId"
            filterable
            placeholder="请选择分类"
            style="width: 100%"
          >
            <el-option
              v-for="cat in categories"
              :key="cat.id"
              :label="cat.name"
              :value="cat.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-text type="info" size="small">
            将为选中的 {{ selectedIds.length }} 个商品修改分类
          </el-text>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="batchCategoryVisible = false">取消</el-button>
        <el-button type="primary" :loading="batchCategoryLoading" @click="confirmBatchCategory">确定</el-button>
      </template>
    </el-dialog>

    <!-- 推广二维码弹窗 -->
    <el-dialog
      v-model="qrcodeVisible"
      title="商品推广"
      width="520px"
      :close-on-click-modal="true"
      class="qrcode-dialog"
    >
      <div class="qrcode-content" v-if="qrcodeProduct">
        <div class="product-info">
          <el-image 
            v-if="qrcodeProduct.main_image" 
            :src="qrcodeProduct.main_image" 
            fit="cover"
            style="width: 60px; height: 60px; border-radius: 4px;"
          />
          <div class="product-detail">
            <div class="product-name">{{ qrcodeProduct.name }}</div>
            <div class="product-price">¥{{ qrcodeProduct.price.toFixed(2) }}</div>
          </div>
        </div>
        
        <!-- 小程序路径 -->
        <div class="link-section">
          <div class="section-title">小程序页面路径</div>
          <div class="link-input-wrapper">
            <el-input 
              :value="getMiniProgramPath(qrcodeProduct.id)" 
              readonly 
              size="small"
            >
              <template #append>
                <el-button @click="copyMiniProgramPath">复制</el-button>
              </template>
            </el-input>
          </div>
          <div class="link-tip">可用于小程序后台配置跳转链接</div>
        </div>
        
        <!-- H5链接 -->
        <div class="link-section">
          <div class="section-title">H5商品链接</div>
          <div class="link-input-wrapper">
            <el-input 
              :value="getH5ProductUrl(qrcodeProduct.id)" 
              readonly 
              size="small"
            >
              <template #append>
                <el-button @click="copyH5Link">复制</el-button>
              </template>
            </el-input>
          </div>
        </div>
        
        <!-- 二维码区域 -->
        <div class="qrcode-tabs">
          <el-radio-group v-model="qrcodeType" size="small">
            <el-radio-button label="miniprogram">小程序码</el-radio-button>
            <el-radio-button label="h5">H5二维码</el-radio-button>
          </el-radio-group>
        </div>
        
        <div class="qrcode-section">
          <!-- 小程序码 -->
          <div v-if="qrcodeType === 'miniprogram'" class="qrcode-wrapper">
            <div v-if="miniQrcodeLoading" class="qrcode-loading">
              <el-icon class="is-loading"><Loading /></el-icon>
              <span>生成中...</span>
            </div>
            <img v-else-if="miniQrcodeUrl" :src="miniQrcodeUrl" class="qrcode-image" />
            <div v-else class="qrcode-error">
              <span>{{ miniQrcodeError || '请先在店铺设置中配置小程序AppID和AppSecret' }}</span>
            </div>
          </div>
          <!-- H5二维码 -->
          <div v-else class="qrcode-wrapper">
            <canvas ref="qrcodeCanvas"></canvas>
          </div>
          <div class="qrcode-tip">
            {{ qrcodeType === 'miniprogram' ? '扫码直接进入小程序商品详情页' : '扫码打开H5商品详情页' }}
          </div>
        </div>
        
        <div class="qrcode-actions">
          <el-button type="primary" @click="downloadQrcode">下载{{ qrcodeType === 'miniprogram' ? '小程序码' : '二维码' }}</el-button>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Loading, Download } from '@element-plus/icons-vue'
import { exportProducts } from '@/api/export'
import ProductForm from '@/components/product/ProductForm.vue'
import {
  type Product,
  type Category,
  type ProductLabel,
  type ProductFilter,
  getProductList,
  getAllCategories,
  getAllProductLabels,
  updateProductStatus,
  batchUpdateProductStatus,
  batchSetProductLabels,
  batchUpdateProductCategory,
  batchDeleteProducts,
  deleteProduct,
  getProductMiniQRCode,
  copyProduct
} from '@/api/product'

// State
const loading = ref(false)
const exporting = ref(false)
const products = ref<Product[]>([])
const categories = ref<Category[]>([])
const productLabels = ref<ProductLabel[]>([])
const selectedIds = ref<string[]>([])
const formVisible = ref(false)
const editingProductId = ref<string>()

// QRCode state
const qrcodeVisible = ref(false)
const qrcodeProduct = ref<Product | null>(null)
const qrcodeCanvas = ref<HTMLCanvasElement | null>(null)

async function getQRCode() {
  return import('qrcode')
}
const qrcodeType = ref<'miniprogram' | 'h5'>('miniprogram')
const miniQrcodeUrl = ref('')
const miniQrcodeLoading = ref(false)
const miniQrcodeError = ref('')

// Batch labels state
const batchLabelsVisible = ref(false)
const batchLabelsLoading = ref(false)
const batchLabelsForm = reactive({
  labels: [] as string[]
})

// Batch category state
const batchCategoryVisible = ref(false)
const batchCategoryLoading = ref(false)
const batchCategoryForm = reactive({
  categoryId: ''
})

// Filter form
const filterForm = reactive<ProductFilter>({
  name: '',
  category_id: '',
  status: ''
})

// Pagination
const pagination = reactive({
  page: 1,
  per_page: 10,
  total: 0
})

// Load products with pagination and filters
async function loadProducts() {
  loading.value = true
  try {
    const res = await getProductList({
      ...filterForm,
      page: pagination.page,
      per_page: pagination.per_page
    })
    products.value = res.data || []
    pagination.total = res.total || 0
  } catch (error: any) {
    console.error('Failed to load products:', error)
    ElMessage.error(error?.response?.data?.message || '加载商品列表失败')
    products.value = []
    pagination.total = 0
  } finally {
    loading.value = false
  }
}

// Load all categories for filter dropdown
async function loadCategories() {
  try {
    const res = await getAllCategories()
    categories.value = res || []
  } catch (error: any) {
    console.error('Failed to load categories:', error)
    categories.value = []
  }
}

// Load all product labels for batch label dialog
async function loadProductLabels() {
  try {
    const res = await getAllProductLabels()
    productLabels.value = res || []
  } catch (error: any) {
    console.error('Failed to load product labels:', error)
    productLabels.value = []
  }
}

// Status helpers
function getStatusType(status: string) {
  const map: Record<string, string> = {
    online: 'success',
    offline: 'info',
    draft: 'warning',
    deleted: 'danger'
  }
  return map[status] || 'info'
}

function getStatusText(status: string) {
  const map: Record<string, string> = {
    online: '上架',
    offline: '下架',
    draft: '草稿',
    deleted: '已删除'
  }
  return map[status] || status
}

// Event handlers
function handleSearch() {
  pagination.page = 1
  loadProducts()
}

function handleReset() {
  filterForm.name = ''
  filterForm.category_id = ''
  filterForm.status = ''
  handleSearch()
}

function handleSizeChange() {
  pagination.page = 1
  loadProducts()
}

function handlePageChange() {
  loadProducts()
}

function handleSelectionChange(selection: Product[]) {
  selectedIds.value = selection.map(item => item.id)
}

function handleCreate() {
  editingProductId.value = undefined
  formVisible.value = true
}

function handleEdit(row: Product) {
  editingProductId.value = row.id
  formVisible.value = true
}

async function handleCopy(row: Product) {
  try {
    await ElMessageBox.confirm(`确定要复制商品「${row.name}」吗？`, '复制商品', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'info'
    })
    
    await copyProduct(row.id)
    ElMessage.success('商品复制成功，新商品已设为下架状态')
    loadProducts()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('复制商品失败')
    }
  }
}

async function handleToggleStatus(row: Product) {
  const newStatus = row.status === 'online' ? 'offline' : 'online'
  const actionText = newStatus === 'online' ? '上架' : '下架'
  
  try {
    await ElMessageBox.confirm(`确定要${actionText}该商品吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await updateProductStatus(row.id, newStatus)
    ElMessage.success(`${actionText}成功`)
    loadProducts()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(`${actionText}失败`)
    }
  }
}

async function handleDelete(row: Product) {
  try {
    await ElMessageBox.confirm('确定要删除该商品吗？删除后不可恢复', '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await deleteProduct(row.id)
    ElMessage.success('删除成功')
    loadProducts()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

async function handleBatchOnline() {
  try {
    await ElMessageBox.confirm(`确定要批量上架选中的 ${selectedIds.value.length} 个商品吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await batchUpdateProductStatus(selectedIds.value, 'online')
    ElMessage.success('批量上架成功')
    selectedIds.value = []
    loadProducts()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('批量上架失败')
    }
  }
}

async function handleBatchOffline() {
  try {
    await ElMessageBox.confirm(`确定要批量下架选中的 ${selectedIds.value.length} 个商品吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await batchUpdateProductStatus(selectedIds.value, 'offline')
    ElMessage.success('批量下架成功')
    selectedIds.value = []
    loadProducts()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('批量下架失败')
    }
  }
}

async function handleBatchDelete() {
  try {
    await ElMessageBox.confirm(`确定要批量删除选中的 ${selectedIds.value.length} 个商品吗？删除后不可恢复`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await batchDeleteProducts(selectedIds.value)
    ElMessage.success('批量删除成功')
    selectedIds.value = []
    loadProducts()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('批量删除失败')
    }
  }
}

// Batch labels handlers
function handleBatchLabels() {
  batchLabelsForm.labels = []
  batchLabelsVisible.value = true
}

async function confirmBatchLabels() {
  if (batchLabelsForm.labels.length === 0) {
    ElMessage.warning('请选择至少一个标签')
    return
  }
  
  batchLabelsLoading.value = true
  try {
    await batchSetProductLabels(selectedIds.value, batchLabelsForm.labels)
    ElMessage.success('批量打标签成功')
    batchLabelsVisible.value = false
    selectedIds.value = []
    loadProducts()
  } catch {
    ElMessage.error('批量打标签失败')
  } finally {
    batchLabelsLoading.value = false
  }
}

// Batch category handlers
function handleBatchCategory() {
  batchCategoryForm.categoryId = ''
  batchCategoryVisible.value = true
}

async function confirmBatchCategory() {
  if (!batchCategoryForm.categoryId) {
    ElMessage.warning('请选择分类')
    return
  }
  
  batchCategoryLoading.value = true
  try {
    await batchUpdateProductCategory(selectedIds.value, batchCategoryForm.categoryId)
    ElMessage.success('批量修改分类成功')
    batchCategoryVisible.value = false
    selectedIds.value = []
    loadProducts()
  } catch {
    ElMessage.error('批量修改分类失败')
  } finally {
    batchCategoryLoading.value = false
  }
}

function handleFormSuccess() {
  loadProducts()
}

// QRCode handlers
// 小程序页面路径
function getMiniProgramPath(productId: string): string {
  return `/packageGoods/pages/detail/index?id=${productId}`
}

// H5商品链接
function getH5ProductUrl(productId: string): string {
  const baseUrl = window.location.origin
  return `${baseUrl}/h5/#/pages/goods/detail?id=${productId}`
}

// 加载小程序码
async function loadMiniQRCode(productId: string) {
  miniQrcodeLoading.value = true
  miniQrcodeError.value = ''
  miniQrcodeUrl.value = ''
  
  try {
    const blob = await getProductMiniQRCode(productId)
    miniQrcodeUrl.value = URL.createObjectURL(blob)
  } catch (error: any) {
    console.error('Failed to load mini program QRCode:', error)
    miniQrcodeError.value = error?.response?.data?.message || '生成小程序码失败'
  } finally {
    miniQrcodeLoading.value = false
  }
}

// 生成H5二维码
async function generateH5QRCode(productId: string) {
  await nextTick()
  
  if (qrcodeCanvas.value) {
    const productUrl = getH5ProductUrl(productId)
    try {
      const QRCode = await getQRCode()
      await QRCode.toCanvas(qrcodeCanvas.value, productUrl, {
        width: 200,
        margin: 2,
        color: {
          dark: '#000000',
          light: '#ffffff'
        }
      })
    } catch (error) {
      console.error('Failed to generate QRCode:', error)
      ElMessage.error('生成二维码失败')
    }
  }
}

async function handleShowQrcode(row: Product) {
  qrcodeProduct.value = row
  qrcodeType.value = 'miniprogram'
  miniQrcodeUrl.value = ''
  miniQrcodeError.value = ''
  qrcodeVisible.value = true
  
  // 加载小程序码
  loadMiniQRCode(row.id)
}

// 监听二维码类型切换
watch(qrcodeType, async (newType) => {
  if (!qrcodeProduct.value) return
  
  if (newType === 'h5') {
    await generateH5QRCode(qrcodeProduct.value.id)
  }
})

function downloadQrcode() {
  if (!qrcodeProduct.value) return
  
  if (qrcodeType.value === 'miniprogram') {
    if (!miniQrcodeUrl.value) {
      ElMessage.warning('小程序码未生成')
      return
    }
    const link = document.createElement('a')
    link.download = `小程序码-${qrcodeProduct.value.name}.png`
    link.href = miniQrcodeUrl.value
    link.click()
    ElMessage.success('小程序码已下载')
  } else {
    if (!qrcodeCanvas.value) return
    const link = document.createElement('a')
    link.download = `商品推广-${qrcodeProduct.value.name}.png`
    link.href = qrcodeCanvas.value.toDataURL('image/png')
    link.click()
    ElMessage.success('二维码已下载')
  }
}

// 复制小程序路径
function copyMiniProgramPath() {
  if (!qrcodeProduct.value) return
  
  const path = getMiniProgramPath(qrcodeProduct.value.id)
  navigator.clipboard.writeText(path).then(() => {
    ElMessage.success('小程序路径已复制')
  }).catch(() => {
    ElMessage.error('复制失败，请手动复制')
  })
}

// 复制H5链接
function copyH5Link() {
  if (!qrcodeProduct.value) return
  
  const url = getH5ProductUrl(qrcodeProduct.value.id)
  navigator.clipboard.writeText(url).then(() => {
    ElMessage.success('H5链接已复制')
  }).catch(() => {
    ElMessage.error('复制失败，请手动复制')
  })
}

// 导出商品
async function handleExportProducts() {
  exporting.value = true
  try {
    await exportProducts(filterForm)
    ElMessage.success('导出成功')
  } catch {
    ElMessage.error('导出失败')
  } finally {
    exporting.value = false
  }
}

// Initialize
onMounted(() => {
  loadProducts()
  loadCategories()
  loadProductLabels()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-container {
  margin-bottom: 16px;
}

.filter-form {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.batch-actions {
  margin-bottom: 16px;
  padding: 12px;
  background: #f5f7fa;
  border-radius: 4px;
  display: flex;
  align-items: center;
  gap: 12px;
}

.selected-count {
  color: #409eff;
  font-weight: 500;
}

.price {
  color: #f56c6c;
  font-weight: 500;
}

.original-price {
  color: #909399;
  font-size: 12px;
}

.no-image {
  color: #909399;
  font-size: 12px;
}

.pagination-container {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

/* 推广二维码弹窗样式 */
.qrcode-content {
  padding: 0 10px;
}

.product-info {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-bottom: 16px;
  border-bottom: 1px solid #ebeef5;
}

.product-detail {
  flex: 1;
}

.product-name {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-price {
  font-size: 16px;
  font-weight: 600;
  color: #f56c6c;
}

.link-section {
  margin-top: 16px;
}

.section-title {
  font-size: 13px;
  color: #606266;
  margin-bottom: 8px;
}

.link-input-wrapper {
  width: 100%;
}

.link-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

.qrcode-section {
  margin-top: 16px;
  text-align: center;
}

.qrcode-tabs {
  margin-top: 16px;
  text-align: center;
}

.qrcode-wrapper {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 200px;
  padding: 16px;
  background: #fafafa;
  border-radius: 8px;
  margin-top: 8px;
}

.qrcode-image {
  width: 200px;
  height: 200px;
}

.qrcode-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: #909399;
}

.qrcode-error {
  color: #f56c6c;
  font-size: 13px;
  text-align: center;
  padding: 20px;
}

.qrcode-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 8px;
}

.qrcode-actions {
  margin-top: 20px;
  text-align: center;
}
</style>
