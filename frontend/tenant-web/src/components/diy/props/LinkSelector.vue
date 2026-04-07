<template>
  <div class="link-selector">
    <!-- 当前链接展示 -->
    <div class="link-display" @click="openDialog">
      <div class="link-info">
        <el-tag v-if="modelValue.type !== 'none'" :type="tagType" size="small">{{ linkTypeLabel }}</el-tag>
        <span v-if="modelValue.type === 'none'" class="no-link">未设置链接</span>
        <span v-else class="link-value">{{ displayValue }}</span>
      </div>
      <el-button type="primary" link size="small">
        <el-icon><Edit /></el-icon>
        选择
      </el-button>
    </div>

    <!-- 链接选择弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      title="选择链接"
      width="640px"
      append-to-body
      :close-on-click-modal="false"
      class="link-dialog"
    >
      <div class="link-dialog-body">
        <!-- 左侧链接类型 -->
        <div class="link-types">
          <div
            v-for="item in linkTypes"
            :key="item.value"
            class="link-type-item"
            :class="{ active: selectedType === item.value }"
            @click="selectedType = item.value"
          >
            <el-icon :size="18"><component :is="item.icon" /></el-icon>
            <span>{{ item.label }}</span>
          </div>
        </div>

        <!-- 右侧内容区 -->
        <div class="link-content">
          <!-- 无跳转 -->
          <div v-if="selectedType === 'none'" class="link-empty">
            <el-icon :size="48" color="#ddd"><Link /></el-icon>
            <p>不设置任何跳转链接</p>
          </div>

          <!-- 商品选择 -->
          <div v-else-if="selectedType === 'product'" class="link-search-area">
            <el-input v-model="searchKeyword" placeholder="搜索商品名称或ID" :prefix-icon="Search" clearable @input="handleSearch" />
            <div class="page-list">
              <div class="page-item" :class="{ selected: selectedValue === 'hot' }" @click="selectValue('hot', '热销商品')">
                <el-icon><TrendCharts /></el-icon><span>热销商品页</span>
              </div>
              <div class="page-item" :class="{ selected: selectedValue === 'new' }" @click="selectValue('new', '新品上架')">
                <el-icon><Sunrise /></el-icon><span>新品上架页</span>
              </div>
              <el-divider content-position="left" style="margin: 8px 0">指定商品ID</el-divider>
              <el-input v-model="manualInput" placeholder="输入商品ID，如: 123" @change="selectValue(manualInput, `商品#${manualInput}`)" />
            </div>
          </div>

          <!-- 分类选择 -->
          <div v-else-if="selectedType === 'category'" class="link-search-area">
            <el-input v-model="searchKeyword" placeholder="搜索分类名称" :prefix-icon="Search" clearable />
            <div class="page-list">
              <div class="page-item" :class="{ selected: selectedValue === 'all' }" @click="selectValue('all', '全部分类')">
                <el-icon><Grid /></el-icon><span>全部分类页</span>
              </div>
              <el-divider content-position="left" style="margin: 8px 0">指定分类ID</el-divider>
              <el-input v-model="manualInput" placeholder="输入分类ID，如: 5" @change="selectValue(manualInput, `分类#${manualInput}`)" />
            </div>
          </div>

          <!-- 页面选择 -->
          <div v-else-if="selectedType === 'page'" class="link-search-area">
            <div class="page-list">
              <div
                v-for="page in internalPages"
                :key="page.path"
                class="page-item"
                :class="{ selected: selectedValue === page.path }"
                @click="selectValue(page.path, page.name)"
              >
                <el-icon><component :is="page.icon" /></el-icon>
                <div class="page-info">
                  <span class="page-name">{{ page.name }}</span>
                  <span class="page-path">{{ page.path }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- 直播间 -->
          <div v-else-if="selectedType === 'live'" class="link-search-area">
            <div class="page-list">
              <div class="page-item" :class="{ selected: selectedValue === 'live-list' }" @click="selectValue('live-list', '直播列表')">
                <el-icon><VideoCameraFilled /></el-icon><span>直播列表页</span>
              </div>
              <el-divider content-position="left" style="margin: 8px 0">指定直播间ID</el-divider>
              <el-input v-model="manualInput" placeholder="输入直播间ID" @change="selectValue(manualInput, `直播间#${manualInput}`)" />
            </div>
          </div>

          <!-- 外部链接 -->
          <div v-else-if="selectedType === 'url'" class="link-search-area">
            <el-input
              v-model="urlInput"
              placeholder="请输入完整的链接地址，例如：https://example.com"
              type="textarea"
              :rows="3"
            />
            <div class="url-tips">
              <el-icon><InfoFilled /></el-icon>
              <span>请输入完整的 URL 地址（包含 http:// 或 https://）</span>
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <el-button @click="handleCancel">取消</el-button>
        <el-button v-if="modelValue.type !== 'none'" type="danger" plain @click="handleClear">清除链接</el-button>
        <el-button type="primary" @click="handleConfirm">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import {
  Edit, Search, Link, Grid, InfoFilled,
  HomeFilled, Goods, ShoppingCart, User,
  Document, Ticket, ChatDotRound,
  VideoCameraFilled, TrendCharts, Sunrise,
  List, Setting, Bell
} from '@element-plus/icons-vue'
import type { LinkConfig, LinkType } from '../components/types'

const props = defineProps<{
  modelValue: LinkConfig
  /** 可选：限制可用的链接类型 */
  allowedTypes?: LinkType[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: LinkConfig): void
}>()

const dialogVisible = ref(false)
const selectedType = ref<LinkType>('none')
const selectedValue = ref('')
const selectedTitle = ref('')
const searchKeyword = ref('')
const manualInput = ref('')
const urlInput = ref('')

// 链接类型定义
const allLinkTypes = [
  { value: 'none' as LinkType, label: '无跳转', icon: Link },
  { value: 'product' as LinkType, label: '商品', icon: Goods },
  { value: 'category' as LinkType, label: '分类', icon: Grid },
  { value: 'page' as LinkType, label: '页面', icon: Document },
  { value: 'live' as LinkType, label: '直播间', icon: VideoCameraFilled },
  { value: 'url' as LinkType, label: '外部链接', icon: Link }
]

const linkTypes = computed(() => {
  if (props.allowedTypes) {
    return allLinkTypes.filter(t => props.allowedTypes!.includes(t.value))
  }
  return allLinkTypes
})

// 内置页面地址库
const internalPages = [
  { name: '首页', path: '/pages/index/index', icon: HomeFilled },
  { name: '分类页', path: '/pages/category/index', icon: Grid },
  { name: '购物车', path: '/pages/cart/index', icon: ShoppingCart },
  { name: '个人中心', path: '/pages/user/index', icon: User },
  { name: '搜索页', path: '/pages/search/index', icon: Search },
  { name: '订单列表', path: '/pages/order/list', icon: List },
  { name: '优惠券', path: '/pages/coupon/index', icon: Ticket },
  { name: '消息中心', path: '/pages/message/index', icon: ChatDotRound },
  { name: '收藏列表', path: '/pages/collect/index', icon: Bell },
  { name: '设置', path: '/pages/user/setting', icon: Setting }
]

// 计算属性
const tagType = computed(() => {
  const map: Record<string, '' | 'success' | 'warning' | 'danger' | 'info'> = {
    product: '', category: 'success', page: 'info', live: 'danger', url: 'warning'
  }
  return map[props.modelValue.type] || 'info'
})

const linkTypeLabel = computed(() => {
  const item = allLinkTypes.find(t => t.value === props.modelValue.type)
  return item?.label || '未知'
})

const displayValue = computed(() => {
  if (props.modelValue.title) return props.modelValue.title
  if (props.modelValue.value) return props.modelValue.value
  return ''
})

// 方法
function openDialog() {
  selectedType.value = props.modelValue.type || 'none'
  selectedValue.value = props.modelValue.value || ''
  selectedTitle.value = props.modelValue.title || ''
  manualInput.value = ''
  urlInput.value = props.modelValue.type === 'url' ? props.modelValue.value : ''
  searchKeyword.value = ''
  dialogVisible.value = true
}

function selectValue(value: string, title: string) {
  selectedValue.value = value
  selectedTitle.value = title
}

function handleSearch() {
  // 搜索逻辑（实际项目中可调用 API 搜索商品/分类）
}

function handleConfirm() {
  let value = selectedValue.value
  let title = selectedTitle.value

  if (selectedType.value === 'url') {
    value = urlInput.value
    title = urlInput.value
  }

  emit('update:modelValue', {
    type: selectedType.value,
    value,
    title
  })
  dialogVisible.value = false
}

function handleClear() {
  emit('update:modelValue', { type: 'none', value: '', title: '' })
  dialogVisible.value = false
}

function handleCancel() {
  dialogVisible.value = false
}
</script>

<style scoped lang="scss">
.link-display {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  border: 1px solid #e8e8e8;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
  background: #fafafa;
  &:hover { border-color: #1890ff; background: #f0f7ff; }
}
.link-info {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 0;
  .no-link { color: #999; font-size: 13px; }
  .link-value { font-size: 13px; color: #333; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
}

.link-dialog-body {
  display: flex;
  height: 400px;
  border: 1px solid #eee;
  border-radius: 8px;
  overflow: hidden;
}
.link-types {
  width: 140px;
  background: #fafafa;
  border-right: 1px solid #eee;
  padding: 8px 0;
  overflow-y: auto;
}
.link-type-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 16px;
  cursor: pointer;
  font-size: 13px;
  color: #666;
  transition: all 0.2s;
  &:hover { color: #333; background: #f0f0f0; }
  &.active { color: #1890ff; background: #e6f7ff; font-weight: 500; border-right: 2px solid #1890ff; }
}
.link-content {
  flex: 1;
  padding: 16px;
  overflow-y: auto;
}
.link-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #999;
  gap: 12px;
  p { font-size: 14px; }
}
.link-search-area {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.page-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.page-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
  font-size: 13px;
  color: #333;
  &:hover { background: #f5f7fa; }
  &.selected { background: #e6f7ff; color: #1890ff; font-weight: 500; }
  .page-info {
    display: flex;
    flex-direction: column;
    .page-name { font-size: 13px; }
    .page-path { font-size: 11px; color: #999; }
  }
}
.url-tips {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #999;
  margin-top: 4px;
}
</style>
