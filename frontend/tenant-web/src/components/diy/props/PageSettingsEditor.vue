<template>
  <el-form label-position="top" size="small" class="page-settings-editor">
    <!-- 基本设置 -->
    <div class="settings-group">
      <div class="group-title">基本设置</div>
      <el-form-item label="页面标题">
        <el-input 
          v-model="localConfig.title" 
          placeholder="请输入页面标题"
          maxlength="20"
          show-word-limit
        />
      </el-form-item>
    </div>

    <!-- 背景设置 -->
    <div class="settings-group">
      <div class="group-title">背景设置</div>
      <el-form-item label="背景颜色">
        <div class="color-picker-row">
          <el-color-picker 
            v-model="localConfig.backgroundColor" 
            show-alpha
            :predefine="predefineColors"
          />
          <el-input 
            v-model="localConfig.backgroundColor" 
            placeholder="#f5f5f5" 
            clearable
            style="flex: 1; margin-left: 8px"
          />
        </div>
      </el-form-item>
      
      <el-form-item label="背景图片">
        <el-input 
          v-model="localConfig.backgroundImage" 
          placeholder="请输入图片URL或上传"
          clearable
        >
          <template #append>
            <el-button @click="handleUploadBgImage">
              <el-icon><Upload /></el-icon>
            </el-button>
          </template>
        </el-input>
      </el-form-item>
      
      <div v-if="localConfig.backgroundImage" class="bg-preview">
        <img :src="localConfig.backgroundImage" alt="背景预览" />
        <el-button 
          type="danger" 
          size="small" 
          circle 
          class="remove-btn"
          @click="localConfig.backgroundImage = ''"
        >
          <el-icon><Close /></el-icon>
        </el-button>
      </div>
      
      <el-form-item v-if="localConfig.backgroundImage" label="背景模式">
        <el-radio-group v-model="backgroundMode">
          <el-radio-button value="cover">铺满</el-radio-button>
          <el-radio-button value="contain">适应</el-radio-button>
          <el-radio-button value="repeat">平铺</el-radio-button>
        </el-radio-group>
      </el-form-item>
    </div>

    <!-- 预览效果 -->
    <div class="settings-group">
      <div class="group-title">预览效果</div>
      <div 
        class="page-preview"
        :style="previewStyle"
      >
        <div class="preview-title">{{ localConfig.title || '页面标题' }}</div>
        <div class="preview-content">
          <div class="preview-placeholder"></div>
          <div class="preview-placeholder"></div>
          <div class="preview-placeholder"></div>
        </div>
      </div>
    </div>
  </el-form>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Upload, Close } from '@element-plus/icons-vue'
import type { PageConfig } from '@/api/diy'

const props = defineProps<{
  modelValue: PageConfig
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: PageConfig): void
}>()

const localConfig = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

// 背景模式（扩展属性，如果PageConfig没有这个字段则使用本地状态）
const backgroundMode = ref<'cover' | 'contain' | 'repeat'>('cover')

const predefineColors = [
  '#ffffff',
  '#f5f5f5',
  '#f0f2f5',
  '#e8e8e8',
  '#fafafa',
  '#fff7e6',
  '#e6f7ff',
  '#f6ffed',
  '#fff1f0',
  '#f9f0ff'
]

const previewStyle = computed(() => {
  const style: Record<string, string> = {}
  
  if (localConfig.value.backgroundColor) {
    style.backgroundColor = localConfig.value.backgroundColor
  }
  
  if (localConfig.value.backgroundImage) {
    style.backgroundImage = `url(${localConfig.value.backgroundImage})`
    style.backgroundSize = backgroundMode.value === 'repeat' ? 'auto' : backgroundMode.value
    style.backgroundRepeat = backgroundMode.value === 'repeat' ? 'repeat' : 'no-repeat'
    style.backgroundPosition = 'center'
  }
  
  return style
})

function handleUploadBgImage() {
  // TODO: 实现图片上传功能
}
</script>

<style scoped lang="scss">
.page-settings-editor {
  .settings-group {
    margin-bottom: 20px;
    
    .group-title {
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
  
  .bg-preview {
    position: relative;
    width: 100%;
    height: 80px;
    border-radius: 4px;
    overflow: hidden;
    border: 1px solid #e8e8e8;
    margin-bottom: 12px;
    
    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
    
    .remove-btn {
      position: absolute;
      top: 4px;
      right: 4px;
    }
  }
  
  .page-preview {
    width: 100%;
    height: 200px;
    border-radius: 8px;
    border: 1px solid #e8e8e8;
    overflow: hidden;
    background-color: #f5f5f5;
    
    .preview-title {
      height: 44px;
      line-height: 44px;
      text-align: center;
      font-size: 14px;
      font-weight: 500;
      color: #333;
      background: rgba(255, 255, 255, 0.9);
      border-bottom: 1px solid #e8e8e8;
    }
    
    .preview-content {
      padding: 12px;
      
      .preview-placeholder {
        height: 30px;
        background: rgba(255, 255, 255, 0.6);
        border-radius: 4px;
        margin-bottom: 8px;
        
        &:last-child {
          margin-bottom: 0;
        }
      }
    }
  }
}
</style>
