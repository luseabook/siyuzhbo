<template>
  <el-dialog
    v-model="dialogVisible"
    :title="isEdit ? '编辑主播' : '创建主播'"
    width="500px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-width="80px"
      label-position="right"
    >
      <!-- Avatar -->
      <el-form-item label="头像">
        <div class="avatar-uploader">
          <div class="avatar-preview" @click="showImagePicker = true">
            <el-avatar v-if="formData.avatar" :src="formData.avatar" :size="80" />
            <div v-else class="avatar-placeholder">
              <el-icon><Plus /></el-icon>
              <span>选择头像</span>
            </div>
          </div>
          <div class="avatar-tips">
            <span>支持 JPG、PNG 格式，建议尺寸 200x200</span>
            <div class="avatar-actions">
              <el-button type="primary" link size="small" @click="showImagePicker = true">
                从图库选择
              </el-button>
              <el-button 
                v-if="formData.avatar" 
                type="danger" 
                link 
                size="small"
                @click="formData.avatar = ''"
              >
                移除
              </el-button>
            </div>
          </div>
        </div>
      </el-form-item>

      <!-- Name -->
      <el-form-item label="主播名称" prop="name">
        <el-input
          v-model="formData.name"
          placeholder="请输入主播名称"
          maxlength="30"
          show-word-limit
        />
      </el-form-item>

      <!-- Phone -->
      <el-form-item label="联系电话" prop="phone">
        <el-input
          v-model="formData.phone"
          placeholder="请输入联系电话"
          maxlength="20"
        />
      </el-form-item>

      <!-- Description -->
      <el-form-item label="简介">
        <el-input
          v-model="formData.description"
          type="textarea"
          placeholder="请输入主播简介"
          :rows="3"
          maxlength="200"
          show-word-limit
        />
      </el-form-item>

      <!-- Status (only for edit) -->
      <el-form-item v-if="isEdit" label="状态">
        <el-radio-group v-model="formData.status">
          <el-radio value="active">启用</el-radio>
          <el-radio value="disabled">禁用</el-radio>
        </el-radio-group>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="handleSubmit">
        {{ isEdit ? '保存' : '创建' }}
      </el-button>
    </template>
  </el-dialog>

  <!-- Image Picker Dialog -->
  <ImagePicker
    v-model:visible="showImagePicker"
    category="avatar"
    @select="handleImageSelect"
  />
</template>


<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import ImagePicker from '@/components/common/ImagePicker.vue'
import {
  createAnchor,
  updateAnchor,
  type Anchor,
} from '@/api/live'

const props = defineProps<{
  visible: boolean
  anchor: Anchor | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

// Dialog visibility
const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val),
})

// Image picker
const showImagePicker = ref(false)

function handleImageSelect(url: string) {
  formData.value.avatar = url
}

// Form state
const formRef = ref<FormInstance>()
const submitting = ref(false)
const formData = ref({
  name: '',
  avatar: '',
  phone: '',
  description: '',
  status: 'active' as 'active' | 'disabled',
})

// Is edit mode
const isEdit = computed(() => !!props.anchor)


// Form rules
const formRules: FormRules = {
  name: [
    { required: true, message: '请输入主播名称', trigger: 'blur' },
    { min: 2, max: 30, message: '名称长度为 2-30 个字符', trigger: 'blur' },
  ],
  phone: [
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' },
  ],
}

// Watch anchor prop to populate form
watch(() => props.anchor, (anchor) => {
  if (anchor) {
    formData.value = {
      name: anchor.name || '',
      avatar: anchor.avatar || '',
      phone: anchor.phone || '',
      description: anchor.description || '',
      status: anchor.status || 'active',
    }
  } else {
    resetForm()
  }
}, { immediate: true })

// Reset form
function resetForm() {
  formData.value = {
    name: '',
    avatar: '',
    phone: '',
    description: '',
    status: 'active',
  }
  formRef.value?.resetFields()
}

// Submit form
async function handleSubmit() {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    return
  }

  submitting.value = true
  try {
    if (isEdit.value && props.anchor) {
      await updateAnchor(props.anchor.id, {
        name: formData.value.name,
        avatar: formData.value.avatar || undefined,
        phone: formData.value.phone || undefined,
        description: formData.value.description || undefined,
        status: formData.value.status,
      })
      ElMessage.success('主播信息已更新')
    } else {
      await createAnchor({
        name: formData.value.name,
        avatar: formData.value.avatar || undefined,
        phone: formData.value.phone || undefined,
        description: formData.value.description || undefined,
      })
      ElMessage.success('主播已创建')
    }

    emit('success')
    handleClose()
  } catch (err: unknown) {
    const errorMessage = err instanceof Error ? err.message : '操作失败'
    ElMessage.error(errorMessage)
  } finally {
    submitting.value = false
  }
}

// Close dialog
function handleClose() {
  dialogVisible.value = false
  resetForm()
}
</script>


<style scoped>
.avatar-uploader {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.avatar-preview {
  flex-shrink: 0;
  border: 1px dashed var(--el-border-color);
  border-radius: 8px;
  cursor: pointer;
  overflow: hidden;
  transition: border-color 0.2s;
}

.avatar-preview:hover {
  border-color: var(--el-color-primary);
}

.avatar-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 80px;
  height: 80px;
  color: var(--el-text-color-placeholder);
  font-size: 12px;
}

.avatar-placeholder .el-icon {
  font-size: 24px;
  margin-bottom: 4px;
}

.avatar-tips {
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.avatar-actions {
  display: flex;
  gap: 8px;
}
</style>
