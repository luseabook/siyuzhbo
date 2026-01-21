<template>
  <div class="agreement-config">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>协议管理</span>
          <el-button type="primary" @click="handleSave" :loading="saving">保存配置</el-button>
        </div>
      </template>

      <el-tabs v-model="activeTab" class="agreement-tabs">
        <!-- User Agreement Tab -->
        <el-tab-pane label="用户协议" name="user">
          <div class="tab-content">
            <div class="editor-header">
              <span class="editor-title">用户服务协议</span>
              <div class="editor-actions">
                <el-button size="small" @click="previewAgreement('user')">
                  <el-icon><View /></el-icon>
                  预览
                </el-button>
                <el-button size="small" @click="clearContent('user')">
                  <el-icon><Delete /></el-icon>
                  清空
                </el-button>
              </div>
            </div>
            <div class="editor-tip">
              用户在注册、登录时需要同意的服务协议，支持HTML格式
            </div>
            <div class="editor-container">
              <el-input
                v-model="form.user_agreement"
                type="textarea"
                :rows="20"
                placeholder="请输入用户服务协议内容，支持HTML格式..."
                class="agreement-editor"
              />
            </div>
          </div>
        </el-tab-pane>

        <!-- Privacy Policy Tab -->
        <el-tab-pane label="隐私政策" name="privacy">
          <div class="tab-content">
            <div class="editor-header">
              <span class="editor-title">隐私政策</span>
              <div class="editor-actions">
                <el-button size="small" @click="previewAgreement('privacy')">
                  <el-icon><View /></el-icon>
                  预览
                </el-button>
                <el-button size="small" @click="clearContent('privacy')">
                  <el-icon><Delete /></el-icon>
                  清空
                </el-button>
              </div>
            </div>
            <div class="editor-tip">
              用户隐私保护政策，说明如何收集、使用和保护用户数据，支持HTML格式
            </div>
            <div class="editor-container">
              <el-input
                v-model="form.privacy_policy"
                type="textarea"
                :rows="20"
                placeholder="请输入隐私政策内容，支持HTML格式..."
                class="agreement-editor"
              />
            </div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- Preview Dialog -->
    <el-dialog
      v-model="previewVisible"
      :title="previewTitle"
      width="800px"
      class="preview-dialog"
    >
      <div class="preview-content" v-html="previewContent"></div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { View, Delete } from '@element-plus/icons-vue'
import {
  getAgreementConfig,
  updateAgreementConfig,
  type AgreementConfig
} from '@/api/agreement'

const loading = ref(false)
const saving = ref(false)
const activeTab = ref('user')

const form = reactive<Partial<AgreementConfig>>({
  user_agreement: '',
  privacy_policy: ''
})

// Preview state
const previewVisible = ref(false)
const previewTitle = ref('')
const previewContent = ref('')

// Load agreement config
async function loadConfig() {
  loading.value = true
  try {
    const res = await getAgreementConfig()
    if (res.config) {
      form.user_agreement = res.config.user_agreement || ''
      form.privacy_policy = res.config.privacy_policy || ''
    }
  } catch (error) {
    console.error('Failed to load agreement config:', error)
    ElMessage.warning('协议配置加载失败，使用默认值')
  } finally {
    loading.value = false
  }
}

// Save agreement config
async function handleSave() {
  saving.value = true
  try {
    await updateAgreementConfig({
      user_agreement: form.user_agreement,
      privacy_policy: form.privacy_policy
    })
    ElMessage.success('协议配置保存成功')
  } catch (error) {
    console.error('Failed to save agreement config:', error)
    ElMessage.error('保存失败，请稍后重试')
  } finally {
    saving.value = false
  }
}

// Preview agreement content
function previewAgreement(type: 'user' | 'privacy') {
  if (type === 'user') {
    previewTitle.value = '用户服务协议预览'
    previewContent.value = form.user_agreement || '<p style="color: #999; text-align: center;">暂无内容</p>'
  } else {
    previewTitle.value = '隐私政策预览'
    previewContent.value = form.privacy_policy || '<p style="color: #999; text-align: center;">暂无内容</p>'
  }
  previewVisible.value = true
}

// Clear content
async function clearContent(type: 'user' | 'privacy') {
  const title = type === 'user' ? '用户服务协议' : '隐私政策'
  
  try {
    await ElMessageBox.confirm(
      `确定要清空${title}内容吗？此操作不可恢复。`,
      '确认清空',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    if (type === 'user') {
      form.user_agreement = ''
    } else {
      form.privacy_policy = ''
    }
    ElMessage.success(`${title}内容已清空`)
  } catch {
    // User cancelled
  }
}

onMounted(() => {
  loadConfig()
})
</script>

<style scoped>
.agreement-config {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.agreement-tabs {
  margin-top: -10px;
}

.tab-content {
  padding: 10px 0;
}

.editor-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.editor-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
}

.editor-actions {
  display: flex;
  gap: 8px;
}

.editor-tip {
  font-size: 13px;
  color: #909399;
  margin-bottom: 12px;
  line-height: 1.5;
}

.editor-container {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  overflow: hidden;
}

.agreement-editor :deep(textarea) {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', 'Consolas', monospace;
  font-size: 13px;
  line-height: 1.6;
  border: none;
  resize: none;
}

.agreement-editor :deep(.el-textarea__inner) {
  border: none;
  box-shadow: none;
}

/* Preview Dialog */
.preview-dialog :deep(.el-dialog__body) {
  max-height: 60vh;
  overflow-y: auto;
}

.preview-content {
  padding: 20px;
  line-height: 1.8;
  font-size: 14px;
  color: #303133;
}

.preview-content :deep(h1),
.preview-content :deep(h2),
.preview-content :deep(h3),
.preview-content :deep(h4) {
  margin: 16px 0 8px;
  font-weight: 600;
}

.preview-content :deep(p) {
  margin: 8px 0;
}

.preview-content :deep(ul),
.preview-content :deep(ol) {
  padding-left: 20px;
  margin: 8px 0;
}

.preview-content :deep(li) {
  margin: 4px 0;
}

.preview-content :deep(a) {
  color: #409eff;
  text-decoration: none;
}

.preview-content :deep(a:hover) {
  text-decoration: underline;
}
</style>
