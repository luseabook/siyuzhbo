<template>
  <el-form label-position="top" size="small">
    <!-- 轮播设置 -->
    <div class="props-section">
      <div class="section-label">轮播设置</div>
      <el-form-item label="轮播高度">
        <el-slider v-model="localProps.height" :min="100" :max="400" show-input />
      </el-form-item>
      <el-form-item label="圆角">
        <el-slider v-model="localProps.borderRadius" :min="0" :max="30" show-input />
      </el-form-item>
      <el-form-item label="自动播放">
        <el-switch v-model="localProps.autoplay" />
      </el-form-item>
      <el-form-item v-if="localProps.autoplay" label="切换间隔(ms)">
        <el-input-number v-model="localProps.interval" :min="1000" :max="10000" :step="500" />
      </el-form-item>
    </div>

    <!-- 指示器设置 -->
    <div class="props-section">
      <div class="section-label">指示器设置</div>
      <el-form-item label="指示器样式">
        <el-radio-group v-model="localProps.indicatorType">
          <el-radio-button value="dot">圆点</el-radio-button>
          <el-radio-button value="number">数字</el-radio-button>
          <el-radio-button value="none">隐藏</el-radio-button>
        </el-radio-group>
      </el-form-item>
      
      <template v-if="localProps.indicatorType !== 'none'">
        <el-form-item label="指示器位置">
          <el-radio-group v-model="localProps.indicatorPosition">
            <el-radio-button value="left">左侧</el-radio-button>
            <el-radio-button value="center">居中</el-radio-button>
            <el-radio-button value="right">右侧</el-radio-button>
          </el-radio-group>
        </el-form-item>
        
        <el-form-item label="默认颜色">
          <div class="color-picker-row">
            <el-color-picker v-model="localProps.indicatorColor" show-alpha />
            <el-input 
              v-model="localProps.indicatorColor" 
              placeholder="#ffffff" 
              style="flex: 1; margin-left: 8px"
            />
          </div>
        </el-form-item>
        
        <el-form-item label="选中颜色">
          <div class="color-picker-row">
            <el-color-picker v-model="localProps.indicatorActiveColor" show-alpha />
            <el-input 
              v-model="localProps.indicatorActiveColor" 
              placeholder="#e93323" 
              style="flex: 1; margin-left: 8px"
            />
          </div>
        </el-form-item>
      </template>
    </div>

    <!-- 轮播图片 -->
    <div class="props-section">
      <div class="section-label">轮播图片</div>
      <div class="image-list">
        <div v-for="(img, index) in localProps.images" :key="index" class="image-item">
          <div class="item-header">
            <span class="item-index">{{ index + 1 }}</span>
            <el-button type="danger" size="small" text @click="removeImage(index)">
              <el-icon><Delete /></el-icon>
            </el-button>
          </div>
          <el-form-item label="图片地址">
            <el-input v-model="img.url" placeholder="图片URL">
              <template #append>
                <el-button @click="handleUploadImage(index)">
                  <el-icon><Upload /></el-icon>
                </el-button>
              </template>
            </el-input>
          </el-form-item>
          <div v-if="img.url" class="image-preview">
            <img :src="img.url" alt="预览" />
          </div>
          <el-form-item label="链接类型">
            <el-select v-model="img.linkType" placeholder="链接类型" style="width: 100%">
              <el-option label="无链接" value="none" />
              <el-option label="商品" value="product" />
              <el-option label="分类" value="category" />
              <el-option label="页面" value="page" />
              <el-option label="外部链接" value="url" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="img.linkType !== 'none'" label="链接值">
            <el-input
              v-model="img.linkValue"
              :placeholder="getLinkPlaceholder(img.linkType)"
            />
          </el-form-item>
        </div>
        <el-button type="primary" plain @click="addImage" style="width: 100%">
          <el-icon><Plus /></el-icon> 添加图片
        </el-button>
      </div>
    </div>
  </el-form>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Delete, Plus, Upload } from '@element-plus/icons-vue'
import type { BannerProps } from '@/api/diy'

const props = defineProps<{ modelValue: BannerProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: BannerProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

function addImage() {
  localProps.value.images.push({ url: '', link: '', linkType: 'none', linkValue: '' })
}

function removeImage(index: number) {
  localProps.value.images.splice(index, 1)
}

function handleUploadImage(_index: number) {
  // TODO: 实现图片上传功能
}

function getLinkPlaceholder(linkType: string): string {
  const placeholders: Record<string, string> = {
    product: '请输入商品ID',
    category: '请输入分类ID',
    page: '请输入页面路径',
    url: '请输入完整URL'
  }
  return placeholders[linkType] || ''
}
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

.image-list {
  width: 100%;
}

.image-item {
  padding: 12px;
  background: #f9f9f9;
  border-radius: 8px;
  margin-bottom: 12px;
  
  .item-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 8px;
    
    .item-index {
      width: 20px;
      height: 20px;
      line-height: 20px;
      text-align: center;
      background: #e93323;
      color: #fff;
      border-radius: 50%;
      font-size: 12px;
    }
  }
  
  .image-preview {
    width: 100%;
    height: 80px;
    border-radius: 4px;
    overflow: hidden;
    margin-bottom: 12px;
    border: 1px solid #e8e8e8;
    
    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
  }
}
</style>
