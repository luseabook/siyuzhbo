<template>
  <div class="nav-menu-preview" :style="containerStyle">
    <div 
      class="menu-grid" 
      :style="gridStyle"
    >
      <div 
        v-for="(item, index) in displayItems" 
        :key="index" 
        class="menu-item"
      >
        <div 
          class="menu-icon" 
          :style="iconStyle(item)"
        >
          <el-icon v-if="item.icon" :size="props.props.iconSize || 40">
            <component :is="getIconComponent(item.icon)" />
          </el-icon>
          <el-icon v-else :size="props.props.iconSize || 40">
            <Grid />
          </el-icon>
        </div>
        <span 
          v-if="props.props.showText" 
          class="menu-text"
          :style="textStyle"
        >
          {{ item.text || `菜单${index + 1}` }}
        </span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, markRaw } from 'vue'
import { 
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
import type { NavMenuProps, NavMenuItem } from '../components/types'

const props = defineProps<{ props: NavMenuProps }>()

// 图标映射
const iconMap: Record<string, any> = {
  'grid': markRaw(Grid),
  'home': markRaw(HomeFilled),
  'goods': markRaw(Goods),
  'cart': markRaw(ShoppingCart),
  'user': markRaw(User),
  'star': markRaw(Star),
  'bell': markRaw(Bell),
  'setting': markRaw(Setting),
  'search': markRaw(Search),
  'message': markRaw(Message),
  'phone': markRaw(Phone),
  'location': markRaw(Location),
  'calendar': markRaw(Calendar),
  'document': markRaw(Document),
  'folder': markRaw(Folder),
  'picture': markRaw(Picture),
  'video': markRaw(VideoCamera),
  'headset': markRaw(Headset),
  'trophy': markRaw(Trophy),
  'present': markRaw(Present),
  'ticket': markRaw(Ticket),
  'wallet': markRaw(Wallet),
  'card': markRaw(CreditCard),
  'shop': markRaw(Shop)
}

// 获取图标组件
const getIconComponent = (iconName: string) => {
  return iconMap[iconName.toLowerCase()] || Grid
}

// 容器样式
const containerStyle = computed(() => ({
  marginTop: `${props.props.marginTop || 0}px`,
  marginBottom: `${props.props.marginBottom || 0}px`,
  marginLeft: `${props.props.marginLeft || 0}px`,
  marginRight: `${props.props.marginRight || 0}px`,
  backgroundColor: props.props.backgroundColor || '#ffffff',
  backgroundImage: props.props.backgroundImage ? `url(${props.props.backgroundImage})` : 'none'
}))

// 网格样式
const gridStyle = computed(() => ({
  gridTemplateColumns: `repeat(${props.props.columns || 4}, 1fr)`,
  gap: `${props.props.gap || 10}px`
}))

// 图标样式
const iconStyle = (item: NavMenuItem) => ({
  color: item.iconColor || '#333333'
})

// 文字样式
const textStyle = computed(() => ({
  fontSize: `${props.props.textSize || 12}px`,
  color: props.props.textColor || '#333333'
}))

// 显示的菜单项
const displayItems = computed(() => {
  const items = props.props.items || []
  const totalCount = (props.props.columns || 4) * (props.props.rows || 1)
  
  // 如果没有配置项，显示占位
  if (items.length === 0) {
    return Array(totalCount).fill({
      icon: '',
      text: '',
      link: { type: 'none', value: '' }
    })
  }
  
  return items.slice(0, totalCount)
})
</script>

<style scoped lang="scss">
.nav-menu-preview {
  padding: 15px 10px;
}

.menu-grid {
  display: grid;
}

.menu-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  transition: transform 0.2s;
  
  &:hover {
    transform: scale(1.05);
  }
}

.menu-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f5f5;
  border-radius: 50%;
}

.menu-text {
  text-align: center;
  line-height: 1.2;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
