<template>
  <el-form label-position="top" size="small">
    <!-- 布局设置 -->
    <el-divider content-position="left">布局设置</el-divider>
    
    <el-form-item label="布局类型">
      <el-select v-model="localProps.layout" style="width: 100%" @change="handleLayoutChange">
        <el-option label="一行两个" value="row2" />
        <el-option label="一行三个" value="row3" />
        <el-option label="一行四个" value="row4" />
        <el-option label="左一右二" value="left1right2" />
        <el-option label="上一下二" value="top1bottom2" />
        <el-option label="左二右一" value="left2right1" />
        <el-option label="自定义" value="custom" />
      </el-select>
    </el-form-item>
    
    <!-- 自定义布局设置 -->
    <template v-if="localProps.layout === 'custom'">
      <el-form-item label="行数">
        <el-input-number 
          v-model="localProps.customRows" 
          :min="1" 
          :max="4" 
          @change="handleCustomLayoutChange"
        />
      </el-form-item>
      
      <el-form-item label="列数">
        <el-input-number 
          v-model="localProps.customCols" 
          :min="1" 
          :max="4"
          @change="handleCustomLayoutChange"
        />
      </el-form-item>
    </template>
    
    <el-form-item label="间距">
      <el-slider v-model="localProps.gap" :min="0" :max="20" show-input />
    </el-form-item>
    
    <el-form-item label="圆角">
      <el-slider v-model="localProps.borderRadius" :min="0" :max="20" show-input />
    </el-form-item>
    
    <!-- 格子配置 -->
    <el-divider content-position="left">格子配置</el-divider>
    
    <div class="cube-items-config">
      <div 
        v-for="(item, index) in localProps.items" 
        :key="index" 
        class="cube-item-config"
      >
        <div class="item-header">
          <span class="item-title">格子 {{ index + 1 }}</span>
        </div>
        
        <div class="item-content">
          <!-- 图片预览/上传 -->
          <div class="image-upload-area">
            <div v-if="item.image" class="image-preview">
              <img :src="item.image" alt="格子图片" />
              <div class="image-actions">
                <el-button 
                  type="danger" 
                  size="small" 
                  circle
                  @click="item.image = ''"
                >
                  <el-icon><Delete /></el-icon>
                </el-button>
              </div>
            </div>
            <el-input 
              v-model="item.image" 
              placeholder="请输入图片URL"
              size="small"
            />
          </div>
          
          <!-- 链接配置 -->
          <div class="link-config">
            <el-select 
              v-model="item.link.type" 
              placeholder="链接类型" 
              size="small"
              style="width: 100%; margin-top: 8px"
            >
              <el-option label="无链接" value="none" />
              <el-option label="商品" value="product" />
              <el-option label="分类" value="category" />
              <el-option label="页面" value="page" />
              <el-option label="直播间" value="live" />
              <el-option label="外部链接" value="url" />
            </el-select>
            
            <el-input
              v-if="item.link.type !== 'none'"
              v-model="item.link.value"
              :placeholder="getLinkPlaceholder(item.link.type)"
              size="small"
              style="margin-top: 8px"
            />
          </div>
        </div>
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
import { computed, watch } from 'vue'
import { Delete } from '@element-plus/icons-vue'
import type { MagicCubeProps, MagicCubeItem, LinkType } from '../components/types'

const props = defineProps<{ modelValue: MagicCubeProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: MagicCubeProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

// 获取布局所需的格子数量
const getLayoutItemCount = (layout: string): number => {
  const counts: Record<string, number> = {
    'row2': 2,
    'row3': 3,
    'row4': 4,
    'left1right2': 3,
    'top1bottom2': 3,
    'left2right1': 3,
    'custom': (localProps.value.customRows || 2) * (localProps.value.customCols || 2)
  }
  return counts[layout] || 4
}

// 创建空的格子项
const createEmptyItem = (): MagicCubeItem => ({
  image: '',
  link: { type: 'none', value: '' }
})

// 调整格子数量
const adjustItems = (count: number) => {
  const items = [...(localProps.value.items || [])]
  
  // 添加缺少的项
  while (items.length < count) {
    items.push(createEmptyItem())
  }
  
  // 移除多余的项
  if (items.length > count) {
    items.splice(count)
  }
  
  localProps.value.items = items
}

// 布局变化时调整格子数量
const handleLayoutChange = () => {
  const count = getLayoutItemCount(localProps.value.layout)
  adjustItems(count)
}

// 自定义布局变化时调整格子数量
const handleCustomLayoutChange = () => {
  if (localProps.value.layout === 'custom') {
    const count = (localProps.value.customRows || 2) * (localProps.value.customCols || 2)
    adjustItems(count)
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

// 初始化时确保有足够的格子
watch(() => localProps.value.layout, () => {
  handleLayoutChange()
}, { immediate: true })
</script>

<style scoped lang="scss">
.cube-items-config {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.cube-item-config {
  background: #f5f7fa;
  border-radius: 8px;
  overflow: hidden;
  
  .item-header {
    padding: 8px 12px;
    background: #e9ecef;
    
    .item-title {
      font-size: 13px;
      font-weight: 500;
      color: #333;
    }
  }
  
  .item-content {
    padding: 12px;
  }
}

.image-upload-area {
  .image-preview {
    position: relative;
    width: 100%;
    height: 80px;
    margin-bottom: 8px;
    border-radius: 4px;
    overflow: hidden;
    background: #fff;
    
    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
    
    .image-actions {
      position: absolute;
      top: 4px;
      right: 4px;
    }
  }
}

.link-config {
  margin-top: 8px;
}
</style>
