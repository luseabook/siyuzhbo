<template>
  <div class="product-selector">
    <!-- 搜索表单 -->
    <el-form :inline="true" :model="filter" class="filter-form">
      <el-form-item label="商品名称">
        <el-input
          v-model="filter.name"
          placeholder="输入商品名称"
          clearable
          style="width: 200px"
          @keyup.enter="search"
          @clear="search"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
      </el-form-item>

      <el-form-item label="分类">
        <el-select v-model="filter.category_id" clearable placeholder="全部分类" @change="search" style="width: 150px">
          <el-option
            v-for="cat in categories"
            :key="cat.id"
            :label="cat.name"
            :value="cat.id"
          />
        </el-select>
      </el-form-item>

      <el-form-item>
        <el-button type="primary" @click="search">
          <el-icon><Search /></el-icon>
          搜索
        </el-button>
      </el-form-item>
    </el-form>

    <!-- 商品列表 -->
    <el-table :data="products" v-loading="loading" border stripe height="400">
      <el-table-column label="商品信息" min-width="300">
        <template #default="{ row }">
          <div class="product-info">
            <img :src="row.main_image" class="product-image" />
            <div class="product-detail">
              <div class="product-name">{{ row.name }}</div>
              <div class="product-category">{{ row.category_name || '-' }}</div>
            </div>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="价格" width="120">
        <template #default="{ row }">
          <span class="price">¥{{ formatMoney(row.price) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="库存" width="100" align="center">
        <template #default="{ row }">
          {{ row.stock }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="100" align="center">
        <template #default="{ row }">
          <el-button type="primary" size="small" @click="handleSelect(row)">
            选择
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <div class="pagination-wrapper">
      <el-pagination
        v-model:current-page="filter.page"
        v-model:page-size="filter.per_page"
        :page-sizes="[10, 20, 50]"
        :total="total"
        layout="total, sizes, prev, pager, next"
        @size-change="loadProducts"
        @current-change="loadProducts"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import {
  getProductList,
  getAllCategories,
  type Product,
  type ProductFilter,
  type Category
} from '@/api/product'

const emit = defineEmits<{
  (e: 'select', product: Product): void
}>()

// State
const products = ref<Product[]>([])
const categories = ref<Category[]>([])
const loading = ref(false)
const total = ref(0)

const filter = reactive<ProductFilter>({
  name: '',
  category_id: '',
  status: 'online', // Only show online products
  page: 1,
  per_page: 10
})

// Methods
function formatMoney(value: number): string {
  return (value || 0).toFixed(2)
}

async function loadProducts() {
  loading.value = true
  try {
    const res = await getProductList(filter)
    products.value = res.data || []
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load products:', error)
    ElMessage.error('加载商品列表失败')
  } finally {
    loading.value = false
  }
}

async function loadCategories() {
  try {
    categories.value = await getAllCategories()
  } catch (error) {
    console.error('Failed to load categories:', error)
  }
}

function search() {
  filter.page = 1
  loadProducts()
}

function handleSelect(product: Product) {
  emit('select', product)
}

// Lifecycle
onMounted(() => {
  loadProducts()
  loadCategories()
})
</script>

<style scoped>
.product-selector {
  width: 100%;
}

.filter-form {
  margin-bottom: 15px;
}

.product-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.product-image {
  width: 50px;
  height: 50px;
  object-fit: cover;
  border-radius: 4px;
}

.product-detail {
  flex: 1;
  min-width: 0;
}

.product-name {
  font-size: 14px;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-category {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

.price {
  color: #f56c6c;
  font-weight: 500;
}

.pagination-wrapper {
  margin-top: 15px;
  display: flex;
  justify-content: flex-end;
}
</style>
