<template>
  <el-dialog
    v-model="dialogVisible"
    :title="isEdit ? '编辑机器人' : '创建机器人'"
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
          <el-upload
            class="avatar-upload"
            :show-file-list="false"
            :before-upload="beforeAvatarUpload"
            :http-request="handleAvatarUpload"
            accept="image/*"
          >
            <el-avatar v-if="formData.avatar" :src="formData.avatar" :size="80" />
            <div v-else class="avatar-placeholder">
              <el-icon><Plus /></el-icon>
              <span>上传头像</span>
            </div>
          </el-upload>
          <div class="avatar-tips">
            <span>支持 JPG、PNG 格式，建议尺寸 200x200</span>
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
      </el-form-item>

      <!-- Nickname -->
      <el-form-item label="昵称" prop="nickname">
        <el-input
          v-model="formData.nickname"
          placeholder="请输入机器人昵称"
          maxlength="20"
          show-word-limit
        />
      </el-form-item>

      <!-- Gender -->
      <el-form-item label="性别" prop="gender">
        <el-radio-group v-model="formData.gender">
          <el-radio value="male">男</el-radio>
          <el-radio value="female">女</el-radio>
          <el-radio value="unknown">未知</el-radio>
        </el-radio-group>
      </el-form-item>

      <!-- Default Content -->
      <el-form-item label="默认话术">
        <div class="content-editor">
          <div 
            v-for="(_item, index) in formData.content" 
            :key="index" 
            class="content-item"
          >
            <el-input 
              v-model="formData.content[index]" 
              placeholder="输入话术内容"
              maxlength="200"
            />
            <el-button 
              type="danger" 
              circle 
              size="small"
              @click="removeContent(index)"
              :disabled="formData.content.length <= 1"
            >
              <el-icon><Minus /></el-icon>
            </el-button>
          </div>
          <el-button type="primary" link @click="addContent">
            <el-icon><Plus /></el-icon>
            添加话术
          </el-button>
        </div>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="handleSubmit">
        {{ isEdit ? '保存' : '创建' }}
      </el-button>
    </template>
  </el-dialog>
</template>


<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules, type UploadRawFile } from 'element-plus'
import { Plus, Minus } from '@element-plus/icons-vue'
import {
  createRobot,
  updateRobot,
  uploadImage,
  type Robot,
} from '@/api/live'

const props = defineProps<{
  visible: boolean
  robot: Robot | null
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

// Form state
const formRef = ref<FormInstance>()
const submitting = ref(false)
const formData = ref({
  nickname: '',
  avatar: '',
  gender: 'unknown' as 'male' | 'female' | 'unknown',
  content: [''] as string[],
})

// Is edit mode
const isEdit = computed(() => !!props.robot)

// Form rules
const formRules: FormRules = {
  nickname: [
    { required: true, message: '请输入机器人昵称', trigger: 'blur' },
    { min: 2, max: 20, message: '昵称长度为 2-20 个字符', trigger: 'blur' },
  ],
}

// Convert backend gender number to string
function genderFromNumber(gender: number | string): 'male' | 'female' | 'unknown' {
  if (gender === 1 || gender === 'male') return 'male'
  if (gender === 2 || gender === 'female') return 'female'
  return 'unknown'
}

// Watch robot prop to populate form
watch(() => props.robot, (robot) => {
  if (robot) {
    formData.value = {
      nickname: robot.nickname || '',
      avatar: robot.avatar || '',
      gender: genderFromNumber(robot.gender),
      content: robot.content && robot.content.length > 0 ? [...robot.content] : [''],
    }
  } else {
    resetForm()
  }
}, { immediate: true })

// Reset form
function resetForm() {
  formData.value = {
    nickname: '',
    avatar: '',
    gender: 'unknown',
    content: [''],
  }
  formRef.value?.resetFields()
}

// Avatar upload
function beforeAvatarUpload(file: UploadRawFile): boolean {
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

async function handleAvatarUpload(options: { file: File }) {
  try {
    const res = await uploadImage(options.file)
    formData.value.avatar = res.url
    ElMessage.success('头像上传成功')
  } catch (err) {
    ElMessage.error('头像上传失败')
  }
}

// Content management
function addContent() {
  formData.value.content.push('')
}

function removeContent(index: number) {
  if (formData.value.content.length > 1) {
    formData.value.content.splice(index, 1)
  }
}

// Submit form
async function handleSubmit() {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    return
  }

  // Filter empty content
  const content = formData.value.content.filter(c => c.trim())

  submitting.value = true
  try {
    if (isEdit.value && props.robot) {
      await updateRobot(props.robot.id, {
        nickname: formData.value.nickname,
        avatar: formData.value.avatar || undefined,
        gender: formData.value.gender,
        content: content.length > 0 ? content : undefined,
      })
      ElMessage.success('机器人已更新')
    } else {
      await createRobot({
        nickname: formData.value.nickname,
        avatar: formData.value.avatar || undefined,
        gender: formData.value.gender,
        content: content.length > 0 ? content : undefined,
      })
      ElMessage.success('机器人已创建')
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

.avatar-upload {
  flex-shrink: 0;
}

.avatar-upload :deep(.el-upload) {
  border: 1px dashed var(--el-border-color);
  border-radius: 8px;
  cursor: pointer;
  overflow: hidden;
  transition: border-color 0.2s;
}

.avatar-upload :deep(.el-upload:hover) {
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

.content-editor {
  width: 100%;
}

.content-item {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;
}

.content-item .el-input {
  flex: 1;
}
</style>
