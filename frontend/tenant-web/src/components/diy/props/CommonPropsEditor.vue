<template>
  <el-form label-position="top" size="small" class="common-props-editor">
    <!-- 边距设置 -->
    <div class="props-group">
      <div class="group-title">边距设置</div>
      <el-row :gutter="12">
        <el-col :span="12">
          <el-form-item label="上边距">
            <el-input-number 
              v-model="localProps.marginTop" 
              :min="0" 
              :max="100" 
              :step="5"
              controls-position="right"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="下边距">
            <el-input-number 
              v-model="localProps.marginBottom" 
              :min="0" 
              :max="100" 
              :step="5"
              controls-position="right"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
      </el-row>
      <el-row :gutter="12">
        <el-col :span="12">
          <el-form-item label="左边距">
            <el-input-number 
              v-model="localProps.marginLeft" 
              :min="0" 
              :max="50" 
              :step="5"
              controls-position="right"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="右边距">
            <el-input-number 
              v-model="localProps.marginRight" 
              :min="0" 
              :max="50" 
              :step="5"
              controls-position="right"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
      </el-row>
    </div>

    <!-- 背景设置 -->
    <div class="props-group">
      <div class="group-title">背景设置</div>
      <el-form-item label="背景颜色">
        <div class="color-picker-row">
          <el-color-picker 
            v-model="localProps.backgroundColor" 
            show-alpha
            :predefine="predefineColors"
          />
          <el-input 
            v-model="localProps.backgroundColor" 
            placeholder="透明" 
            clearable
            style="flex: 1; margin-left: 8px"
          />
        </div>
      </el-form-item>
      <el-form-item label="背景图片">
        <el-input 
          v-model="localProps.backgroundImage" 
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
      <div v-if="localProps.backgroundImage" class="bg-preview">
        <img :src="localProps.backgroundImage" alt="背景预览" />
        <el-button 
          type="danger" 
          size="small" 
          circle 
          class="remove-btn"
          @click="localProps.backgroundImage = ''"
        >
          <el-icon><Close /></el-icon>
        </el-button>
      </div>
    </div>
  </el-form>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Upload, Close } from '@element-plus/icons-vue'
import type { BaseComponentProps } from '../components/types'

const props = defineProps<{
  modelValue: Record<string, any>
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: Record<string, any>): void
}>()

const localProps = computed({
  get: () => props.modelValue as BaseComponentProps,
  set: (val) => emit('update:modelValue', val)
})

const predefineColors = [
  '#ffffff',
  '#f5f5f5',
  '#e8e8e8',
  '#333333',
  '#e93323',
  '#ff6b00',
  '#ffb800',
  '#52c41a',
  '#1890ff',
  '#722ed1'
]

function handleUploadBgImage() {
  // TODO: 实现图片上传功能
  // 这里可以打开图片选择器或上传对话框
}
</script>

<style scoped lang="scss">
.common-props-editor {
  .props-group {
    margin-bottom: 16px;
    
    .group-title {
      font-size: 13px;
      font-weight: 500;
      color: #666;
      margin-bottom: 12px;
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
}
</style>
