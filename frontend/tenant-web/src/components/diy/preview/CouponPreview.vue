<template>
  <div class="coupon-preview" :style="containerStyle">
    <!-- 标题 -->
    <div v-if="props.showTitle" class="coupon-title">
      <span class="title-text">{{ props.title }}</span>
      <span class="title-more">更多 ></span>
    </div>
    
    <!-- 优惠券列表 -->
    <div v-if="coupons.length > 0" :class="['coupon-list', `layout-${props.layout}`]">
      <!-- 横向滚动布局 -->
      <template v-if="props.layout === 'scroll'">
        <div class="scroll-container">
          <div 
            v-for="coupon in coupons" 
            :key="coupon.id" 
            :class="['coupon-item', `style-${props.style}`]"
            :style="{ '--theme-color': props.themeColor }"
          >
            <div class="coupon-left">
              <div class="coupon-value">
                <span class="currency">¥</span>
                <span class="amount">{{ coupon.value }}</span>
              </div>
              <div class="coupon-condition">满{{ coupon.minAmount }}可用</div>
            </div>
            <div class="coupon-right">
              <div class="coupon-name">{{ coupon.name }}</div>
              <div class="coupon-expire">{{ coupon.expireText }}</div>
              <button class="coupon-btn" :style="{ backgroundColor: props.themeColor }">
                {{ props.buttonText }}
              </button>
            </div>
          </div>
        </div>
      </template>
      
      <!-- 列表布局 -->
      <template v-else-if="props.layout === 'list'">
        <div 
          v-for="coupon in coupons" 
          :key="coupon.id" 
          :class="['coupon-item', 'list-item', `style-${props.style}`]"
          :style="{ '--theme-color': props.themeColor }"
        >
          <div class="coupon-left">
            <div class="coupon-value">
              <span class="currency">¥</span>
              <span class="amount">{{ coupon.value }}</span>
            </div>
            <div class="coupon-condition">满{{ coupon.minAmount }}可用</div>
          </div>
          <div class="coupon-right">
            <div class="coupon-name">{{ coupon.name }}</div>
            <div class="coupon-expire">{{ coupon.expireText }}</div>
          </div>
          <button class="coupon-btn" :style="{ backgroundColor: props.themeColor }">
            {{ props.buttonText }}
          </button>
        </div>
      </template>
      
      <!-- 网格布局 -->
      <template v-else-if="props.layout === 'grid'">
        <div 
          v-for="coupon in coupons" 
          :key="coupon.id" 
          :class="['coupon-item', 'grid-item', `style-${props.style}`]"
          :style="{ '--theme-color': props.themeColor }"
        >
          <div class="coupon-value">
            <span class="currency">¥</span>
            <span class="amount">{{ coupon.value }}</span>
          </div>
          <div class="coupon-name">{{ coupon.name }}</div>
          <div class="coupon-condition">满{{ coupon.minAmount }}可用</div>
          <button class="coupon-btn" :style="{ backgroundColor: props.themeColor }">
            {{ props.buttonText }}
          </button>
        </div>
      </template>
    </div>
    
    <!-- 空状态 -->
    <div v-else class="empty-coupon">
      <el-icon :size="32"><Ticket /></el-icon>
      <span>暂无优惠券</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Ticket } from '@element-plus/icons-vue'
import type { CouponProps } from '../components/types'

const props = defineProps<{ props: CouponProps }>()

// 容器样式
const containerStyle = computed(() => ({
  marginTop: `${props.props.marginTop || 0}px`,
  marginBottom: `${props.props.marginBottom || 0}px`,
  marginLeft: `${props.props.marginLeft || 0}px`,
  marginRight: `${props.props.marginRight || 0}px`,
  backgroundColor: props.props.backgroundColor || '#fff',
  backgroundImage: props.props.backgroundImage ? `url(${props.props.backgroundImage})` : 'none'
}))

// 模拟优惠券数据
const coupons = computed(() => {
  const limit = props.props.limit || 5
  // 预览模式下显示模拟数据
  return Array.from({ length: Math.min(limit, 3) }, (_, i) => ({
    id: i + 1,
    name: `优惠券${i + 1}`,
    value: [10, 20, 50][i % 3],
    minAmount: [100, 200, 300][i % 3],
    expireText: '有效期至2025-12-31'
  }))
})
</script>

<style scoped lang="scss">
.coupon-preview {
  padding: 12px;
  background: #fff;
}

.coupon-title {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  
  .title-text {
    font-size: 16px;
    font-weight: 600;
    color: #333;
  }
  
  .title-more {
    font-size: 12px;
    color: #999;
  }
}

.coupon-list {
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
    
    .coupon-item {
      flex-shrink: 0;
      width: 200px;
    }
  }
  
  &.layout-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  
  &.layout-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }
}

.coupon-item {
  display: flex;
  border-radius: 8px;
  overflow: hidden;
  
  &.style-ticket {
    background: linear-gradient(135deg, var(--theme-color, #e93323) 0%, #ff6b5b 100%);
    
    .coupon-left {
      background: rgba(255, 255, 255, 0.15);
      border-right: 1px dashed rgba(255, 255, 255, 0.3);
    }
    
    .coupon-value, .coupon-condition, .coupon-name, .coupon-expire {
      color: #fff;
    }
    
    .coupon-btn {
      background: #fff !important;
      color: var(--theme-color, #e93323);
    }
  }
  
  &.style-card {
    background: #fff;
    border: 1px solid #eee;
    
    .coupon-left {
      background: var(--theme-color, #e93323);
      
      .coupon-value, .coupon-condition {
        color: #fff;
      }
    }
    
    .coupon-right {
      .coupon-name {
        color: #333;
      }
      .coupon-expire {
        color: #999;
      }
    }
  }
  
  &.list-item {
    align-items: center;
    padding: 12px;
    
    .coupon-right {
      flex: 1;
      padding: 0 12px;
    }
    
    .coupon-btn {
      flex-shrink: 0;
    }
  }
  
  &.grid-item {
    flex-direction: column;
    align-items: center;
    padding: 16px 12px;
    text-align: center;
    
    .coupon-value {
      margin-bottom: 4px;
    }
    
    .coupon-name {
      font-size: 13px;
      margin-bottom: 4px;
    }
    
    .coupon-condition {
      font-size: 11px;
      margin-bottom: 8px;
    }
  }
}

.coupon-left {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 12px 16px;
  min-width: 80px;
}

.coupon-value {
  display: flex;
  align-items: baseline;
  
  .currency {
    font-size: 14px;
    font-weight: 500;
  }
  
  .amount {
    font-size: 28px;
    font-weight: 700;
    line-height: 1;
  }
}

.coupon-condition {
  font-size: 11px;
  margin-top: 4px;
  opacity: 0.9;
}

.coupon-right {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 12px;
  flex: 1;
}

.coupon-name {
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.coupon-expire {
  font-size: 11px;
  margin-bottom: 8px;
}

.coupon-btn {
  padding: 6px 12px;
  border: none;
  border-radius: 14px;
  font-size: 12px;
  color: #fff;
  cursor: pointer;
  white-space: nowrap;
  
  &:hover {
    opacity: 0.9;
  }
}

.empty-coupon {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 0;
  color: #999;
  gap: 8px;
}
</style>
