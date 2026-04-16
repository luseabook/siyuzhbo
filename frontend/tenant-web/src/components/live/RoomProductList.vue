<template>
  <div class="room-product-list">
    <!-- Header -->
    <div class="list-header">
      <span class="title">
        <el-icon class="title-icon"><ShoppingCart /></el-icon>
        直播商品
        <span class="count-badge">{{ products.length }}</span>
      </span>
      <el-button type="primary" size="small" @click="showAddDialog = true">
        <el-icon><Plus /></el-icon>
        添加商品
      </el-button>
    </div>

    <!-- Product List -->
    <div class="product-list" ref="productListRef" v-loading="loading">
      <draggable
        v-model="products"
        item-key="id"
        handle=".drag-handle"
        @end="handleSortChange"
        :disabled="!sortable"
      >
        <template #item="{ element: product }">
          <div 
            class="product-item" 
            :data-product-id="product.id"
            :class="{ 
              explaining: product.is_explaining,
              offline: !product.is_online 
            }"
          >
            <!-- Drag Handle -->
            <div class="drag-handle" v-if="sortable">
              <el-icon><Rank /></el-icon>
            </div>

            <!-- Product Image -->
            <el-image 
              :src="product.product_image || '/placeholder.png'" 
              class="product-image"
              fit="cover"
            >
              <template #error>
                <div class="image-placeholder">
                  <el-icon><Picture /></el-icon>
                </div>
              </template>
            </el-image>

            <!-- Product Info -->
            <div class="product-info">
              <div class="product-name" :title="product.product_name">
                {{ product.product_name }}
              </div>
              <div class="product-meta">
                <span class="price">{{ getPriceLabel(product) }}</span>
                <span class="sales">已售 {{ product.sales_count }}</span>
              </div>
            </div>

            <!-- Status Tags -->
            <div class="product-tags">
              <el-tag v-if="product.product_type === 'external'" type="warning" size="small">外链</el-tag>
              <el-tag v-if="product.is_explaining" type="danger" size="small">讲解中</el-tag>
              <el-tag v-if="product.product_type === 'internal' && product.in_cart" type="success" size="small">已上架</el-tag>
              <el-tag v-if="!product.is_online" type="info" size="small">已隐藏</el-tag>
            </div>

            <!-- Actions -->
            <div class="product-actions">
              <el-button-group size="small">
                <el-button 
                  v-if="!product.is_explaining" 
                  type="primary" 
                  @click="handleSetExplaining(product)"
                  :loading="actionLoading === `explain-${product.id}`"
                >
                  讲解
                </el-button>
                <el-button 
                  v-else 
                  type="warning" 
                  @click="handleCancelExplaining(product)"
                  :loading="actionLoading === `cancel-${product.id}`"
                >
                  关闭
                </el-button>
                <el-button 
                  v-if="product.product_type === 'internal' && !product.in_cart" 
                  type="success" 
                  @click="handleAddToCart(product)"
                  :loading="actionLoading === `cart-${product.id}`"
                >
                  上架
                </el-button>
                <el-button 
                  v-else-if="product.product_type === 'internal'"
                  type="info" 
                  @click="handleRemoveFromCart(product)"
                  :loading="actionLoading === `cart-${product.id}`"
                >
                  下架
                </el-button>
              </el-button-group>
              
              <el-dropdown trigger="click" @command="(cmd: string) => handleCommand(cmd, product)">
                <el-button size="small" circle>
                  <el-icon><MoreFilled /></el-icon>
                </el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item v-if="product.is_online" command="hide">
                      <el-icon><Hide /></el-icon>隐藏
                    </el-dropdown-item>
                    <el-dropdown-item v-else command="show">
                      <el-icon><View /></el-icon>显示
                    </el-dropdown-item>
                    <el-dropdown-item command="remove" divided>
                      <el-icon><Delete /></el-icon>移除
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </div>
        </template>
      </draggable>

      <!-- Empty State -->
      <el-empty v-if="!loading && products.length === 0" description="暂无商品" :image-size="80">
        <el-button type="primary" @click="showAddDialog = true">添加商品</el-button>
      </el-empty>
    </div>

    <!-- Add Product Dialog -->
    <AsyncRoomProductForm
      v-model:visible="showAddDialog"
      :room-id="roomId"
      :existing-product-ids="existingProductIds"
      @success="handleAddSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, defineAsyncComponent, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Rank, Picture, MoreFilled, Hide, View, Delete, ShoppingCart } from '@element-plus/icons-vue'
import draggable from 'vuedraggable'
const AsyncRoomProductForm = defineAsyncComponent(() => import('./RoomProductForm.vue'))
import {
  getRoomProducts,
  removeRoomProduct,
  updateRoomProductSort,
  setProductExplaining,
  cancelProductExplaining,
  hideRoomProduct,
  showRoomProduct,
  addRoomProductToCart,
  removeRoomProductFromCart,
  type RoomProduct,
} from '@/api/live'

const props = defineProps<{
  roomId: string
  sortable?: boolean
}>()

const emit = defineEmits<{
  (e: 'explain-change', product: RoomProduct | null): void
  (e: 'products-change', products: RoomProduct[]): void
}>()

// State
const loading = ref(false)
const actionLoading = ref<string | null>(null)
const products = ref<RoomProduct[]>([])
const showAddDialog = ref(false)
const productListRef = ref<HTMLElement | null>(null)

// Computed
const existingProductIds = computed(() => products.value.map(p => p.product_id))

// Load products
async function loadProducts() {
  if (!props.roomId) return
  
  loading.value = true
  try {
    const res = await getRoomProducts(props.roomId, { per_page: 100 })
    products.value = res.data || []
    emit('products-change', products.value)
  } catch {
    ElMessage.error('加载商品列表失败')
  } finally {
    loading.value = false
  }
}

// Handle sort change after drag
async function handleSortChange() {
  const updates = products.value.map((p, index) => ({
    id: p.id,
    sort: index + 1,
  }))
  
  try {
    await updateRoomProductSort(props.roomId, { updates })
    emit('products-change', products.value)
  } catch {
    ElMessage.error('更新排序失败')
    loadProducts() // Reload to restore original order
  }
}

// Set product as explaining
async function handleSetExplaining(product: RoomProduct) {
  actionLoading.value = `explain-${product.id}`
  try {
    await setProductExplaining(props.roomId, product.id)
    // Update local state
    products.value.forEach(p => {
      p.is_explaining = p.id === product.id
    })
    emit('explain-change', product)
    ElMessage.success(`正在讲解: ${product.product_name}`)
  } catch {
    ElMessage.error('设置讲解失败')
  } finally {
    actionLoading.value = null
  }
}

// Cancel explaining
async function handleCancelExplaining(product: RoomProduct) {
  actionLoading.value = `cancel-${product.id}`
  try {
    await cancelProductExplaining(props.roomId, product.id)
    product.is_explaining = false
    emit('explain-change', null)
    ElMessage.success('已关闭讲解')
  } catch {
    ElMessage.error('关闭讲解失败')
  } finally {
    actionLoading.value = null
  }
}

// Handle dropdown commands
async function handleCommand(command: string, product: RoomProduct) {
  switch (command) {
    case 'hide':
      await handleHide(product)
      break
    case 'show':
      await handleShow(product)
      break
    case 'remove':
      await handleRemove(product)
      break
  }
}

// Hide product
async function handleHide(product: RoomProduct) {
  try {
    await hideRoomProduct(props.roomId, product.id)
    product.is_online = false
    ElMessage.success('商品已隐藏')
  } catch {
    ElMessage.error('隐藏商品失败')
  }
}

// Show product
async function handleShow(product: RoomProduct) {
  try {
    await showRoomProduct(props.roomId, product.id)
    product.is_online = true
    ElMessage.success('商品已显示')
  } catch {
    ElMessage.error('显示商品失败')
  }
}

// Add product to cart (show in mini program)
async function handleAddToCart(product: RoomProduct) {
  actionLoading.value = `cart-${product.id}`
  try {
    await addRoomProductToCart(props.roomId, product.id)
    product.in_cart = true
    ElMessage.success('商品已上架到购物袋')
  } catch {
    ElMessage.error('上架失败')
  } finally {
    actionLoading.value = null
  }
}

// Remove product from cart (hide from mini program)
async function handleRemoveFromCart(product: RoomProduct) {
  actionLoading.value = `cart-${product.id}`
  try {
    await removeRoomProductFromCart(props.roomId, product.id)
    product.in_cart = false
    ElMessage.success('商品已从购物袋下架')
  } catch {
    ElMessage.error('下架失败')
  } finally {
    actionLoading.value = null
  }
}

// Remove product
async function handleRemove(product: RoomProduct) {
  try {
    await ElMessageBox.confirm(
      `确定要从直播间移除商品"${product.product_name}"吗？`,
      '移除商品',
      { type: 'warning' }
    )
    
    await removeRoomProduct(props.roomId, product.id)
    products.value = products.value.filter(p => p.id !== product.id)
    emit('products-change', products.value)
    ElMessage.success('商品已移除')
  } catch (err: any) {
    if (err !== 'cancel') {
      ElMessage.error('移除商品失败')
    }
  }
}

function getPriceLabel(product: RoomProduct) {
  if (product.product_type === 'external') {
    if (product.external_price) {
      return `¥${product.external_price}`
    }
    return '外链商品'
  }

  return `¥${product.product_price.toFixed(2)}`
}

// Handle add success
function handleAddSuccess() {
  loadProducts()
}

// Scroll to specific product
function scrollToProduct(productId: string) {
  if (!productListRef.value) return
  const productEl = productListRef.value.querySelector(`[data-product-id="${productId}"]`)
  if (productEl) {
    productEl.scrollIntoView({ behavior: 'smooth', block: 'center' })
    // Add highlight effect
    productEl.classList.add('highlight-flash')
    setTimeout(() => {
      productEl.classList.remove('highlight-flash')
    }, 1500)
  }
}

// Watch roomId changes
watch(() => props.roomId, () => {
  loadProducts()
}, { immediate: true })

// Expose methods
defineExpose({
  refresh: loadProducts,
  scrollToProduct,
})
</script>

<style scoped>
.room-product-list {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.list-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.list-header .title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
  font-size: 15px;
  color: var(--el-text-color-primary);
}

.title-icon {
  color: var(--el-color-primary);
  font-size: 18px;
}

.count-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 20px;
  padding: 0 6px;
  font-size: 12px;
  font-weight: 600;
  color: #fff;
  background: var(--el-color-primary);
  border-radius: 10px;
}

.product-list {
  flex: 1;
  overflow-y: auto;
  padding: 10px 0;
}

.product-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px;
  margin-bottom: 8px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
  transition: all 0.2s;
}

.product-item:hover {
  background: var(--el-fill-color);
}

.product-item.explaining {
  background: var(--el-color-primary-light-9);
  border: 1px solid var(--el-color-primary-light-5);
}

.product-item.offline {
  opacity: 0.6;
}

.drag-handle {
  cursor: move;
  color: var(--el-text-color-secondary);
  padding: 4px;
}

.drag-handle:hover {
  color: var(--el-color-primary);
}

.product-image {
  width: 60px;
  height: 60px;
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
  font-weight: 500;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-meta {
  display: flex;
  gap: 12px;
  margin-top: 4px;
  font-size: 12px;
}

.product-meta .price {
  color: var(--el-color-danger);
  font-weight: 500;
}

.product-meta .sales {
  color: var(--el-text-color-secondary);
}

.product-tags {
  display: flex;
  gap: 4px;
  flex-shrink: 0;
}

.product-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

/* Highlight flash animation for scroll to product */
.product-item.highlight-flash {
  animation: highlight-flash 1.5s ease-out;
}

@keyframes highlight-flash {
  0%, 100% {
    background: var(--el-fill-color-lighter);
  }
  25%, 75% {
    background: var(--el-color-primary-light-7);
    box-shadow: 0 0 8px var(--el-color-primary-light-5);
  }
}
</style>
