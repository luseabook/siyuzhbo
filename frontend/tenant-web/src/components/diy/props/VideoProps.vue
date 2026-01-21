<template>
  <el-form label-position="top" size="small">
    <!-- 视频设置 -->
    <el-divider content-position="left">视频设置</el-divider>
    
    <el-form-item label="视频地址">
      <el-input 
        v-model="localProps.videoUrl" 
        placeholder="请输入视频URL或上传视频"
        clearable
      >
        <template #append>
          <el-button @click="showUploadDialog = true">
            <el-icon><Upload /></el-icon>
          </el-button>
        </template>
      </el-input>
    </el-form-item>
    
    <el-form-item label="封面图">
      <div class="cover-upload">
        <div v-if="localProps.coverImage" class="cover-preview">
          <img :src="localProps.coverImage" alt="封面图" />
          <div class="cover-actions">
            <el-button type="danger" size="small" @click="localProps.coverImage = ''">
              <el-icon><Delete /></el-icon>
            </el-button>
          </div>
        </div>
        <el-input 
          v-model="localProps.coverImage" 
          placeholder="请输入封面图URL"
          clearable
        />
      </div>
    </el-form-item>
    
    <!-- 播放设置 -->
    <el-divider content-position="left">播放设置</el-divider>
    
    <el-form-item label="自动播放">
      <el-switch v-model="localProps.autoplay" />
      <span class="form-tip">部分浏览器可能限制自动播放</span>
    </el-form-item>
    
    <el-form-item label="循环播放">
      <el-switch v-model="localProps.loop" />
    </el-form-item>
    
    <el-form-item label="静音">
      <el-switch v-model="localProps.muted" />
      <span class="form-tip">自动播放通常需要静音</span>
    </el-form-item>
    
    <el-form-item label="显示控制条">
      <el-switch v-model="localProps.showControls" />
    </el-form-item>
    
    <el-form-item label="显示播放按钮">
      <el-switch v-model="localProps.showPlayButton" />
      <span class="form-tip">仅在隐藏控制条时生效</span>
    </el-form-item>
    
    <!-- 尺寸设置 -->
    <el-divider content-position="left">尺寸设置</el-divider>
    
    <el-form-item label="宽高比">
      <el-radio-group v-model="localProps.aspectRatio">
        <el-radio-button value="16:9">16:9</el-radio-button>
        <el-radio-button value="4:3">4:3</el-radio-button>
        <el-radio-button value="1:1">1:1</el-radio-button>
        <el-radio-button value="9:16">9:16</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <el-form-item label="圆角">
      <el-slider v-model="localProps.borderRadius" :min="0" :max="30" show-input />
    </el-form-item>
    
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
    
    <!-- 上传对话框 -->
    <el-dialog v-model="showUploadDialog" title="上传视频" width="500px">
      <div class="upload-dialog-content">
        <el-upload
          class="video-uploader"
          drag
          action="#"
          :auto-upload="false"
          :show-file-list="false"
          accept="video/*"
          @change="handleVideoChange"
        >
          <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
          <div class="el-upload__text">
            将视频拖到此处，或<em>点击上传</em>
          </div>
          <template #tip>
            <div class="el-upload__tip">
              支持 mp4、webm、ogg 格式，建议大小不超过 50MB
            </div>
          </template>
        </el-upload>
        <div class="upload-tip">
          <p>提示：实际使用时会上传到服务器，预览模式下仅支持输入URL</p>
        </div>
      </div>
      <template #footer>
        <el-button @click="showUploadDialog = false">取消</el-button>
      </template>
    </el-dialog>
  </el-form>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Upload, Delete, UploadFilled } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { VideoProps } from '../components/types'
import type { UploadFile } from 'element-plus'

const props = defineProps<{ modelValue: VideoProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: VideoProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const showUploadDialog = ref(false)

function handleVideoChange(file: UploadFile) {
  // 在实际应用中，这里会上传文件到服务器
  // 预览模式下，我们创建一个本地URL
  if (file.raw) {
    const url = URL.createObjectURL(file.raw)
    localProps.value.videoUrl = url
    showUploadDialog.value = false
    ElMessage.success('视频已选择（预览模式）')
  }
}
</script>

<style scoped lang="scss">
.cover-upload {
  .cover-preview {
    position: relative;
    width: 100%;
    height: 120px;
    margin-bottom: 8px;
    border-radius: 4px;
    overflow: hidden;
    
    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
    
    .cover-actions {
      position: absolute;
      top: 8px;
      right: 8px;
    }
  }
}

.form-tip {
  margin-left: 8px;
  font-size: 12px;
  color: #999;
}

.upload-dialog-content {
  .video-uploader {
    width: 100%;
  }
  
  .upload-tip {
    margin-top: 16px;
    padding: 12px;
    background: #f5f7fa;
    border-radius: 4px;
    
    p {
      margin: 0;
      font-size: 12px;
      color: #909399;
    }
  }
}
</style>
