<template>
  <div class="phone-preview-wrapper">
    <div class="phone-frame">
      <!-- 手机顶部刘海区域 -->
      <div class="phone-notch">
        <div class="notch-inner"></div>
      </div>
      
      <!-- 状态栏 -->
      <div class="phone-status-bar">
        <span class="time">{{ currentTime }}</span>
        <div class="status-icons">
          <svg class="icon-signal" viewBox="0 0 24 24" width="16" height="16">
            <path fill="currentColor" d="M2 22h2V12H2v10zm4 0h2V9H6v13zm4 0h2V6h-2v16zm4 0h2V3h-2v19zm4 0h2V0h-2v22z"/>
          </svg>
          <svg class="icon-wifi" viewBox="0 0 24 24" width="16" height="16">
            <path fill="currentColor" d="M1 9l2 2c4.97-4.97 13.03-4.97 18 0l2-2C16.93 2.93 7.08 2.93 1 9zm8 8l3 3 3-3c-1.65-1.66-4.34-1.66-6 0zm-4-4l2 2c2.76-2.76 7.24-2.76 10 0l2-2C15.14 9.14 8.87 9.14 5 13z"/>
          </svg>
          <div class="battery">
            <div class="battery-level"></div>
          </div>
        </div>
      </div>
      
      <!-- 导航栏 -->
      <div class="phone-nav-bar">
        <span class="page-title">{{ pageConfig.title || '首页' }}</span>
      </div>
      
      <!-- 内容区域 -->
      <div
        class="phone-content"
        :style="contentStyle"
        @dragover.prevent="handleDragOver"
        @dragleave="handleDragLeave"
        @drop="handleDrop"
      >
        <!-- 拖拽占位提示 -->
        <div v-if="isDragging && components.length === 0" class="drop-placeholder">
          <div class="placeholder-content">
            <el-icon :size="32"><Plus /></el-icon>
            <p>释放鼠标添加组件</p>
          </div>
        </div>
        
        <draggable
          v-model="components"
          item-key="id"
          :group="{ name: 'diy-components', pull: true, put: true }"
          handle=".drag-handle"
          ghost-class="ghost"
          chosen-class="chosen"
          drag-class="dragging"
          animation="200"
          @start="onDragStart"
          @end="onDragEnd"
          @change="handleChange"
        >
          <template #item="{ element, index }">
            <div
              class="preview-component"
              :class="{
                active: selectedIndex === index,
                hidden: element.isHidden,
                hovered: hoveredIndex === index
              }"
              @click="selectComponent(index)"
              @mouseenter="hoveredIndex = index"
              @mouseleave="hoveredIndex = -1"
            >
              <!-- 组件名称标签 -->
              <div class="component-label" v-show="hoveredIndex === index || selectedIndex === index">
                <span>{{ element.name }}</span>
              </div>
              
              <!-- 组件操作工具栏 -->
              <transition name="toolbar-fade">
                <div 
                  class="component-toolbar" 
                  v-show="hoveredIndex === index || selectedIndex === index"
                  @click.stop
                >
                  <el-tooltip content="拖拽排序" placement="top" :show-after="500">
                    <div class="toolbar-btn drag-handle">
                      <el-icon><Rank /></el-icon>
                    </div>
                  </el-tooltip>
                  <el-tooltip content="上移" placement="top" :show-after="500">
                    <div 
                      class="toolbar-btn" 
                      :class="{ disabled: index === 0 }"
                      @click="moveComponent(index, 'up')"
                    >
                      <el-icon><Top /></el-icon>
                    </div>
                  </el-tooltip>
                  <el-tooltip content="下移" placement="top" :show-after="500">
                    <div 
                      class="toolbar-btn"
                      :class="{ disabled: index === components.length - 1 }"
                      @click="moveComponent(index, 'down')"
                    >
                      <el-icon><Bottom /></el-icon>
                    </div>
                  </el-tooltip>
                  <el-tooltip content="复制" placement="top" :show-after="500">
                    <div class="toolbar-btn" @click="copyComponent(index)">
                      <el-icon><CopyDocument /></el-icon>
                    </div>
                  </el-tooltip>
                  <el-tooltip :content="element.isHidden ? '显示' : '隐藏'" placement="top" :show-after="500">
                    <div class="toolbar-btn" @click="toggleHide(index)">
                      <el-icon>
                        <View v-if="element.isHidden" />
                        <Hide v-else />
                      </el-icon>
                    </div>
                  </el-tooltip>
                  <el-tooltip content="删除" placement="top" :show-after="500">
                    <div class="toolbar-btn delete-btn" @click="confirmDelete(index)">
                      <el-icon><Delete /></el-icon>
                    </div>
                  </el-tooltip>
                </div>
              </transition>
              
              <!-- 隐藏状态遮罩 -->
              <div v-if="element.isHidden" class="hidden-overlay">
                <el-icon :size="24"><Hide /></el-icon>
                <span>已隐藏</span>
              </div>
              
              <!-- 组件预览内容 -->
              <component 
                :is="getPreviewComponent(element.type)" 
                :props="element.props"
                :class="{ 'component-hidden': element.isHidden }"
              />
            </div>
          </template>
        </draggable>
        
        <!-- 空状态提示 -->
        <div v-if="components.length === 0 && !isDragging" class="empty-tip">
          <el-icon :size="48"><Plus /></el-icon>
          <p>拖拽左侧组件到此处</p>
          <p class="sub-tip">或点击组件直接添加</p>
        </div>
      </div>
      
      <!-- 底部导航栏 -->
      <div class="phone-footer" v-if="footerConfig?.enabled !== false">
        <div class="tab-bar" :style="footerStyle">
          <div 
            v-for="(item, index) in footerItems" 
            :key="index"
            class="tab-item"
            :class="{ active: index === 0 }"
            :style="{ color: index === 0 ? footerConfig?.activeColor || '#1890ff' : footerConfig?.inactiveColor || '#999' }"
          >
            <el-icon :size="20">
              <component :is="getFooterIcon(item.icon)" />
            </el-icon>
            <span>{{ item.text }}</span>
          </div>
        </div>
      </div>
      
      <!-- 手机底部指示条 -->
      <div class="phone-home-indicator"></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, defineAsyncComponent, onMounted, onUnmounted } from 'vue'
import draggable from 'vuedraggable'
import { ElMessageBox } from 'element-plus'
import { 
  Rank, Delete, Plus, Top, Bottom, CopyDocument, View, Hide,
  HomeFilled, Grid, ShoppingCart, User, Search, ChatDotRound
} from '@element-plus/icons-vue'
import type { DiyComponent, PageConfig } from '@/api/diy'
import type { FooterConfig, FooterItem } from './components/types'

// 预览组件映射
const previewComponents: Record<string, any> = {
  banner: defineAsyncComponent(() => import('./preview/BannerPreview.vue')),
  productList: defineAsyncComponent(() => import('./preview/ProductListPreview.vue')),
  categoryNav: defineAsyncComponent(() => import('./preview/CategoryNavPreview.vue')),
  imageAd: defineAsyncComponent(() => import('./preview/ImageAdPreview.vue')),
  richText: defineAsyncComponent(() => import('./preview/RichTextPreview.vue')),
  title: defineAsyncComponent(() => import('./preview/TitlePreview.vue')),
  search: defineAsyncComponent(() => import('./preview/SearchPreview.vue')),
  notice: defineAsyncComponent(() => import('./preview/NoticePreview.vue')),
  // 营销组件
  coupon: defineAsyncComponent(() => import('./preview/CouponPreview.vue')),
  seckill: defineAsyncComponent(() => import('./preview/SeckillPreview.vue')),
  groupBuy: defineAsyncComponent(() => import('./preview/GroupBuyPreview.vue')),
  // 直播组件
  liveEntry: defineAsyncComponent(() => import('./preview/LivePreview.vue')),
  // 媒体组件
  video: defineAsyncComponent(() => import('./preview/VideoPreview.vue')),
  // 商品组件
  ranking: defineAsyncComponent(() => import('./preview/RankingPreview.vue')),
  // 布局组件
  magicCube: defineAsyncComponent(() => import('./preview/MagicCubePreview.vue')),
  navMenu: defineAsyncComponent(() => import('./preview/NavMenuPreview.vue')),
  tabNav: defineAsyncComponent(() => import('./preview/TabNavPreview.vue')),
  hotspot: defineAsyncComponent(() => import('./preview/HotspotPreview.vue')),
  divider: defineAsyncComponent(() => import('./preview/DividerPreview.vue')),
  blank: defineAsyncComponent(() => import('./preview/BlankPreview.vue')),
  // 互动组件
  signIn: defineAsyncComponent(() => import('./preview/SignInPreview.vue')),
  newsRoll: defineAsyncComponent(() => import('./preview/NewsRollPreview.vue')),
  userInfo: defineAsyncComponent(() => import('./preview/UserInfoPreview.vue')),
  floatService: defineAsyncComponent(() => import('./preview/FloatServicePreview.vue'))
}

// 底部导航图标映射
const footerIcons: Record<string, any> = {
  home: HomeFilled,
  'home-fill': HomeFilled,
  grid: Grid,
  'grid-fill': Grid,
  cart: ShoppingCart,
  'cart-fill': ShoppingCart,
  user: User,
  'user-fill': User,
  search: Search,
  'search-fill': Search,
  message: ChatDotRound,
  'message-fill': ChatDotRound
}

const props = defineProps<{
  modelValue: DiyComponent[]
  pageConfig: PageConfig
  selectedIndex: number
  footerConfig?: FooterConfig
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: DiyComponent[]): void
  (e: 'update:selectedIndex', value: number): void
  (e: 'add', component: any): void
  (e: 'change'): void
}>()

// 状态
const hoveredIndex = ref(-1)
const isDragging = ref(false)
const currentTime = ref('9:41')

// 计算属性
const components = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const contentStyle = computed(() => ({
  backgroundColor: props.pageConfig.backgroundColor || '#f5f5f5',
  backgroundImage: props.pageConfig.backgroundImage ? `url(${props.pageConfig.backgroundImage})` : 'none',
  backgroundSize: 'cover',
  backgroundPosition: 'center'
}))

const footerStyle = computed(() => ({
  backgroundColor: props.footerConfig?.backgroundColor || '#ffffff'
}))

const footerItems = computed<FooterItem[]>(() => {
  if (props.footerConfig?.items && props.footerConfig.items.length > 0) {
    return props.footerConfig.items
  }
  // 默认底部导航
  return [
    { icon: 'home', activeIcon: 'home-fill', text: '首页', link: '/pages/index/index' },
    { icon: 'grid', activeIcon: 'grid-fill', text: '分类', link: '/pages/category/index' },
    { icon: 'cart', activeIcon: 'cart-fill', text: '购物车', link: '/pages/cart/index' },
    { icon: 'user', activeIcon: 'user-fill', text: '我的', link: '/pages/user/index' }
  ]
})

// 方法
function getPreviewComponent(type: string) {
  return previewComponents[type] || null
}

function getFooterIcon(icon: string) {
  return footerIcons[icon] || HomeFilled
}

function selectComponent(index: number) {
  emit('update:selectedIndex', index)
}

function moveComponent(index: number, direction: 'up' | 'down') {
  const newIndex = direction === 'up' ? index - 1 : index + 1
  if (newIndex < 0 || newIndex >= components.value.length) return
  
  const newComponents = [...components.value]
  const [removed] = newComponents.splice(index, 1)
  newComponents.splice(newIndex, 0, removed)
  
  emit('update:modelValue', newComponents)
  emit('update:selectedIndex', newIndex)
  emit('change')
}

function copyComponent(index: number) {
  const component = components.value[index]
  const newComponent = {
    ...component,
    id: `${component.type}_${Date.now()}`,
    props: { ...component.props }
  }
  
  const newComponents = [...components.value]
  newComponents.splice(index + 1, 0, newComponent)
  
  emit('update:modelValue', newComponents)
  emit('update:selectedIndex', index + 1)
  emit('change')
}

function toggleHide(index: number) {
  const newComponents = [...components.value]
  newComponents[index] = {
    ...newComponents[index],
    isHidden: !newComponents[index].isHidden
  }
  emit('update:modelValue', newComponents)
  emit('change')
}

async function confirmDelete(index: number) {
  try {
    await ElMessageBox.confirm(
      '确定要删除该组件吗？',
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    deleteComponent(index)
  } catch {
    // 用户取消
  }
}

function deleteComponent(index: number) {
  const newComponents = [...components.value]
  newComponents.splice(index, 1)
  emit('update:modelValue', newComponents)
  
  // 调整选中索引
  if (props.selectedIndex >= newComponents.length) {
    emit('update:selectedIndex', Math.max(0, newComponents.length - 1))
  } else if (props.selectedIndex > index) {
    emit('update:selectedIndex', props.selectedIndex - 1)
  }
  emit('change')
}

function handleDragOver(event: DragEvent) {
  isDragging.value = true
  event.dataTransfer!.dropEffect = 'copy'
}

function handleDragLeave() {
  isDragging.value = false
}

function handleDrop(event: DragEvent) {
  isDragging.value = false
  const data = event.dataTransfer?.getData('component')
  if (data) {
    const comp = JSON.parse(data)
    emit('add', comp)
  }
}

function onDragStart() {
  // 内部拖拽开始
}

function onDragEnd() {
  // 内部拖拽结束
}

function handleChange() {
  emit('change')
}

// 更新时间
function updateTime() {
  const now = new Date()
  const hours = now.getHours().toString().padStart(2, '0')
  const minutes = now.getMinutes().toString().padStart(2, '0')
  currentTime.value = `${hours}:${minutes}`
}

let timeInterval: number

onMounted(() => {
  updateTime()
  timeInterval = window.setInterval(updateTime, 60000)
})

onUnmounted(() => {
  if (timeInterval) {
    clearInterval(timeInterval)
  }
})
</script>


<style scoped lang="scss">
.phone-preview-wrapper {
  flex: 1;
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding: 40px 20px;
  background: #f4f6f8; /* 延续极简苹果风灰背景 */
  overflow: auto;
  min-height: 100%;
}

.phone-frame {
  width: 375px;
  min-height: 812px;
  background: #fff;
  border-radius: 44px;
  box-shadow: 
    0 0 0 10px #ffffff,
    0 0 0 11px #e6e6e6,
    0 0 0 20px #f0f0f0,
    0 24px 48px rgba(0, 0, 0, 0.08); /* 极简的弥散柔和阴影 */
  overflow: hidden;
  display: flex;
  flex-direction: column;
  position: relative;
  transition: transform 0.3s ease;
}

// 灵动岛 (Dynamic Island)
.phone-notch {
  position: absolute;
  top: 10px;
  left: 50%;
  transform: translateX(-50%);
  width: 100px;
  height: 28px;
  background: #000;
  border-radius: 20px;
  z-index: 100;
  display: flex;
  justify-content: center;
  align-items: center;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
  
  .notch-inner {
    width: 8px;
    height: 8px;
    background: #111;
    border: 1px solid #222;
    border-radius: 50%;
    margin-right: 30px;
  }
}

// 状态栏
.phone-status-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 24px;
  padding-top: 14px;
  font-size: 14px;
  font-weight: 600;
  background: #fff;
  
  .time {
    font-variant-numeric: tabular-nums;
  }
  
  .status-icons {
    display: flex;
    align-items: center;
    gap: 6px;
    
    .icon-signal, .icon-wifi {
      opacity: 0.9;
    }
    
    .battery {
      width: 24px;
      height: 11px;
      border: 1.5px solid currentColor;
      border-radius: 3px;
      position: relative;
      opacity: 0.9;
      
      &::after {
        content: '';
        position: absolute;
        right: -4px;
        top: 50%;
        transform: translateY(-50%);
        width: 2px;
        height: 5px;
        background: currentColor;
        border-radius: 0 1px 1px 0;
      }
      
      .battery-level {
        position: absolute;
        left: 1px;
        top: 1px;
        bottom: 1px;
        width: 70%;
        background: #34c759;
        border-radius: 1px;
      }
    }
  }
}

// 导航栏
.phone-nav-bar {
  padding: 12px 16px;
  text-align: center;
  font-size: 17px;
  font-weight: 600;
  background: #fff;
  border-bottom: 0.5px solid #e5e5e5;
  
  .page-title {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

// 内容区域
.phone-content {
  flex: 1;
  min-height: 500px;
  overflow-y: auto;
  position: relative;
  
  &::-webkit-scrollbar {
    width: 4px;
  }
  
  &::-webkit-scrollbar-thumb {
    background: rgba(0, 0, 0, 0.2);
    border-radius: 2px;
  }
}

// 拖拽占位提示
.drop-placeholder {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(24, 144, 255, 0.1);
  border: 2px dashed #1890ff;
  z-index: 10;
  
  .placeholder-content {
    text-align: center;
    color: #1890ff;
    
    p {
      margin-top: 8px;
      font-size: 14px;
    }
  }
}

// 预览组件
.preview-component {
  position: relative;
  border: 2px solid transparent;
  transition: all 0.2s ease;
  
  &:hover {
    border-color: rgba(24, 144, 255, 0.5);
  }
  
  &.active {
    border-color: #1890ff;
    box-shadow: 0 0 0 2px rgba(24, 144, 255, 0.2);
  }
  
  &.hovered:not(.active) {
    border-color: rgba(24, 144, 255, 0.3);
  }
  
  &.hidden {
    opacity: 0.6;
  }
}

// 组件名称标签
.component-label {
  position: absolute;
  top: 0;
  left: 0;
  background: #1890ff;
  color: #fff;
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 0 0 4px 0;
  z-index: 11;
  white-space: nowrap;
}

// 组件操作工具栏
.component-toolbar {
  position: absolute;
  top: 0;
  right: 0;
  display: flex;
  background: #1890ff;
  border-radius: 0 0 0 8px;
  z-index: 12;
  overflow: hidden;
  
  .toolbar-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    color: #fff;
    cursor: pointer;
    transition: background 0.2s;
    
    &:hover {
      background: rgba(255, 255, 255, 0.2);
    }
    
    &.disabled {
      opacity: 0.5;
      cursor: not-allowed;
      
      &:hover {
        background: transparent;
      }
    }
    
    &.drag-handle {
      cursor: move;
    }
    
    &.delete-btn:hover {
      background: #ff4d4f;
    }
    
    .el-icon {
      font-size: 14px;
    }
  }
}

// 工具栏动画
.toolbar-fade-enter-active,
.toolbar-fade-leave-active {
  transition: opacity 0.2s, transform 0.2s;
}

.toolbar-fade-enter-from,
.toolbar-fade-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}

// 隐藏状态遮罩
.hidden-overlay {
  position: absolute;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #fff;
  z-index: 10;
  
  span {
    margin-top: 4px;
    font-size: 12px;
  }
}

.component-hidden {
  filter: grayscale(50%);
}

// 拖拽样式
.ghost {
  opacity: 0.5;
  background: #e6f7ff;
  border: 2px dashed #1890ff !important;
}

.chosen {
  box-shadow: 0 4px 12px rgba(24, 144, 255, 0.3);
}

.dragging {
  opacity: 0.8;
  transform: scale(1.02);
}

// 空状态提示
.empty-tip {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  color: #999;
  
  .el-icon {
    color: #ddd;
  }
  
  p {
    margin-top: 12px;
    font-size: 14px;
  }
  
  .sub-tip {
    margin-top: 4px;
    font-size: 12px;
    color: #bbb;
  }
}

// 底部导航
.phone-footer {
  background: #fff;
  border-top: 0.5px solid #e5e5e5;
  
  .tab-bar {
    display: flex;
    justify-content: space-around;
    padding: 6px 0 20px;
  }
  
  .tab-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    font-size: 10px;
    cursor: pointer;
    transition: color 0.2s;
    
    .el-icon {
      margin-bottom: 2px;
    }
    
    span {
      font-size: 10px;
    }
  }
}

// 底部指示条
.phone-home-indicator {
  width: 134px;
  height: 5px;
  background: #1a1a1a;
  border-radius: 3px;
  margin: 8px auto 8px;
}
</style>
