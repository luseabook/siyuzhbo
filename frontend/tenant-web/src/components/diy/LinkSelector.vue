<template>
  <div class="link-selector">
    <!-- Link Type Selector -->
    <div class="link-type-selector">
      <div
        v-for="linkType in linkTypes"
        :key="linkType.value"
        class="link-type-item"
        :class="{ 'is-active': modelValue.type === linkType.value }"
        @click="handleTypeChange(linkType.value)"
      >
        <el-icon class="link-type-icon">
          <component :is="linkType.icon" />
        </el-icon>
        <span class="link-type-label">{{ linkType.label }}</span>
      </div>
    </div>

    <!-- Link Value Input/Selector -->
    <div class="link-value-wrapper">
      <!-- No Link -->
      <div v-if="modelValue.type === 'none'" class="link-value-empty">
        <el-icon><Link /></el-icon>
        <span>未设置链接</span>
      </div>

      <!-- Product Selector -->
      <div v-else-if="modelValue.type === 'product'" class="link-value-content">
        <div v-if="selectedProduct" class="selected-item">
          <img v-if="selectedProduct.image" :src="selectedProduct.image" class="item-image" />
          <div class="item-info">
            <span class="item-name">{{ selectedProduct.name }}</span>
            <span class="item-id">ID: {{ selectedProduct.id }}</span>
          </div>
          <el-button type="danger" link @click="clearSelection">
            <el-icon><Close /></el-icon>
          </el-button>
        </div>
        <el-button v-else type="primary" plain @click="openProductDialog">
          <el-icon><Plus /></el-icon>
          选择商品
        </el-button>
      </div>

      <!-- Category Selector -->
      <div v-else-if="modelValue.type === 'category'" class="link-value-content">
        <div v-if="selectedCategory" class="selected-item">
          <el-icon class="item-icon"><Folder /></el-icon>
          <div class="item-info">
            <span class="item-name">{{ selectedCategory.name }}</span>
            <span class="item-id">ID: {{ selectedCategory.id }}</span>
          </div>
          <el-button type="danger" link @click="clearSelection">
            <el-icon><Close /></el-icon>
          </el-button>
        </div>
        <el-button v-else type="primary" plain @click="openCategoryDialog">
          <el-icon><Plus /></el-icon>
          选择分类
        </el-button>
      </div>

      <!-- Page Selector -->
      <div v-else-if="modelValue.type === 'page'" class="link-value-content">
        <el-select
          :model-value="modelValue.value"
          placeholder="选择页面"
          class="page-select"
          @change="handlePageChange"
        >
          <el-option-group label="系统页面">
            <el-option
              v-for="page in systemPages"
              :key="page.value"
              :label="page.label"
              :value="page.value"
            />
          </el-option-group>
          <el-option-group v-if="customPages.length > 0" label="自定义页面">
            <el-option
              v-for="page in customPages"
              :key="page.value"
              :label="page.label"
              :value="page.value"
            />
          </el-option-group>
        </el-select>
      </div>

      <!-- Live Room Selector -->
      <div v-else-if="modelValue.type === 'live'" class="link-value-content">
        <div v-if="selectedLiveRoom" class="selected-item">
          <el-icon class="item-icon live-icon"><VideoCamera /></el-icon>
          <div class="item-info">
            <span class="item-name">{{ selectedLiveRoom.name }}</span>
            <span class="item-id">ID: {{ selectedLiveRoom.id }}</span>
          </div>
          <el-button type="danger" link @click="clearSelection">
            <el-icon><Close /></el-icon>
          </el-button>
        </div>
        <el-button v-else type="primary" plain @click="openLiveDialog">
          <el-icon><Plus /></el-icon>
          选择直播间
        </el-button>
      </div>

      <!-- External URL Input -->
      <div v-else-if="modelValue.type === 'url'" class="link-value-content">
        <el-input
          :model-value="modelValue.value"
          placeholder="请输入链接地址，如 https://example.com"
          clearable
          @input="handleUrlInput"
        >
          <template #prefix>
            <el-icon><Link /></el-icon>
          </template>
        </el-input>
        <div class="url-tips">
          <el-icon><InfoFilled /></el-icon>
          <span>支持 http:// 或 https:// 开头的链接</span>
        </div>
      </div>
    </div>

    <!-- Product Selection Dialog -->
    <el-dialog
      v-model="productDialogVisible"
      title="选择商品"
      width="600px"
      :close-on-click-modal="false"
    >
      <div class="search-bar">
        <el-input
          v-model="productSearchKeyword"
          placeholder="搜索商品名称"
          clearable
          @input="handleProductSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
      </div>
      <div class="product-list">
        <div
          v-for="product in filteredProducts"
          :key="product.id"
          class="product-item"
          :class="{ 'is-selected': tempSelectedProduct?.id === product.id }"
          @click="tempSelectedProduct = product"
        >
          <img :src="product.image" class="product-image" />
          <div class="product-info">
            <span class="product-name">{{ product.name }}</span>
            <span class="product-price">¥{{ product.price }}</span>
          </div>
          <el-icon v-if="tempSelectedProduct?.id === product.id" class="check-icon">
            <Check />
          </el-icon>
        </div>
        <el-empty v-if="filteredProducts.length === 0" description="暂无商品" />
      </div>
      <template #footer>
        <el-button @click="productDialogVisible = false">取消</el-button>
        <el-button type="primary" :disabled="!tempSelectedProduct" @click="confirmProductSelection">
          确定
        </el-button>
      </template>
    </el-dialog>

    <!-- Category Selection Dialog -->
    <el-dialog
      v-model="categoryDialogVisible"
      title="选择分类"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-tree
        :data="categoryTree"
        :props="{ label: 'name', children: 'children' }"
        node-key="id"
        highlight-current
        @node-click="handleCategoryNodeClick"
      />
      <template #footer>
        <el-button @click="categoryDialogVisible = false">取消</el-button>
        <el-button type="primary" :disabled="!tempSelectedCategory" @click="confirmCategorySelection">
          确定
        </el-button>
      </template>
    </el-dialog>

    <!-- Live Room Selection Dialog -->
    <el-dialog
      v-model="liveDialogVisible"
      title="选择直播间"
      width="600px"
      :close-on-click-modal="false"
    >
      <div class="search-bar">
        <el-input
          v-model="liveSearchKeyword"
          placeholder="搜索直播间名称"
          clearable
          @input="handleLiveSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
      </div>
      <div class="live-list">
        <div
          v-for="room in filteredLiveRooms"
          :key="room.id"
          class="live-item"
          :class="{ 'is-selected': tempSelectedLiveRoom?.id === room.id }"
          @click="tempSelectedLiveRoom = room"
        >
          <div class="live-status" :class="room.status">
            {{ room.status === 'live' ? '直播中' : room.status === 'upcoming' ? '预告' : '回放' }}
          </div>
          <div class="live-info">
            <span class="live-name">{{ room.name }}</span>
            <span class="live-time">{{ room.time }}</span>
          </div>
          <el-icon v-if="tempSelectedLiveRoom?.id === room.id" class="check-icon">
            <Check />
          </el-icon>
        </div>
        <el-empty v-if="filteredLiveRooms.length === 0" description="暂无直播间" />
      </div>
      <template #footer>
        <el-button @click="liveDialogVisible = false">取消</el-button>
        <el-button type="primary" :disabled="!tempSelectedLiveRoom" @click="confirmLiveSelection">
          确定
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import {
  Link,
  Close,
  Plus,
  Folder,
  VideoCamera,
  InfoFilled,
  Search,
  Check,
  Goods,
  Document,
  ChromeFilled
} from '@element-plus/icons-vue'
import type { LinkConfig, LinkType } from './components/types'

// Types
interface ProductItem {
  id: number
  name: string
  image: string
  price: number
}

interface CategoryItem {
  id: number
  name: string
  children?: CategoryItem[]
}

interface LiveRoomItem {
  id: number
  name: string
  status: 'live' | 'upcoming' | 'replay'
  time: string
}

interface PageOption {
  label: string
  value: string
}

// Props
const props = withDefaults(defineProps<{
  modelValue: LinkConfig
  /** Available products for selection */
  products?: ProductItem[]
  /** Category tree data */
  categories?: CategoryItem[]
  /** Available live rooms */
  liveRooms?: LiveRoomItem[]
  /** Custom pages */
  customPages?: PageOption[]
}>(), {
  products: () => [],
  categories: () => [],
  liveRooms: () => [],
  customPages: () => []
})

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: LinkConfig): void
}>()

// Link types configuration
const linkTypes = [
  { value: 'none' as LinkType, label: '无链接', icon: Link },
  { value: 'product' as LinkType, label: '商品', icon: Goods },
  { value: 'category' as LinkType, label: '分类', icon: Folder },
  { value: 'page' as LinkType, label: '页面', icon: Document },
  { value: 'live' as LinkType, label: '直播间', icon: VideoCamera },
  { value: 'url' as LinkType, label: '外部链接', icon: ChromeFilled }
]

// System pages
const systemPages: PageOption[] = [
  { label: '首页', value: '/pages/index/index' },
  { label: '分类页', value: '/pages/category/index' },
  { label: '购物车', value: '/pages/cart/index' },
  { label: '个人中心', value: '/pages/user/index' },
  { label: '订单列表', value: '/pages/order/list' },
  { label: '收藏列表', value: '/pages/user/collect' },
  { label: '优惠券', value: '/pages/coupon/index' },
  { label: '积分商城', value: '/pages/points/index' }
]

// Dialog visibility
const productDialogVisible = ref(false)
const categoryDialogVisible = ref(false)
const liveDialogVisible = ref(false)

// Search keywords
const productSearchKeyword = ref('')
const liveSearchKeyword = ref('')

// Temporary selections
const tempSelectedProduct = ref<ProductItem | null>(null)
const tempSelectedCategory = ref<CategoryItem | null>(null)
const tempSelectedLiveRoom = ref<LiveRoomItem | null>(null)

// Selected items (based on current value)
const selectedProduct = computed(() => {
  if (props.modelValue.type !== 'product' || !props.modelValue.value) return null
  return props.products.find(p => p.id.toString() === props.modelValue.value) || null
})

const selectedCategory = computed(() => {
  if (props.modelValue.type !== 'category' || !props.modelValue.value) return null
  const findCategory = (items: CategoryItem[]): CategoryItem | null => {
    for (const item of items) {
      if (item.id.toString() === props.modelValue.value) return item
      if (item.children) {
        const found = findCategory(item.children)
        if (found) return found
      }
    }
    return null
  }
  return findCategory(props.categories)
})

const selectedLiveRoom = computed(() => {
  if (props.modelValue.type !== 'live' || !props.modelValue.value) return null
  return props.liveRooms.find(r => r.id.toString() === props.modelValue.value) || null
})

// Filtered lists
const filteredProducts = computed(() => {
  if (!productSearchKeyword.value) return props.products
  const keyword = productSearchKeyword.value.toLowerCase()
  return props.products.filter(p => p.name.toLowerCase().includes(keyword))
})

const filteredLiveRooms = computed(() => {
  if (!liveSearchKeyword.value) return props.liveRooms
  const keyword = liveSearchKeyword.value.toLowerCase()
  return props.liveRooms.filter(r => r.name.toLowerCase().includes(keyword))
})

// Category tree
const categoryTree = computed(() => props.categories)

// Handle type change
function handleTypeChange(type: LinkType) {
  emit('update:modelValue', {
    type,
    value: '',
    title: ''
  })
}

// Clear selection
function clearSelection() {
  emit('update:modelValue', {
    ...props.modelValue,
    value: '',
    title: ''
  })
}

// Open dialogs
function openProductDialog() {
  tempSelectedProduct.value = selectedProduct.value
  productSearchKeyword.value = ''
  productDialogVisible.value = true
}

function openCategoryDialog() {
  tempSelectedCategory.value = selectedCategory.value
  categoryDialogVisible.value = true
}

function openLiveDialog() {
  tempSelectedLiveRoom.value = selectedLiveRoom.value
  liveSearchKeyword.value = ''
  liveDialogVisible.value = true
}

// Confirm selections
function confirmProductSelection() {
  if (tempSelectedProduct.value) {
    emit('update:modelValue', {
      type: 'product',
      value: tempSelectedProduct.value.id.toString(),
      title: tempSelectedProduct.value.name
    })
  }
  productDialogVisible.value = false
}

function confirmCategorySelection() {
  if (tempSelectedCategory.value) {
    emit('update:modelValue', {
      type: 'category',
      value: tempSelectedCategory.value.id.toString(),
      title: tempSelectedCategory.value.name
    })
  }
  categoryDialogVisible.value = false
}

function confirmLiveSelection() {
  if (tempSelectedLiveRoom.value) {
    emit('update:modelValue', {
      type: 'live',
      value: tempSelectedLiveRoom.value.id.toString(),
      title: tempSelectedLiveRoom.value.name
    })
  }
  liveDialogVisible.value = false
}

// Handle category node click
function handleCategoryNodeClick(data: CategoryItem) {
  tempSelectedCategory.value = data
}

// Handle page change
function handlePageChange(value: string) {
  const page = [...systemPages, ...props.customPages].find(p => p.value === value)
  emit('update:modelValue', {
    type: 'page',
    value,
    title: page?.label || ''
  })
}

// Handle URL input
function handleUrlInput(value: string) {
  emit('update:modelValue', {
    type: 'url',
    value,
    title: ''
  })
}

// Search handlers
function handleProductSearch() {
  // Search is handled by computed property
}

function handleLiveSearch() {
  // Search is handled by computed property
}
</script>


<style scoped lang="scss">
.link-selector {
  width: 100%;
}

.link-type-selector {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 16px;
}

.link-type-item {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 8px 12px;
  background: #f5f7fa;
  border: 1px solid transparent;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;

  &:hover {
    background: #e6f7ff;
    border-color: #91d5ff;
  }

  &.is-active {
    background: #e6f7ff;
    border-color: #1890ff;
    color: #1890ff;
  }
}

.link-type-icon {
  font-size: 16px;
}

.link-type-label {
  font-size: 13px;
}

.link-value-wrapper {
  min-height: 60px;
}

.link-value-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 20px;
  background: #fafafa;
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  color: #999;
}

.link-value-content {
  .page-select {
    width: 100%;
  }
}

.selected-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: #f5f7fa;
  border-radius: 6px;
}

.item-image {
  width: 48px;
  height: 48px;
  object-fit: cover;
  border-radius: 4px;
}

.item-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #e6f7ff;
  border-radius: 4px;
  font-size: 24px;
  color: #1890ff;

  &.live-icon {
    background: #fff1f0;
    color: #ff4d4f;
  }
}

.item-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
  overflow: hidden;
}

.item-name {
  font-size: 14px;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item-id {
  font-size: 12px;
  color: #999;
}

.url-tips {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 8px;
  font-size: 12px;
  color: #999;
}

.search-bar {
  margin-bottom: 16px;
}

.product-list,
.live-list {
  max-height: 400px;
  overflow-y: auto;
}

.product-item,
.live-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border: 1px solid #e8e8e8;
  border-radius: 6px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.2s;

  &:hover {
    border-color: #1890ff;
    background: #f0f9ff;
  }

  &.is-selected {
    border-color: #1890ff;
    background: #e6f7ff;
  }
}

.product-image {
  width: 60px;
  height: 60px;
  object-fit: cover;
  border-radius: 4px;
}

.product-info,
.live-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
  overflow: hidden;
}

.product-name,
.live-name {
  font-size: 14px;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-price {
  font-size: 14px;
  color: #e93323;
  font-weight: 500;
}

.live-status {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;

  &.live {
    background: #fff1f0;
    color: #ff4d4f;
  }

  &.upcoming {
    background: #fff7e6;
    color: #fa8c16;
  }

  &.replay {
    background: #f0f0f0;
    color: #666;
  }
}

.live-time {
  font-size: 12px;
  color: #999;
}

.check-icon {
  font-size: 20px;
  color: #1890ff;
}
</style>
