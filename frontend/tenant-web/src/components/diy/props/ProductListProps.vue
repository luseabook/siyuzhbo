<template>
  <el-form label-position="top" size="small">
    <!-- 标题设置 -->
    <div class="props-section">
      <div class="section-label">标题设置</div>
      <el-form-item label="显示标题">
        <el-switch v-model="localProps.showTitle" />
      </el-form-item>
      <el-form-item v-if="localProps.showTitle" label="标题文字">
        <el-input v-model="localProps.title" placeholder="请输入标题" maxlength="20" show-word-limit />
      </el-form-item>
    </div>

    <!-- 布局设置 -->
    <div class="props-section">
      <div class="section-label">布局设置</div>
      <el-form-item label="列表布局">
        <el-radio-group v-model="localProps.layout">
          <el-radio-button value="one">一行一个</el-radio-button>
          <el-radio-button value="two">一行两个</el-radio-button>
          <el-radio-button value="three">一行三个</el-radio-button>
          <el-radio-button value="list">列表</el-radio-button>
        </el-radio-group>
      </el-form-item>
    </div>

    <!-- 数据来源 -->
    <div class="props-section">
      <div class="section-label">数据来源</div>
      <el-form-item label="商品来源">
        <el-radio-group v-model="localProps.source">
          <el-radio value="manual">手动选择</el-radio>
          <el-radio value="category">按分类</el-radio>
          <el-radio value="new">新品</el-radio>
          <el-radio value="hot">热销</el-radio>
          <el-radio value="recommend">推荐</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item v-if="localProps.source !== 'manual'" label="显示数量">
        <el-input-number v-model="localProps.limit" :min="1" :max="50" />
      </el-form-item>
      <el-form-item v-if="localProps.source === 'category'" label="分类ID">
        <el-input-number v-model="localProps.categoryId" :min="0" placeholder="请输入分类ID" />
      </el-form-item>
    </div>

    <!-- 卡片样式 -->
    <div class="props-section">
      <div class="section-label">卡片样式</div>
      <el-form-item label="卡片风格">
        <el-radio-group v-model="localProps.cardStyle">
          <el-radio-button value="shadow">阴影</el-radio-button>
          <el-radio-button value="border">边框</el-radio-button>
          <el-radio-button value="none">无边框</el-radio-button>
        </el-radio-group>
      </el-form-item>
      <el-form-item label="卡片圆角">
        <el-slider v-model="localProps.borderRadius" :min="0" :max="20" show-input />
      </el-form-item>
    </div>

    <!-- 显示设置 -->
    <div class="props-section">
      <div class="section-label">显示设置</div>
      <el-row :gutter="12">
        <el-col :span="12">
          <el-form-item label="显示价格">
            <el-switch v-model="localProps.showPrice" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="显示原价">
            <el-switch v-model="localProps.showOriginalPrice" />
          </el-form-item>
        </el-col>
      </el-row>
      <el-row :gutter="12">
        <el-col :span="12">
          <el-form-item label="显示销量">
            <el-switch v-model="localProps.showSales" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="显示购物车">
            <el-switch v-model="localProps.showCart" />
          </el-form-item>
        </el-col>
      </el-row>
    </div>

    <!-- 颜色设置 -->
    <div class="props-section">
      <div class="section-label">颜色设置</div>
      <el-form-item label="价格颜色">
        <div class="color-picker-row">
          <el-color-picker v-model="localProps.priceColor" />
          <el-input 
            v-model="localProps.priceColor" 
            placeholder="#e93323" 
            style="flex: 1; margin-left: 8px"
          />
        </div>
      </el-form-item>
      <el-form-item v-if="localProps.showCart" label="按钮颜色">
        <div class="color-picker-row">
          <el-color-picker v-model="localProps.buttonColor" />
          <el-input 
            v-model="localProps.buttonColor" 
            placeholder="#e93323" 
            style="flex: 1; margin-left: 8px"
          />
        </div>
      </el-form-item>
    </div>

    <!-- 预览效果 -->
    <div class="props-section">
      <div class="section-label">预览效果</div>
      <div class="card-preview" :class="[`layout-${localProps.layout}`, `style-${localProps.cardStyle}`]">
        <div 
          class="preview-card" 
          :style="{ 
            borderRadius: `${localProps.borderRadius}px`,
            '--price-color': localProps.priceColor,
            '--button-color': localProps.buttonColor
          }"
        >
          <div class="card-image"></div>
          <div class="card-info">
            <div class="card-name">商品名称示例</div>
            <div v-if="localProps.showPrice" class="card-price">
              <span class="current">¥99.00</span>
              <span v-if="localProps.showOriginalPrice" class="original">¥199.00</span>
            </div>
            <div v-if="localProps.showSales" class="card-sales">已售 999</div>
          </div>
          <div v-if="localProps.showCart" class="card-cart">
            <el-icon><ShoppingCart /></el-icon>
          </div>
        </div>
      </div>
    </div>
  </el-form>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ShoppingCart } from '@element-plus/icons-vue'
import type { ProductListProps } from '../components/types'

const props = defineProps<{ modelValue: ProductListProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: ProductListProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})
</script>

<style scoped lang="scss">
.props-section {
  margin-bottom: 16px;
  
  .section-label {
    font-size: 13px;
    font-weight: 500;
    color: #666;
    margin-bottom: 12px;
    padding-bottom: 8px;
    border-bottom: 1px dashed #e8e8e8;
  }
}

.color-picker-row {
  display: flex;
  align-items: center;
}

.card-preview {
  padding: 12px;
  background: #f5f5f5;
  border-radius: 8px;
  
  .preview-card {
    background: #fff;
    overflow: hidden;
    position: relative;
    
    .card-image {
      width: 100%;
      padding-top: 100%;
      background: linear-gradient(135deg, #f0f0f0 0%, #e0e0e0 100%);
    }
    
    .card-info {
      padding: 8px;
      
      .card-name {
        font-size: 12px;
        color: #333;
        margin-bottom: 4px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
      
      .card-price {
        .current {
          font-size: 14px;
          font-weight: 600;
          color: var(--price-color, #e93323);
        }
        
        .original {
          font-size: 10px;
          color: #999;
          text-decoration: line-through;
          margin-left: 4px;
        }
      }
      
      .card-sales {
        font-size: 10px;
        color: #999;
        margin-top: 2px;
      }
    }
    
    .card-cart {
      position: absolute;
      right: 8px;
      bottom: 8px;
      width: 24px;
      height: 24px;
      border-radius: 50%;
      background: var(--button-color, #e93323);
      color: #fff;
      display: flex;
      align-items: center;
      justify-content: center;
      font-size: 12px;
    }
  }
  
  &.style-shadow .preview-card {
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  }
  
  &.style-border .preview-card {
    border: 1px solid #e8e8e8;
  }
  
  &.layout-one .preview-card {
    display: flex;
    
    .card-image {
      width: 100px;
      padding-top: 100px;
      flex-shrink: 0;
    }
    
    .card-info {
      flex: 1;
    }
  }
  
  &.layout-list .preview-card {
    display: flex;
    
    .card-image {
      width: 80px;
      padding-top: 80px;
      flex-shrink: 0;
    }
    
    .card-info {
      flex: 1;
    }
  }
}
</style>
