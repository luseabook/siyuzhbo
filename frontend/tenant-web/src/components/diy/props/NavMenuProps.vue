<template>
  <el-form label-position="top" size="small">
    <!-- 布局设置 -->
    <el-divider content-position="left">布局设置</el-divider>
    
    <el-form-item label="每行显示">
      <el-radio-group v-model="localProps.columns" @change="handleLayoutChange">
        <el-radio-button :value="3">3个</el-radio-button>
        <el-radio-button :value="4">4个</el-radio-button>
        <el-radio-button :value="5">5个</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <el-form-item label="显示行数">
      <el-radio-group v-model="localProps.rows" @change="handleLayoutChange">
        <el-radio-button :value="1">1行</el-radio-button>
        <el-radio-button :value="2">2行</el-radio-button>
        <el-radio-button :value="3">3行</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <el-form-item label="间距">
      <el-slider v-model="localProps.gap" :min="0" :max="30" show-input />
    </el-form-item>
    
    <!-- 样式设置 -->
    <el-divider content-position="left">样式设置</el-divider>
    
    <el-form-item label="图标大小">
      <el-slider v-model="localProps.iconSize" :min="24" :max="60" show-input />
    </el-form-item>
    
    <el-form-item label="显示文字">
      <el-switch v-model="localProps.showText" />
    </el-form-item>
    
    <el-form-item v-if="localProps.showText" label="文字大小">
      <el-slider v-model="localProps.textSize" :min="10" :max="16" show-input />
    </el-form-item>
    
    <el-form-item v-if="localProps.showText" label="文字颜色">
      <el-color-picker v-model="localProps.textColor" />
    </el-form-item>
    
    <!-- 菜单项配置 -->
    <el-divider content-position="left">菜单项配置</el-divider>
    
    <div class="menu-items-config">
      <draggable 
        v-model="localProps.items" 
        item-key="index"
        handle=".drag-handle"
        animation="200"
      >
        <template #item="{ element, index }">
          <div class="menu-item-config">
            <div class="item-header">
              <el-icon class="drag-handle"><Rank /></el-icon>
              <span class="item-title">菜单 {{ index + 1 }}</span>
              <el-button 
                type="danger" 
                text 
                size="small"
                @click="removeItem(index)"
              >
                <el-icon><Delete /></el-icon>
              </el-button>
            </div>
            
            <div class="item-content">
              <el-form-item label="图标">
                <el-select 
                  v-model="element.icon" 
                  placeholder="选择图标"
                  style="width: 100%"
                >
                  <el-option 
                    v-for="icon in iconOptions" 
                    :key="icon.value" 
                    :label="icon.label" 
                    :value="icon.value"
                  >
                    <div class="icon-option">
                      <el-icon><component :is="icon.component" /></el-icon>
                      <span>{{ icon.label }}</span>
                    </div>
                  </el-option>
                </el-select>
              </el-form-item>
              
              <el-form-item label="图标颜色">
                <el-color-picker v-model="element.iconColor" />
              </el-form-item>
              
              <el-form-item label="文字">
                <el-input v-model="element.text" placeholder="请输入菜单文字" />
              </el-form-item>
              
              <el-form-item label="链接类型">
                <el-select 
                  v-model="element.link.type" 
                  placeholder="选择链接类型"
                  style="width: 100%"
                >
                  <el-option label="无链接" value="none" />
                  <el-option label="商品" value="product" />
                  <el-option label="分类" value="category" />
                  <el-option label="页面" value="page" />
                  <el-option label="直播间" value="live" />
                  <el-option label="外部链接" value="url" />
                </el-select>
              </el-form-item>
              
              <el-form-item v-if="element.link.type !== 'none'" label="链接值">
                <el-input 
                  v-model="element.link.value" 
                  :placeholder="getLinkPlaceholder(element.link.type)"
                />
              </el-form-item>
            </div>
          </div>
        </template>
      </draggable>
      
      <el-button 
        type="primary" 
        plain 
        style="width: 100%; margin-top: 12px"
        :disabled="localProps.items.length >= maxItems"
        @click="addItem"
      >
        <el-icon><Plus /></el-icon> 添加菜单项
      </el-button>
      
      <div v-if="localProps.items.length >= maxItems" class="max-tip">
        已达到最大数量 ({{ maxItems }} 个)
      </div>
    </div>
    
    <!-- 边距设置 -->
    <el-divider content-position="left">边距设置</el-divider>
    
    <el-form-item label="上边距">
      <el-slider v-model="localProps.marginTop" :min="0" :max="50" show-input />
    </el-form-item>
    
    <el-form-item label="下边距">
      <el-slider v-model="localProps.marginBottom" :min="0" :max="50" show-input />
    </el-form-item>
    
    <el-form-item label="左边距">
      <el-slider v-model="localProps.marginLeft" :min="0" :max="30" show-input />
    </el-form-item>
    
    <el-form-item label="右边距">
      <el-slider v-model="localProps.marginRight" :min="0" :max="30" show-input />
    </el-form-item>
    
    <el-form-item label="背景颜色">
      <el-color-picker v-model="localProps.backgroundColor" show-alpha />
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { computed, markRaw } from 'vue'
import { 
  Delete, 
  Plus, 
  Rank,
  Grid, 
  HomeFilled, 
  Goods, 
  ShoppingCart, 
  User, 
  Star, 
  Bell, 
  Setting,
  Search,
  Message,
  Phone,
  Location,
  Calendar,
  Document,
  Folder,
  Picture,
  VideoCamera,
  Headset,
  Trophy,
  Present,
  Ticket,
  Wallet,
  CreditCard,
  Shop
} from '@element-plus/icons-vue'
import draggable from 'vuedraggable'
import type { NavMenuProps, NavMenuItem, LinkType } from '../components/types'

const props = defineProps<{ modelValue: NavMenuProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: NavMenuProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

// 最大菜单项数量
const maxItems = computed(() => (localProps.value.columns || 4) * (localProps.value.rows || 1))

// 图标选项
const iconOptions = [
  { value: 'home', label: '首页', component: markRaw(HomeFilled) },
  { value: 'goods', label: '商品', component: markRaw(Goods) },
  { value: 'cart', label: '购物车', component: markRaw(ShoppingCart) },
  { value: 'user', label: '用户', component: markRaw(User) },
  { value: 'star', label: '收藏', component: markRaw(Star) },
  { value: 'bell', label: '通知', component: markRaw(Bell) },
  { value: 'setting', label: '设置', component: markRaw(Setting) },
  { value: 'search', label: '搜索', component: markRaw(Search) },
  { value: 'message', label: '消息', component: markRaw(Message) },
  { value: 'phone', label: '电话', component: markRaw(Phone) },
  { value: 'location', label: '位置', component: markRaw(Location) },
  { value: 'calendar', label: '日历', component: markRaw(Calendar) },
  { value: 'document', label: '文档', component: markRaw(Document) },
  { value: 'folder', label: '文件夹', component: markRaw(Folder) },
  { value: 'picture', label: '图片', component: markRaw(Picture) },
  { value: 'video', label: '视频', component: markRaw(VideoCamera) },
  { value: 'headset', label: '客服', component: markRaw(Headset) },
  { value: 'trophy', label: '奖杯', component: markRaw(Trophy) },
  { value: 'present', label: '礼物', component: markRaw(Present) },
  { value: 'ticket', label: '优惠券', component: markRaw(Ticket) },
  { value: 'wallet', label: '钱包', component: markRaw(Wallet) },
  { value: 'card', label: '银行卡', component: markRaw(CreditCard) },
  { value: 'shop', label: '店铺', component: markRaw(Shop) },
  { value: 'grid', label: '分类', component: markRaw(Grid) }
]

// 创建空菜单项
const createEmptyItem = (): NavMenuItem => ({
  icon: 'grid',
  text: '',
  link: { type: 'none', value: '' },
  iconColor: '#333333'
})

// 添加菜单项
const addItem = () => {
  if (localProps.value.items.length < maxItems.value) {
    localProps.value.items.push(createEmptyItem())
  }
}

// 删除菜单项
const removeItem = (index: number) => {
  localProps.value.items.splice(index, 1)
}

// 布局变化时调整菜单项数量
const handleLayoutChange = () => {
  // 如果当前项数超过最大值，截断
  if (localProps.value.items.length > maxItems.value) {
    localProps.value.items = localProps.value.items.slice(0, maxItems.value)
  }
}

// 获取链接占位符
const getLinkPlaceholder = (type: LinkType): string => {
  const placeholders: Record<LinkType, string> = {
    'none': '',
    'product': '请输入商品ID',
    'category': '请输入分类ID',
    'page': '请输入页面路径',
    'live': '请输入直播间ID',
    'url': '请输入外部链接URL'
  }
  return placeholders[type] || ''
}
</script>

<style scoped lang="scss">
.menu-items-config {
  .menu-item-config {
    background: #f5f7fa;
    border-radius: 8px;
    margin-bottom: 12px;
    overflow: hidden;
    
    .item-header {
      display: flex;
      align-items: center;
      padding: 8px 12px;
      background: #e9ecef;
      
      .drag-handle {
        cursor: move;
        margin-right: 8px;
        color: #999;
      }
      
      .item-title {
        flex: 1;
        font-size: 13px;
        font-weight: 500;
        color: #333;
      }
    }
    
    .item-content {
      padding: 12px;
    }
  }
}

.icon-option {
  display: flex;
  align-items: center;
  gap: 8px;
}

.max-tip {
  text-align: center;
  font-size: 12px;
  color: #999;
  margin-top: 8px;
}
</style>
