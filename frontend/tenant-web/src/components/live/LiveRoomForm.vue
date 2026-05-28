<template>
  <el-dialog
    v-model="visible"
    :title="isEdit ? '编辑直播间' : '创建直播间'"
    width="780px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="formData"
      :rules="rules"
      label-width="90px"
      v-loading="loading"
      class="live-room-form"
    >
      <!-- 基本信息区域 -->
      <div class="form-section">
        <div class="section-title">基本信息</div>
        <div class="section-content">
          <div class="basic-layout">
            <div class="basic-left">
              <el-form-item label="直播间名称" prop="name">
                <el-input v-model="formData.name" placeholder="请输入直播间名称" maxlength="50" show-word-limit />
              </el-form-item>
              <el-form-item label="直播间描述">
                <el-input
                  v-model="formData.description"
                  type="textarea"
                  :rows="2"
                  placeholder="请输入直播间描述（可选）"
                  maxlength="200"
                  show-word-limit
                />
              </el-form-item>
              <el-row :gutter="16">
                <el-col :span="12">
                  <el-form-item label="计划开播" prop="scheduled_at">
                    <el-date-picker
                      v-model="formData.scheduled_at"
                      type="datetime"
                      placeholder="选择时间"
                      format="MM-DD HH:mm"
                      value-format="YYYY-MM-DDTHH:mm:ssZ"
                      :disabled-date="disabledDate"
                      style="width: 100%"
                    />
                  </el-form-item>
                </el-col>
                <el-col :span="12">
                  <el-form-item label="绑定主播">
                    <el-select v-model="formData.anchor_id" placeholder="选择主播" clearable filterable style="width: 100%">
                      <el-option v-for="anchor in anchorList" :key="anchor.id" :label="anchor.name" :value="anchor.id">
                        <div class="anchor-option">
                          <el-avatar :src="anchor.avatar" :size="20"><el-icon><UserFilled /></el-icon></el-avatar>
                          <span>{{ anchor.name }}</span>
                        </div>
                      </el-option>
                    </el-select>
                  </el-form-item>
                </el-col>
              </el-row>
            </div>
            <div class="basic-right">
              <div class="cover-wrapper">
                <div class="cover-label">封面图</div>
                <div class="cover-upload" @click="showCoverPicker = true">
                  <img v-if="formData.cover" :src="formData.cover" class="cover-preview" />
                  <div v-else class="cover-placeholder">
                    <el-icon><Plus /></el-icon>
                    <span>选择封面</span>
                  </div>
                </div>
                <div class="upload-tip">750×422px</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 直播设置区域 -->
      <div class="form-section">
        <div class="section-title">直播设置</div>
        <div class="section-content">
          <el-row :gutter="12">
            <el-col :span="8">
              <el-form-item label="直播类型" prop="type">
                <el-select v-model="formData.type" style="width: 100%">
                  <el-option value="video" label="实时直播" />
                  <el-option value="playback" label="伪直播" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="显示模式" prop="display_mode">
                <el-select v-model="formData.display_mode" style="width: 100%">
                  <el-option value="vertical" label="竖屏 9:16" />
                  <el-option value="horizontal" label="横屏 16:9" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="观看模式" prop="view_mode">
                <el-select v-model="formData.view_mode" @change="handleViewModeChange" style="width: 100%">
                  <el-option value="free" label="公开" />
                  <el-option value="password" label="密码观看" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="12">
            <el-col :span="8" v-if="formData.view_mode === 'password'">
              <el-form-item label="观看密码" prop="password">
                <el-input v-model="formData.password" type="password" placeholder="设置密码" show-password maxlength="20" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="开启回放">
                <el-switch v-model="formData.enable_playback" />
              </el-form-item>
            </el-col>
            <el-col :span="8" v-if="isEdit">
              <el-form-item label="是否可见">
                <el-switch v-model="formData.is_visible" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>
      </div>

      <!-- 高级设置区域（可折叠） -->
      <el-collapse v-model="advancedExpanded" class="advanced-section">
        <el-collapse-item name="advanced">
          <template #title>
            <span class="collapse-title">高级设置（可选）</span>
          </template>
          <div class="advanced-content">
            <el-row :gutter="20">
              <el-col :span="8">
                <div class="mini-upload-item">
                  <span class="mini-label">背景图片</span>
                  <div class="mini-upload" @click="showBackgroundPicker = true">
                    <img v-if="formData.background" :src="formData.background" class="mini-preview vertical" />
                    <el-icon v-else><Plus /></el-icon>
                  </div>
                  <span class="mini-tip">1080×1920</span>
                </div>
              </el-col>
              <el-col :span="8">
                <div class="mini-upload-item">
                  <span class="mini-label">直播间图标</span>
                  <div class="mini-upload" @click="showIconPicker = true">
                    <img v-if="formData.icon" :src="formData.icon" class="mini-preview square" />
                    <el-icon v-else><Plus /></el-icon>
                  </div>
                  <span class="mini-tip">200×200</span>
                </div>
              </el-col>
            </el-row>
          </div>
        </el-collapse-item>
      </el-collapse>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" @click="handleSubmit" :loading="submitting">
        {{ isEdit ? '保存' : '创建' }}
      </el-button>
    </template>
  </el-dialog>

  <!-- Image Pickers -->
  <ImagePicker v-model:visible="showCoverPicker" category="cover" @select="url => formData.cover = url" />
  <ImagePicker v-model:visible="showBackgroundPicker" category="background" @select="url => formData.background = url" />
  <ImagePicker v-model:visible="showIconPicker" category="icon" @select="url => formData.icon = url" />
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, UserFilled } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'
import ImagePicker from '@/components/common/ImagePicker.vue'
import {
  type CreateRoomRequest,
  type UpdateRoomRequest,
  type LiveRoomType,
  type LiveRoomDisplayMode,
  type LiveRoomViewMode,
  type Anchor,
  getLiveRoom,
  createLiveRoom,
  updateLiveRoom,
  getAllAnchors,
} from '@/api/live'

const props = defineProps<{
  modelValue: boolean
  roomId?: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
})

const isEdit = computed(() => !!props.roomId)

const formRef = ref<FormInstance>()
const loading = ref(false)
const submitting = ref(false)
const anchorList = ref<Anchor[]>([])
const advancedExpanded = ref<string[]>([])

// Image picker visibility
const showCoverPicker = ref(false)
const showBackgroundPicker = ref(false)
const showIconPicker = ref(false)

async function loadAnchors() {
  try {
    anchorList.value = await getAllAnchors()
  } catch (error) {
    console.error('Failed to load anchors:', error)
  }
}

interface FormData {
  name: string
  cover: string
  background: string
  icon: string
  description: string
  type: LiveRoomType
  display_mode: LiveRoomDisplayMode
  view_mode: LiveRoomViewMode
  password: string
  scheduled_at: string
  enable_playback: boolean
  is_visible: boolean
  anchor_id: string
}

const defaultFormData: FormData = {
  name: '',
  cover: '',
  background: '',
  icon: '',
  description: '',
  type: 'video',
  display_mode: 'vertical',
  view_mode: 'free',
  password: '',
  scheduled_at: '',
  enable_playback: false,
  is_visible: true,
  anchor_id: '',
}

const formData = reactive<FormData>({ ...defaultFormData })

const rules: FormRules = {
  name: [
    { required: true, message: '请输入直播间名称', trigger: 'blur' },
    { min: 2, max: 50, message: '名称长度2-50个字符', trigger: 'blur' },
  ],
  scheduled_at: [
    {
      validator: (_rule, value, callback) => {
        if (value && new Date(value) <= new Date()) {
          callback(new Error('开播时间必须大于当前时间'))
        } else {
          callback()
        }
      },
      trigger: 'change',
    },
  ],
  password: [
    {
      validator: (_rule, value, callback) => {
        if (formData.view_mode === 'password' && !value) {
          callback(new Error('请设置观看密码'))
        } else {
          callback()
        }
      },
      trigger: 'blur',
    },
  ],
}

// Disable past dates
function disabledDate(time: Date) {
  return time.getTime() < Date.now() - 24 * 60 * 60 * 1000
}

async function loadRoom() {
  if (!props.roomId) return
  loading.value = true
  try {
    const room = await getLiveRoom(props.roomId)
    Object.assign(formData, {
      name: room.name || '',
      cover: room.cover || '',
      background: room.background || '',
      icon: room.icon || '',
      description: room.description || '',
      type: room.type || 'video',
      display_mode: room.display_mode || 'vertical',
      view_mode: room.view_mode || 'free',
      password: '',
      scheduled_at: room.scheduled_at || '',
      enable_playback: room.enable_playback || false,
      is_visible: room.is_visible !== false,
      anchor_id: room.anchor_id || '',
    })
  } catch {
    ElMessage.error('加载直播间信息失败')
  } finally {
    loading.value = false
  }
}

function handleViewModeChange(value: LiveRoomViewMode) {
  if (value !== 'password') {
    formData.password = ''
  }
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) {
      ElMessage.warning('请检查表单填写')
      return
    }
    submitting.value = true
    try {
      if (isEdit.value && props.roomId) {
        const updateData: UpdateRoomRequest = {
          name: formData.name,
          cover: formData.cover || undefined,
          background: formData.background || undefined,
          icon: formData.icon || undefined,
          description: formData.description || undefined,
          type: formData.type,
          display_mode: formData.display_mode,
          view_mode: formData.view_mode,
          password: formData.view_mode === 'password' ? formData.password : undefined,
          scheduled_at: formData.scheduled_at || undefined,
          enable_playback: formData.enable_playback,
          is_visible: formData.is_visible,
          anchor_id: formData.anchor_id || undefined,
        }
        await updateLiveRoom(props.roomId, updateData)
        ElMessage.success('直播间更新成功')
      } else {
        const createData: CreateRoomRequest = {
          name: formData.name,
          cover: formData.cover || undefined,
          background: formData.background || undefined,
          icon: formData.icon || undefined,
          description: formData.description || undefined,
          type: formData.type,
          display_mode: formData.display_mode,
          view_mode: formData.view_mode,
          password: formData.view_mode === 'password' ? formData.password : undefined,
          scheduled_at: formData.scheduled_at || undefined,
          enable_playback: formData.enable_playback,
          anchor_id: formData.anchor_id || undefined,
        }
        await createLiveRoom(createData)
        ElMessage.success('直播间创建成功')
      }
      emit('success')
      handleClose()
    } catch {
      ElMessage.error(isEdit.value ? '更新失败' : '创建失败')
    } finally {
      submitting.value = false
    }
  })
}

function handleClose() {
  visible.value = false
  resetForm()
}

function resetForm() {
  Object.assign(formData, defaultFormData)
  advancedExpanded.value = []
  formRef.value?.resetFields()
}

watch(
  () => props.modelValue,
  (val) => {
    if (val) {
      loadAnchors()
      if (props.roomId) {
        loadRoom()
      } else {
        // 创建模式：设置默认开播时间为当前时间+1小时
        const defaultTime = new Date()
        defaultTime.setHours(defaultTime.getHours() + 1)
        defaultTime.setMinutes(0, 0, 0) // 整点
        formData.scheduled_at = defaultTime.toISOString()
      }
    }
  }
)
</script>

<style scoped>
.live-room-form {
  padding: 0 4px;
}

.form-section {
  margin-bottom: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  overflow: hidden;
}

.section-title {
  padding: 10px 14px;
  font-weight: 600;
  font-size: 13px;
  background: var(--el-fill-color-light);
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.section-content {
  padding: 14px;
}

.basic-layout {
  display: flex;
  gap: 20px;
}

.basic-left {
  flex: 1;
  min-width: 0;
}

.basic-right {
  flex-shrink: 0;
  display: flex;
  align-items: flex-start;
  padding-top: 4px;
}

.cover-wrapper {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.cover-label {
  font-size: 13px;
  color: var(--el-text-color-regular);
  margin-bottom: 6px;
}

.cover-item :deep(.el-form-item__content) {
  flex-direction: column;
  align-items: flex-start;
}

.cover-upload {
  width: 130px;
  height: 73px;
  border: 1px dashed var(--el-border-color);
  border-radius: 4px;
  cursor: pointer;
  overflow: hidden;
  transition: border-color 0.2s;
}

.cover-upload:hover {
  border-color: var(--el-color-primary);
}

.cover-preview {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.cover-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--el-text-color-placeholder);
  font-size: 12px;
  gap: 2px;
}

.cover-placeholder .el-icon {
  font-size: 18px;
}

.upload-tip {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
  margin-top: 4px;
}

.anchor-option {
  display: flex;
  align-items: center;
  gap: 6px;
}

.advanced-section {
  border: none;
}

.advanced-section :deep(.el-collapse-item__header) {
  background: var(--el-fill-color-light);
  padding: 0 14px;
  height: 38px;
  border-radius: 6px;
  font-size: 13px;
}

.advanced-section :deep(.el-collapse-item__wrap) {
  border: 1px solid var(--el-border-color-lighter);
  border-top: none;
  border-radius: 0 0 6px 6px;
}

.advanced-section :deep(.el-collapse-item__content) {
  padding-bottom: 0;
}

.collapse-title {
  font-weight: 500;
  color: var(--el-text-color-secondary);
}

.advanced-content {
  padding: 14px;
}

.mini-upload-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.mini-label {
  font-size: 12px;
  color: var(--el-text-color-regular);
}

.mini-upload {
  width: 50px;
  height: 50px;
  border: 1px dashed var(--el-border-color);
  border-radius: 4px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--el-text-color-placeholder);
  overflow: hidden;
  transition: border-color 0.2s;
}

.mini-upload:hover {
  border-color: var(--el-color-primary);
}

.mini-upload.vertical {
  height: 89px;
}

.mini-preview {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.mini-preview.vertical {
  height: 89px;
}

.mini-tip {
  font-size: 10px;
  color: var(--el-text-color-placeholder);
}
</style>
