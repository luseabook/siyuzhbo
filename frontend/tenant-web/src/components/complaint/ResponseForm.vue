<template>
  <el-card class="response-form-card">
    <template #header>
      <span>回复用户</span>
    </template>

    <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
      <el-form-item prop="content">
        <el-input
          v-model="form.content"
          type="textarea"
          :rows="4"
          :maxlength="MAX_CONTENT_LENGTH"
          show-word-limit
          placeholder="请输入回复内容（最多200字）"
          :disabled="disabled"
          resize="none"
        />
      </el-form-item>

      <el-form-item label="快捷回复">
        <el-select
          v-model="selectedTemplate"
          placeholder="选择模板"
          clearable
          :disabled="disabled"
          @change="handleTemplateSelect"
        >
          <el-option
            v-for="template in quickReplies"
            :key="template.id"
            :label="template.title"
            :value="template.content"
          >
            <div class="template-option">
              <span class="template-title">{{ template.title }}</span>
              <span class="template-preview">{{ truncateText(template.content, 30) }}</span>
            </div>
          </el-option>
        </el-select>
      </el-form-item>
    </el-form>

    <div class="form-actions">
      <el-button
        type="primary"
        :loading="submitting"
        :disabled="disabled || !canSubmit"
        @click="handleSubmit"
      >
        <el-icon><ChatDotRound /></el-icon>
        发送回复
      </el-button>
      <el-button
        type="success"
        :loading="completing"
        :disabled="disabled"
        @click="handleComplete"
      >
        <el-icon><Check /></el-icon>
        标记完成
      </el-button>
    </div>

    <div v-if="contentError" class="content-error">
      {{ contentError }}
    </div>
  </el-card>
</template>

<script setup lang="ts">
/**
 * 投诉回复表单组件
 * 
 * 功能：
 * - 输入回复内容
 * - 字数统计（最多200字）
 * - 快捷回复模板选择
 * - 发送回复
 * - 标记完成
 * 
 * Requirements: 4.1, 4.2, 4.6, 15.4
 */

import { ref, reactive, computed, watch } from 'vue'
import { ChatDotRound, Check } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'
import { validateResponseContent, type QuickReply } from '@/api/complaint'

// 最大内容长度
// Property 3: Response Content Length Validation
// *For any* response submission request, if the response_content exceeds 200 characters, 
// the system SHALL reject the request with a validation error.
const MAX_CONTENT_LENGTH = 200

interface Props {
  disabled?: boolean
  submitting?: boolean
  completing?: boolean
  quickReplies?: QuickReply[]
}

const props = withDefaults(defineProps<Props>(), {
  disabled: false,
  submitting: false,
  completing: false,
  quickReplies: () => [
    { id: '1', title: '已收到反馈', content: '您好，我们已收到您的反馈，正在核实处理中，请耐心等待。', sort_order: 1, is_active: true, created_at: '', updated_at: '' },
    { id: '2', title: '退款处理中', content: '您好，您的退款申请已提交，预计1-3个工作日内到账，请注意查收。', sort_order: 2, is_active: true, created_at: '', updated_at: '' },
    { id: '3', title: '问题已解决', content: '您好，您反馈的问题已处理完成，如有其他问题请随时联系我们。', sort_order: 3, is_active: true, created_at: '', updated_at: '' },
    { id: '4', title: '需要更多信息', content: '您好，为了更好地处理您的问题，请提供更多详细信息，如订单号、问题描述等。', sort_order: 4, is_active: true, created_at: '', updated_at: '' },
    { id: '5', title: '感谢反馈', content: '感谢您的反馈，我们会持续改进服务质量，为您提供更好的购物体验。', sort_order: 5, is_active: true, created_at: '', updated_at: '' }
  ]
})

const emit = defineEmits<{
  (e: 'submit', content: string): void
  (e: 'complete'): void
}>()

const formRef = ref<FormInstance>()
const selectedTemplate = ref('')
const contentError = ref('')

const form = reactive({
  content: ''
})

// 表单验证规则
const rules: FormRules = {
  content: [
    { required: true, message: '请输入回复内容', trigger: 'blur' },
    { max: MAX_CONTENT_LENGTH, message: `回复内容不能超过${MAX_CONTENT_LENGTH}字`, trigger: 'change' }
  ]
}

// 是否可以提交
const canSubmit = computed(() => {
  const validation = validateResponseContent(form.content)
  return validation.valid
})

// 监听内容变化，实时验证
watch(() => form.content, (newContent) => {
  const validation = validateResponseContent(newContent)
  contentError.value = validation.valid ? '' : (validation.message || '')
})

// 选择模板
function handleTemplateSelect(content: string) {
  if (content) {
    form.content = content
    selectedTemplate.value = ''
  }
}

// 截断文本
function truncateText(text: string, maxLength: number): string {
  if (text.length <= maxLength) return text
  return text.slice(0, maxLength) + '...'
}

// 提交回复
async function handleSubmit() {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    
    const validation = validateResponseContent(form.content)
    if (!validation.valid) {
      contentError.value = validation.message || '回复内容无效'
      return
    }
    
    emit('submit', form.content.trim())
  } catch {
    // 验证失败
  }
}

// 标记完成
function handleComplete() {
  emit('complete')
}

// 清空表单
function clearForm() {
  form.content = ''
  selectedTemplate.value = ''
  contentError.value = ''
  formRef.value?.resetFields()
}

// 暴露方法
defineExpose({
  clearForm
})
</script>

<style scoped lang="scss">
.response-form-card {
  :deep(.el-card__body) {
    padding-top: 12px;
  }
}

.form-actions {
  display: flex;
  gap: 12px;
  margin-top: 16px;

  .el-button {
    flex: 1;
  }
}

.content-error {
  margin-top: 8px;
  color: #f56c6c;
  font-size: 12px;
}

.template-option {
  display: flex;
  flex-direction: column;
  padding: 4px 0;

  .template-title {
    font-weight: 500;
    color: #303133;
  }

  .template-preview {
    font-size: 12px;
    color: #909399;
    margin-top: 2px;
  }
}

:deep(.el-select) {
  width: 100%;
}

:deep(.el-textarea__inner) {
  font-family: inherit;
}
</style>
