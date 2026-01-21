<template>
  <div class="seckill-preview" :style="containerStyle">
    <!-- 标题区域 -->
    <div v-if="props.showTitle" class="seckill-header">
      <div class="header-left">
        <span class="title-text">{{ props.title }}</span>
        <!-- 倒计时 -->
        <div v-if="props.showCountdown" class="countdown" :style="countdownStyle">
          <span class="countdown-label">距结束</span>
          <span class="countdown-item">{{ countdown.hours }}</span>
          <span class="countdown-sep">:</span>
          <span class="countdown-item">{{ countdown.minutes }}</span>
          <span class="countdown-sep">:</span>
          <span class="countdown-item">{{ countdown.seconds }}</span>
        </div>
      </div>
      <span class="header-more">更多 ></span>
    </div>
    
    <!-- 商品列表 -->
    <div v-if="products.length > 0" :class="['seckill-list', `layout-${props.layout}`]">
      <!-- 横向滚动布局 -->
      <template v-if="props.layout === 'scroll'">
        <div class="scroll-container">
          <div 
            v-for="product in products" 
            :key="product.id" 
            class="seckill-item"
          >
            <div class="product-image">
              <img :src="product.image" alt="" />
              <div class="seckill-tag" :style="{ backgroundColor: props.themeColor }">秒杀</div>
            </div>
            <div class="product-info">
              <div class="product-name">{{ product.name }}</div>
              <div class="product-price">
                <span class="price-current" :style="{ color: props.themeColor }">
                  ¥{{ product.seckillPrice }}
                </span>
                <span class="price-original">¥{{ product.originalPrice }}</span>
              </div>
              <div class="product-progress">
                <div class="progress-bar">
                  <div 
                    class="progress-fill" 
                    :style="{ width: product.progress + '%', backgroundColor: props.themeColor }"
                  ></div>
                </div>
                <span class="progress-text">已抢{{ product.progress }}%</span>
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
          class="seckill-item list-item"
        >
          <div class="product-image">
            <img :src="product.image" alt="" />
            <div class="seckill-tag" :style="{ backgroundColor: props.themeColor }">秒杀</div>
          </div>
          <div class="product-info">
            <div class="product-name">{{ product.name }}</div>
            <div class="product-price">
              <span class="price-current" :style="{ color: props.themeColor }">
                ¥{{ product.seckillPrice }}
              </span>
              <span class="price-original">¥{{ product.originalPrice }}</span>
            </div>
            <div class="product-progress">
              <div class="progress-bar">
                <div 
                  class="progress-fill" 
                  :style="{ width: product.progress + '%', backgroundColor: props.themeColor }"
                ></div>
              </div>
              <span class="progress-text">已抢{{ product.progress }}%</span>
            </div>
          </div>
          <button class="buy-btn" :style="{ backgroundColor: props.themeColor }">
            马上抢
          </button>
        </div>
      </template>
      
      <!-- 网格布局 -->
      <template v-else-if="props.layout === 'grid'">
        <div 
          v-for="product in products" 
          :key="product.id" 
          class="seckill-item grid-item"
        >
          <div class="product-image">
            <img :src="product.image" alt="" />
            <div class="seckill-tag" :style="{ backgroundColor: props.themeColor }">秒杀</div>
          </div>
          <div class="product-info">
            <div class="product-name">{{ product.name }}</div>
            <div class="product-price">
              <span class="price-current" :style="{ color: props.themeColor }">
                ¥{{ product.seckillPrice }}
              </span>
              <span class="price-original">¥{{ product.originalPrice }}</span>
            </div>
            <button class="buy-btn" :style="{ backgroundColor: props.themeColor }">
              马上抢
            </button>
          </div>
        </div>
      </template>
    </div>
    
    <!-- 空状态 -->
    <div v-else class="empty-seckill">
      <el-icon :size="32"><Timer /></el-icon>
      <span>暂无秒杀活动</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { Timer } from '@element-plus/icons-vue'
import type { SeckillProps } from '../components/types'

const props = defineProps<{ props: SeckillProps }>()

// 容器样式
const containerStyle = computed(() => ({
  marginTop: `${props.props.marginTop || 0}px`,
  marginBottom: `${props.props.marginBottom || 0}px`,
  marginLeft: `${props.props.marginLeft || 0}px`,
  marginRight: `${props.props.marginRight || 0}px`,
  backgroundColor: props.props.backgroundColor || '#fff',
  backgroundImage: props.props.backgroundImage ? `url(${props.props.backgroundImage})` : 'none'
}))

// 倒计时样式
const countdownStyle = computed(() => ({
  '--countdown-bg': props.props.countdownBgColor || '#333',
  '--countdown-text': props.props.countdownTextColor || '#fff'
}))

// 倒计时
const countdown = ref({ hours: '02', minutes: '30', seconds: '45' })
let timer: ReturnType<typeof setInterval> | null = null

onMounted(() => {
  // 模拟倒计时
  let totalSeconds = 2 * 3600 + 30 * 60 + 45
  timer = setInterval(() => {
    if (totalSeconds > 0) {
      totalSeconds--
      const hours = Math.floor(totalSeconds / 3600)
      const minutes = Math.floor((totalSeconds % 3600) / 60)
      const seconds = totalSeconds % 60
      countdown.value = {
        hours: hours.toString().padStart(2, '0'),
        minutes: minutes.toString().padStart(2, '0'),
        seconds: seconds.toString().padStart(2, '0')
      }
    }
  }, 1000)
})

onUnmounted(() => {
  if (timer) {
    clearInterval(timer)
  }
})

// 模拟商品数据
const products = computed(() => {
  const limit = props.props.limit || 5
  return Array.from({ length: Math.min(limit, 4) }, (_, i) => ({
    id: i + 1,
    name: `秒杀商品${i + 1}`,
    image: `https://via.placeholder.com/200x200?text=Product${i + 1}`,
    seckillPrice: [9.9, 19.9, 29.9, 39.9][i % 4],
    originalPrice: [99, 199, 299, 399][i % 4],
    progress: [80, 65, 45, 30][i % 4]
  }))
})
</script>

<style scoped lang="scss">
.seckill-preview {
  padding: 12px;
  background: #fff;
}

.seckill-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  
  .header-left {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  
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

.countdown {
  display: flex;
  align-items: center;
  gap: 4px;
  
  .countdown-label {
    font-size: 12px;
    color: #666;
    margin-right: 4px;
  }
  
  .countdown-item {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 22px;
    height: 22px;
    padding: 0 4px;
    background: var(--countdown-bg, #333);
    color: var(--countdown-text, #fff);
    font-size: 12px;
    font-weight: 600;
    border-radius: 4px;
  }
  
  .countdown-sep {
    font-size: 12px;
    font-weight: 600;
    color: #333;
  }
}

.seckill-list {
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
    
    .seckill-item {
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

.seckill-item {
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
    
    .buy-btn {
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
    
    .buy-btn {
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
  
  .seckill-tag {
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

.product-progress {
  display: flex;
  align-items: center;
  gap: 8px;
  
  .progress-bar {
    flex: 1;
    height: 6px;
    background: #f0f0f0;
    border-radius: 3px;
    overflow: hidden;
    
    .progress-fill {
      height: 100%;
      border-radius: 3px;
      transition: width 0.3s;
    }
  }
  
  .progress-text {
    font-size: 11px;
    color: #999;
    white-space: nowrap;
  }
}

.buy-btn {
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

.empty-seckill {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 0;
  color: #999;
  gap: 8px;
}
</style>
