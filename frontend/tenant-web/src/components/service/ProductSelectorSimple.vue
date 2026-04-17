<template>
  <div class="product-selector">
    <el-input
      v-model="searchKeyword"
      placeholder="搜索商品名称"
      clearable
      @keyup.enter="searchProducts"
      @clear="searchProducts"
    >
      <template #append>
        <el-button @click="searchProducts">
          <el-icon><Search /></el-icon>
        </el-button>
      </template>
    </el-input>

    <div class="product-list" v-loading="loading">
      <div
        v-for="product in products"
        :key="product.id"
        class="product-item"
        @click="selectProduct(product)"
      >
        <el-image :src="product.image" fit="cover" class="product-image" />
        <div class="product-info">
          <div class="product-name">{{ product.name }}</div>
          <div class="product-price">¥{{ product.price }}</div>
        </div>
      </div>
      <el-empty v-if="products.length === 0 && !loading" description="暂无商品" />
    </div>

    <div class="pagination-wrapper" v-if="total > 0">
      <el-pagination
        v-model:current-page="page"
        :page-size="10"
        :total="total"
        layout="prev, pager, next"
        small
        @current-change="loadProducts"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Search } from '@element-plus/icons-vue'
import request from '@/api/request'
import type { ProductCardData } from '@/api/customerService'

interface Product {
  id: string
  name: string
  image: string
  price: number
}

const emit = defineEmits<{
  (e: 'select', product: ProductCardData): void
}>()

const searchKeyword = ref('')
const products = ref<Product[]>([])
const loading = ref(false)
const page = ref(1)
const total = ref(0)

async function loadProducts() {
  loading.value = true
  try {
    const params: Record<string, string | number> = {
      page: page.value,
      per_page: 10,
      status: 'on_sale'
    }
    if (searchKeyword.value) {
      params.keyword = searchKeyword.value
    }
    const res = await request.get('/operator/products', { params })
    const productList = Array.isArray(res.data) ? res.data : []
    products.value = productList.map((p: Record<string, unknown>) => {
      const images = Array.isArray(p.images) ? p.images : []
      return {
      id: p.id,
      name: p.name,
      image: (p.main_image as string) || (images[0] as string) || '',
      price: p.price
    }})
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load products:', error)
    products.value = []
  } finally {
    loading.value = false
  }
}

function searchProducts() {
  page.value = 1
  loadProducts()
}

function selectProduct(product: Product) {
  emit('select', {
    product_id: product.id,
    product_name: product.name,
    product_image: product.image,
    product_price: product.price
  })
}

onMounted(() => {
  loadProducts()
})
</script>

<style scoped>
.product-selector {
  display: flex;
  flex-direction: column;
  height: 400px;
}

.product-list {
  flex: 1;
  overflow-y: auto;
  margin-top: 12px;
}

.product-item {
  display: flex;
  padding: 10px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.product-item:hover {
  border-color: #409eff;
  background: #ecf5ff;
}

.product-image {
  width: 60px;
  height: 60px;
  border-radius: 4px;
  flex-shrink: 0;
}

.product-info {
  flex: 1;
  margin-left: 12px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.product-name {
  font-size: 14px;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-price {
  font-size: 14px;
  color: #f56c6c;
  font-weight: 500;
  margin-top: 4px;
}

.pagination-wrapper {
  display: flex;
  justify-content: center;
  padding-top: 12px;
  border-top: 1px solid #e4e7ed;
}
</style>
