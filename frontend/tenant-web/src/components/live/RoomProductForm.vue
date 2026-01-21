<template>
  <el-dialog
    v-model="dialogVisible"
    title="添加直播商品"
    width="800px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <!-- Search & Filter -->
    <div class="search-bar">
      <el-input
        v-model="searchKeyword"
        placeholder="搜索商品名称"
        clearable
        @keyup.enter="handleSearch"
        style="width: 240px"
      >
        <template #prefix>
          <el-icon><Search /></el-icon>
        </template>
      </el-input>
      <el-select v-model="categoryFilter" placeholder="选择分类" clearable style="width: 160px">
        <el-option
          v-for="cat in categories"
          :key="cat.id"
          :label="cat.name"
          :value="cat.id"
        />
      </el-select>
      <el-button type="primary" @click="handleSearch">搜索</el-button>
    </div>

    <!-- Product Selection Table -->
    <el-table
      ref="tableRef"
      v-loading="loading"
      :data="productList"
      @selection-change="handleSelectionChange"
      max-height="400px"
      row-key="id"
    >
      <el-table-column type="selection" width="50" :selectable="isSelectable" />
      <el-table-column label="商品" min-width="280">
        <template #default="{ row }">
          <div class="product-cell">
            <el-image
              :src="row.main_image || '/placeholder.png'"
              class="product-thumb"
              fit="cover"
            >
              <template #error>
                <div class="image-placeholder">
                  <el-icon><Picture /></el-icon>
                </div>
              </template>
            </el-image>
            <div class="product-info">
              <div class="product-name" :title="row.name">{{ row.name }}</div>
              <div class="product-meta">
                <span v-if="row.category_name" class="category">{{ row.category_name }}</span>
              </div>
            </div>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="价格" width="100" align="right">
        <template #default="{ row }">
          <span class="price">¥{{ row.price.toFixed(2) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="库存" width="80" align="center" prop="stock" />
      <el-table-column label="状态" width="100" align="center">
        <template #default="{ row }">
          <el-tag v-if="isAlreadyAdded(row.id)" type="info" size="small">已添加</el-tag>
          <el-tag v-else-if="row.status === 'online'" type="success" size="small">上架</el-tag>
          <el-tag v-else type="warning" size="small">下架</el-tag>
        </template>
      </el-table-column>
    </el-table>

    <!-- Pagination -->
    <div class="pagination-wrapper">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next"
        @size-change="loadProducts"
        @current-change="loadProducts"
      />
    </div>

    <!-- Selected Products Preview -->
    <div v-if="selectedProducts.length > 0" class="selected-preview">
      <div class="preview-header">
        <span>已选择 {{ selectedProducts.length }} 个商品</span>
        <el-button type="primary" link @click="clearSelection">清空</el-button>
      </div>
      <div class="selected-tags">
        <el-tag
          v-for="product in selectedProducts"
          :key="product.id"
          closable
          @close="removeFromSelection(product)"
        >
          {{ product.name }}
        </el-tag>
      </div>
    </div>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button
        type="primary"
        :loading="submitting"
        :disabled="selectedProducts.length === 0"
        @click="handleSubmit"
      >
        添加 ({{ selectedProducts.length }})
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Search, Picture } from '@element-plus/icons-vue'
import { getProductList, getAllCategories, type Product, type Category } from '@/api/product'
import { batchAddRoomProducts } from '@/api/live'

const props = defineProps<{
  visible: boolean
  roomId: string
  existingProductIds: string[]
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

// Dialog visibility
const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val),
})

// State
const loading = ref(false)
const submitting = ref(false)
const productList = ref<Product[]>([])
const selectedProducts = ref<Product[]>([])
const categories = ref<Category[]>([])
const tableRef = ref()

// Filters
const searchKeyword = ref('')
const categoryFilter = ref('')
const currentPage = ref(1)
const pageSize = ref(20)
const total = ref(0)

// Check if product is already added to room
function isAlreadyAdded(productId: string): boolean {
  return props.existingProductIds.includes(productId)
}

// Check if row is selectable
function isSelectable(row: Product): boolean {
  return !isAlreadyAdded(row.id) && row.status === 'online'
}

// Load products
async function loadProducts() {
  loading.value = true
  try {
    const res = await getProductList({
      name: searchKeyword.value || undefined,
      category_id: categoryFilter.value || undefined,
      status: 'online',
      page: currentPage.value,
      per_page: pageSize.value,
    })
    productList.value = res.data || []
    total.value = res.total
  } catch (err) {
    ElMessage.error('加载商品列表失败')
  } finally {
    loading.value = false
  }
}

// Load categories
async function loadCategories() {
  try {
    categories.value = await getAllCategories()
  } catch (err) {
    console.error('Failed to load categories:', err)
  }
}

// Handle search
function handleSearch() {
  currentPage.value = 1
  loadProducts()
}

// Handle selection change
function handleSelectionChange(selection: Product[]) {
  selectedProducts.value = selection
}

// Clear selection
function clearSelection() {
  selectedProducts.value = []
  tableRef.value?.clearSelection()
}

// Remove from selection
function removeFromSelection(product: Product) {
  selectedProducts.value = selectedProducts.value.filter(p => p.id !== product.id)
  tableRef.value?.toggleRowSelection(product, false)
}

// Handle submit
async function handleSubmit() {
  if (selectedProducts.value.length === 0) return

  submitting.value = true
  try {
    const productIds = selectedProducts.value.map(p => p.id)
    await batchAddRoomProducts(props.roomId, { product_ids: productIds })
    ElMessage.success(`成功添加 ${productIds.length} 个商品`)
    emit('success')
    handleClose()
  } catch (err) {
    ElMessage.error('添加商品失败')
  } finally {
    submitting.value = false
  }
}

// Handle close
function handleClose() {
  dialogVisible.value = false
  clearSelection()
  searchKeyword.value = ''
  categoryFilter.value = ''
  currentPage.value = 1
}

// Watch dialog visibility
watch(dialogVisible, (val) => {
  if (val) {
    loadProducts()
    loadCategories()
  }
})
</script>

<style scoped>
.search-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.product-cell {
  display: flex;
  align-items: center;
  gap: 12px;
}

.product-thumb {
  width: 50px;
  height: 50px;
  border-radius: 6px;
  flex-shrink: 0;
}

.image-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--el-fill-color);
  color: var(--el-text-color-placeholder);
}

.product-info {
  flex: 1;
  min-width: 0;
}

.product-name {
  font-size: 14px;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-meta {
  margin-top: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.price {
  color: var(--el-color-danger);
  font-weight: 500;
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.selected-preview {
  margin-top: 16px;
  padding: 12px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
}

.preview-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
  font-size: 14px;
  color: var(--el-text-color-regular);
}

.selected-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
