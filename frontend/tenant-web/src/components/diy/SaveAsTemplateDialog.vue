<template>
  <el-dialog
    v-model="visible"
    title="另存为模板"
    width="500px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
      label-position="left"
    >
      <el-form-item label="模板名称" prop="name">
        <el-input
          v-model="form.name"
          placeholder="请输入模板名称"
          maxlength="50"
          show-word-limit
        />
      </el-form-item>
      
      <el-form-item label="模板分类" prop="category">
        <el-select v-model="form.category" placeholder="请选择分类" style="width: 100%">
          <el-option
            v-for="cat in categories"
            :key="cat.value"
            :label="cat.label"
            :value="cat.value"
          />
        </el-select>
      </el-form-item>
      
      <el-form-item label="模板缩略图">
        <div class="thumbnail-upload">
          <el-upload
            class="thumbnail-uploader"
            :show-file-list="false"
            :before-upload="handleBeforeUpload"
            :http-request="handleUpload"
            accept="image/*"
          >
            <div v-if="form.thumbnail" class="thumbnail-preview">
              <img :src="form.thumbnail" alt="缩略图" />
              <div class="thumbnail-actions">
                <el-icon @click.stop="handleRemoveThumbnail"><Delete /></el-icon>
              </div>
            </div>
            <div v-else class="thumbnail-placeholder">
              <el-icon :size="32"><Plus /></el-icon>
              <span>上传缩略图</span>
            </div>
          </el-upload>
          <div class="thumbnail-tip">
            建议尺寸: 200x300px，支持 JPG、PNG 格式
          </div>
        </div>
      </el-form-item>
    </el-form>
    
    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">取消</el-button>
        <el-button type="primary" :loading="saving" @click="handleSave">
          保存模板
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules, UploadRequestOptions } from 'element-plus'
import { Plus, Delete } from '@element-plus/icons-vue'

// ============ Props & Emits ============

const props = defineProps<{
  modelValue: boolean
  pageId?: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'save', data: { name: string; category: string; thumbnail: string }): void
}>()

// ============ State ============

const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

const formRef = ref<FormInstance>()
const saving = ref(false)

const form = reactive({
  name: '',
  category: '',
  thumbnail: ''
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入模板名称', trigger: 'blur' },
    { min: 2, max: 50, message: '模板名称长度为 2-50 个字符', trigger: 'blur' }
  ],
  category: [
    { required: true, message: '请选择模板分类', trigger: 'change' }
  ]
}

// 模板分类
const categories = [
  { value: 'retail', label: '零售' },
  { value: 'food', label: '餐饮' },
  { value: 'beauty', label: '美妆' },
  { value: 'fashion', label: '服饰' },
  { value: 'digital', label: '数码' },
  { value: 'home', label: '家居' },
  { value: 'other', label: '其他' }
]

// ============ Methods ============

function handleBeforeUpload(file: File): boolean {
  const isImage = file.type.startsWith('image/')
  const isLt2M = file.size / 1024 / 1024 < 2
  
  if (!isImage) {
    ElMessage.error('只能上传图片文件')
    return false
  }
  if (!isLt2M) {
    ElMessage.error('图片大小不能超过 2MB')
    return false
  }
  return true
}

async function handleUpload(options: UploadRequestOptions) {
  try {
    // Convert file to base64 for preview
    // In production, you would upload to server and get URL
    const reader = new FileReader()
    reader.onload = (e) => {
      form.thumbnail = e.target?.result as string
    }
    reader.readAsDataURL(options.file)
  } catch (error) {
    ElMessage.error('上传失败')
  }
}

function handleRemoveThumbnail() {
  form.thumbnail = ''
}

async function handleSave() {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    
    saving.value = true
    
    emit('save', {
      name: form.name,
      category: form.category,
      thumbnail: form.thumbnail
    })
    
    handleClose()
    ElMessage.success('模板保存成功')
  } catch (error) {
    // Validation failed
  } finally {
    saving.value = false
  }
}

function handleClose() {
  visible.value = false
  resetForm()
}

function resetForm() {
  form.name = ''
  form.category = ''
  form.thumbnail = ''
  formRef.value?.resetFields()
}

// ============ Watchers ============

watch(visible, (newVal) => {
  if (newVal) {
    resetForm()
  }
})
</script>

<style scoped lang="scss">
.thumbnail-upload {
  width: 100%;
}

.thumbnail-uploader {
  :deep(.el-upload) {
    width: 200px;
    height: 150px;
    border: 1px dashed #dcdfe6;
    border-radius: 6px;
    cursor: pointer;
    overflow: hidden;
    transition: border-color 0.3s;
    
    &:hover {
      border-color: #409eff;
    }
  }
}

.thumbnail-preview {
  position: relative;
  width: 100%;
  height: 100%;
  
  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  
  .thumbnail-actions {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(0, 0, 0, 0.5);
    opacity: 0;
    transition: opacity 0.3s;
    
    .el-icon {
      color: #fff;
      font-size: 24px;
      cursor: pointer;
      
      &:hover {
        color: #f56c6c;
      }
    }
  }
  
  &:hover .thumbnail-actions {
    opacity: 1;
  }
}

.thumbnail-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  color: #8c939d;
  
  span {
    margin-top: 8px;
    font-size: 12px;
  }
}

.thumbnail-tip {
  margin-top: 8px;
  font-size: 12px;
  color: #909399;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
