<template>
  <div class="groupbuy-preview" :style="containerStyle">
    <!-- 标题区域 -->
    <div v-if="props.showTitle" class="groupbuy-header">
      <span class="title-text">{{ props.title }}</span>
      <span class="header-more">更多 ></span>
    </div>
    
    <!-- 商品列表 -->
    <div v-if="products.length > 0" :class="['groupbuy-list', `layout-${props.layout}`]">
      <!-- 横向滚动布局 -->
      <template v-if="props.layout === 'scroll'">
        <div class="scroll-container">
          <div 
            v-for="product in products" 
            :key="product.id" 
            class="groupbuy-item"
          >
            <div class="product-image">
              <img :src="product.image" alt="" />
              <div class="group-tag" :style="{ backgroundColor: props.themeColor }">
                {{ product.groupSize }}人团
              </div>
            </div>
            <div class="product-info">
              <div class="product-name">{{ product.name }}</div>
              <div class="product-price">
                <span class="price-current" :style="{ color: props.themeColor }">
                  ¥{{ product.groupPrice }}
                </span>
                <span class="price-original">¥{{ product.originalPrice }}</span>
              </div>
              <div v-if="props.showParticipants" class="participants">
                <div class="avatars">
                  <img 
                    v-for="(avatar, idx) in product.avatars" 
                    :key="idx" 
                    :src="avatar" 
                    class="avatar"
                  />
                </div>
                <span class="count">{{ product.participants }}人已参团</span>
              </div>
            </div>
          </div>
        </div>
      </template>
      
      <!-- 列表布局 -->
      <template v-else-if="props.layout === 'list'">
        <div 
          v-for="product in products" 
          :key="product.id" 
          class="groupbuy-item list-item"
        >
          <div class="product-image">
            <img :src="product.image" alt="" />
            <div class="group-tag" :style="{ backgroundColor: props.themeColor }">
              {{ product.groupSize }}人团
            </div>
          </div>
          <div class="product-info">
            <div class="product-name">{{ product.name }}</div>
            <div class="product-price">
              <span class="price-current" :style="{ color: props.themeColor }">
                ¥{{ product.groupPrice }}
              </span>
              <span class="price-original">¥{{ product.originalPrice }}</span>
            </div>
            <div v-if="props.showParticipants" class="participants">
              <div class="avatars">
                <img 
                  v-for="(avatar, idx) in product.avatars" 
                  :key="idx" 
                  :src="avatar" 
                  class="avatar"
                />
              </div>
              <span class="count">{{ product.participants }}人已参团</span>
            </div>
          </div>
          <button class="group-btn" :style="{ backgroundColor: props.themeColor }">
            {{ props.buttonText }}
          </button>
        </div>
      </template>
      
      <!-- 网格布局 -->
      <template v-else-if="props.layout === 'grid'">
        <div 
          v-for="product in products" 
          :key="product.id" 
          class="groupbuy-item grid-item"
        >
          <div class="product-image">
            <img :src="product.image" alt="" />
            <div class="group-tag" :style="{ backgroundColor: props.themeColor }">
              {{ product.groupSize }}人团
            </div>
          </div>
          <div class="product-info">
            <div class="product-name">{{ product.name }}</div>
            <div class="product-price">
              <span class="price-current" :style="{ color: props.themeColor }">
                ¥{{ product.groupPrice }}
              </span>
              <span class="price-original">¥{{ product.originalPrice }}</span>
            </div>
            <div v-if="props.showParticipants" class="participants">
              <span class="count">{{ product.participants }}人已参团</span>
            </div>
            <button class="group-btn" :style="{ backgroundColor: props.themeColor }">
              {{ props.buttonText }}
            </button>
          </div>
        </div>
      </template>
    </div>
    
    <!-- 空状态 -->
    <div v-else class="empty-groupbuy">
      <el-icon :size="32"><UserFilled /></el-icon>
      <span>暂无拼团活动</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { UserFilled } from '@element-plus/icons-vue'
import type { GroupBuyProps } from '../components/types'

const props = defineProps<{ props: GroupBuyProps }>()

// 容器样式
const containerStyle = computed(() => ({
  marginTop: `${props.props.marginTop || 0}px`,
  marginBottom: `${props.props.marginBottom || 0}px`,
  marginLeft: `${props.props.marginLeft || 0}px`,
  marginRight: `${props.props.marginRight || 0}px`,
  backgroundColor: props.props.backgroundColor || '#fff',
  backgroundImage: props.props.backgroundImage ? `url(${props.props.backgroundImage})` : 'none'
}))

// 模拟商品数据
const products = computed(() => {
  const limit = props.props.limit || 5
  return Array.from({ length: Math.min(limit, 4) }, (_, i) => ({
    id: i + 1,
    name: `拼团商品${i + 1}`,
    image: `https://via.placeholder.com/200x200?text=Group${i + 1}`,
    groupPrice: [29.9, 49.9, 79.9, 99.9][i % 4],
    originalPrice: [59.9, 99.9, 159.9, 199.9][i % 4],
    groupSize: [2, 3, 5, 10][i % 4],
    participants: [128, 256, 512, 1024][i % 4],
    avatars: [
      'https://via.placeholder.com/32x32?text=1',
      'https://via.placeholder.com/32x32?text=2',
      'https://via.placeholder.com/32x32?text=3'
    ]
  }))
})
</script>

<style scoped lang="scss">
.groupbuy-preview {
  padding: 12px;
  background: #fff;
}

.groupbuy-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  
  .title-text {
    font-size: 16px;
    font-weight: 600;
    color: #333;
  }
  
  .header-more {
    font-size: 12px;
    color: #999;
  }
}

.groupbuy-list {
  &.layout-scroll {
    .scroll-container {
      display: flex;
      gap: 10px;
      overflow-x: auto;
      padding-bottom: 4px;
      
      &::-webkit-scrollbar {
        height: 4px;
      }
      
      &::-webkit-scrollbar-thumb {
        background: #ddd;
        border-radius: 2px;
      }
    }
    
    .groupbuy-item {
      flex-shrink: 0;
      width: 140px;
    }
  }
  
  &.layout-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  
  &.layout-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }
}

.groupbuy-item {
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  
  &.list-item {
    display: flex;
    align-items: center;
    padding: 10px;
    border: 1px solid #f0f0f0;
    
    .product-image {
      width: 80px;
      height: 80px;
      flex-shrink: 0;
    }
    
    .product-info {
      flex: 1;
      padding: 0 12px;
    }
    
    .group-btn {
      flex-shrink: 0;
    }
  }
  
  &.grid-item {
    border: 1px solid #f0f0f0;
    
    .product-image {
      width: 100%;
      aspect-ratio: 1;
    }
    
    .product-info {
      padding: 8px;
    }
    
    .group-btn {
      width: 100%;
      margin-top: 8px;
    }
  }
}

.product-image {
  position: relative;
  
  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  
  .group-tag {
    position: absolute;
    top: 0;
    left: 0;
    padding: 2px 8px;
    font-size: 10px;
    color: #fff;
    border-radius: 0 0 8px 0;
  }
}

.product-info {
  .product-name {
    font-size: 13px;
    color: #333;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    margin-bottom: 4px;
  }
}

.product-price {
  display: flex;
  align-items: baseline;
  gap: 6px;
  margin-bottom: 6px;
  
  .price-current {
    font-size: 16px;
    font-weight: 600;
  }
  
  .price-original {
    font-size: 12px;
    color: #999;
    text-decoration: line-through;
  }
}

.participants {
  display: flex;
  align-items: center;
  gap: 6px;
  
  .avatars {
    display: flex;
    
    .avatar {
      width: 20px;
      height: 20px;
      border-radius: 50%;
      border: 1px solid #fff;
      margin-left: -6px;
      
      &:first-child {
        margin-left: 0;
      }
    }
  }
  
  .count {
    font-size: 11px;
    color: #999;
  }
}

.group-btn {
  padding: 6px 16px;
  border: none;
  border-radius: 14px;
  font-size: 12px;
  color: #fff;
  cursor: pointer;
  
  &:hover {
    opacity: 0.9;
  }
}

.empty-groupbuy {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 0;
  color: #999;
  gap: 8px;
}
</style>
