<template>
  <div class="feedback-reply-form">
    <!-- 反馈信息摘要 -->
    <el-descriptions :column="2" border size="small" class="summary">
      <el-descriptions-item label="反馈类型">
        <el-tag :type="getFeedbackStatusType(feedback.status)" size="small">
          {{ getFeedbackTypeLabel(feedback.type) }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="反馈状态">
        <el-tag :type="getFeedbackStatusType(feedback.status)" size="small">
          {{ getFeedbackStatusLabel(feedback.status) }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="用户">
        <div class="user-info">
          <el-avatar :src="feedback.user_avatar" :size="24" v-if="feedback.user_avatar" />
          <span>{{ feedback.user_name || '匿名用户' }}</span>
        </div>
      </el-descriptions-item>
      <el-descriptions-item label="联系方式">
        {{ feedback.contact || feedback.user_phone || '-' }}
      </el-descriptions-item>
      <el-descriptions-item label="标题" :span="2">
        {{ feedback.title || '-' }}
      </el-descriptions-item>
      <el-descriptions-item label="反馈内容" :span="2">
        <div class="content-text">{{ feedback.content }}</div>
      </el-descriptions-item>
      <el-descriptions-item label="图片" :span="2" v-if="feedback.images && feedback.images.length > 0">
        <div class="image-list">
          <el-image
            v-for="(img, index) in feedback.images"
            :key="index"
            :src="img"
            :preview-src-list="feedback.images"
            :initial-index="index"
            preview-teleported
            fit="cover"
            class="feedback-image"
          />
        </div>
      </el-descriptions-item>
      <el-descriptions-item label="提交时间">
        {{ feedback.created_at }}
      </el-descriptions-item>
    </el-descriptions>

    <!-- 已有回复展示 -->
    <div v-if="feedback.reply_content" class="existing-reply">
      <el-divider content-position="left">
        <el-icon><ChatDotRound /></el-icon>
        已有回复
      </el-divider>
      <div class="reply-info">
        <div class="reply-meta">
          <span class="admin-name">{{ feedback.reply_admin_name || '管理员' }}</span>
          <span class="reply-time">{{ feedback.replied_at }}</span>
        </div>
        <div class="reply-content">{{ feedback.reply_content }}</div>
      </div>
    </div>

    <!-- 回复表单 -->
    <el-divider content-position="left" v-if="canReply">
      <el-icon><Edit /></el-icon>
      {{ feedback.reply_content ? '追加回复' : '回复反馈' }}
    </el-divider>

    <el-form
      v-if="canReply"
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
      class="reply-form"
    >
      <el-form-item label="回复内容" prop="reply_content">
        <el-input
          v-model="form.reply_content"
          type="textarea"
          :rows="4"
          placeholder="请输入回复内容"
          maxlength="2000"
          show-word-limit
        />
      </el-form-item>
    </el-form>

    <!-- 操作按钮 -->
    <div class="form-actions">
      <el-button @click="handleCancel">取消</el-button>
      <el-button
        v-if="canReply"
        type="primary"
        :loading="submitting"
        @click="handleSubmit"
      >
        提交回复
      </el-button>
      <el-button
        v-if="feedback.status !== 'closed'"
        type="danger"
        plain
        @click="handleClose"
        :loading="closing"
      >
        关闭反馈
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ChatDotRound, Edit } from '@element-plus/icons-vue'
import {
  replyFeedback,
  updateFeedbackStatus,
  getFeedbackTypeLabel,
  getFeedbackStatusLabel,
  getFeedbackStatusType,
  type UserFeedback,
  type ReplyFeedbackRequest
} from '@/api/feedback'

const props = defineProps<{
  feedback: UserFeedback
}>()

const emit = defineEmits<{
  success: []
  cancel: []
}>()

const formRef = ref<FormInstance>()
const submitting = ref(false)
const closing = ref(false)

const form = reactive<ReplyFeedbackRequest>({
  reply_content: ''
})

// Can reply if not closed
const canReply = computed(() => {
  return props.feedback.status !== 'closed'
})

// Validation rules
const rules: FormRules = {
  reply_content: [
    { required: true, message: '请输入回复内容', trigger: 'blur' },
    { min: 1, max: 2000, message: '回复内容长度在1-2000个字符之间', trigger: 'blur' }
  ]
}

async function handleSubmit() {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    return
  }

  submitting.value = true
  try {
    await replyFeedback(props.feedback.id, form)
    ElMessage.success('回复成功')
    emit('success')
  } catch (error) {
    console.error('Failed to reply feedback:', error)
    ElMessage.error('回复失败')
  } finally {
    submitting.value = false
  }
}

async function handleClose() {
  try {
    await ElMessageBox.confirm(
      '确定要关闭此反馈吗？关闭后将无法再进行回复。',
      '关闭反馈',
      {
        confirmButtonText: '确定关闭',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
  } catch {
    return
  }

  closing.value = true
  try {
    await updateFeedbackStatus(props.feedback.id, { status: 'closed' })
    ElMessage.success('反馈已关闭')
    emit('success')
  } catch (error) {
    console.error('Failed to close feedback:', error)
    ElMessage.error('关闭失败')
  } finally {
    closing.value = false
  }
}

function handleCancel() {
  emit('cancel')
}
</script>

<style scoped>
.feedback-reply-form {
  padding: 10px 0;
}

.summary {
  margin-bottom: 20px;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.content-text {
  white-space: pre-wrap;
  word-break: break-word;
  line-height: 1.6;
}

.image-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.feedback-image {
  width: 80px;
  height: 80px;
  border-radius: 4px;
  cursor: pointer;
}

.existing-reply {
  margin: 20px 0;
  padding: 15px;
  background: #f5f7fa;
  border-radius: 8px;
}

.reply-info {
  padding: 10px 0;
}

.reply-meta {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
  font-size: 13px;
}

.admin-name {
  color: #409eff;
  font-weight: 500;
}

.reply-time {
  color: #909399;
}

.reply-content {
  white-space: pre-wrap;
  word-break: break-word;
  line-height: 1.6;
  color: #303133;
}

.reply-form {
  margin-top: 20px;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 20px;
  padding-top: 20px;
  border-top: 1px solid #ebeef5;
}
</style>
