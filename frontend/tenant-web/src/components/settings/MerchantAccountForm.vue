<template>
  <el-dialog
    v-model="dialogVisible"
    :title="isEdit ? '编辑商户号' : '添加商户号'"
    width="700px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="120px"
      class="merchant-form"
    >
      <el-divider content-position="left">基本信息</el-divider>

      <el-form-item label="商户名称" prop="name">
        <el-input
          v-model="form.name"
          placeholder="请输入商户名称（便于识别）"
          maxlength="50"
          show-word-limit
        />
        <div class="form-tip">自定义名称，用于区分不同商户号</div>
      </el-form-item>

      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="AppID" prop="app_id">
            <el-input
              v-model="form.app_id"
              placeholder="请输入微信AppID"
              maxlength="50"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="商户号" prop="mch_id">
            <el-input
              v-model="form.mch_id"
              placeholder="请输入微信支付商户号"
              maxlength="50"
            />
          </el-form-item>
        </el-col>
      </el-row>

      <el-form-item label="权重" prop="weight">
        <el-input-number
          v-model="form.weight"
          :min="1"
          :max="100"
          :step="1"
          style="width: 200px"
        />
        <div class="form-tip">权重越高，被选中的概率越大（仅加权随机策略生效）</div>
      </el-form-item>

      <el-divider content-position="left">API密钥配置</el-divider>

      <el-form-item label="API密钥" prop="api_key">
        <el-input
          v-model="form.api_key"
          type="password"
          placeholder="请输入API密钥（V2）"
          maxlength="100"
          show-password
        />
        <div class="form-tip">微信支付商户平台设置的API密钥（32位）</div>
      </el-form-item>

      <el-form-item label="API V3密钥">
        <el-input
          v-model="form.api_key_v3"
          type="password"
          placeholder="请输入API V3密钥（可选）"
          maxlength="100"
          show-password
        />
        <div class="form-tip">用于新版接口（如商家转账），可选配置</div>
      </el-form-item>

      <el-divider content-position="left">证书配置</el-divider>

      <el-form-item label="证书序列号">
        <el-input
          v-model="form.serial_no"
          placeholder="请输入证书序列号"
          maxlength="100"
        />
        <div class="form-tip">商户API证书序列号，在商户平台「账户中心」-「API安全」中查看</div>
      </el-form-item>

      <el-form-item label="商户私钥">
        <div class="cert-upload-area">
          <el-upload
            :show-file-list="false"
            :before-upload="handlePrivateKeyUpload"
            accept=".pem"
          >
            <el-button size="small">上传私钥文件</el-button>
          </el-upload>
          <span v-if="form.has_private_key || form.private_key" class="cert-status success">
            <el-icon><Check /></el-icon> 已配置
          </span>
        </div>
        <el-input
          v-model="form.private_key"
          type="textarea"
          :rows="4"
          placeholder="请上传或粘贴商户私钥内容（apiclient_key.pem）"
        />
        <div class="form-tip">商户API证书私钥，用于接口签名</div>
      </el-form-item>

      <el-form-item label="商户证书">
        <div class="cert-upload-area">
          <el-upload
            :show-file-list="false"
            :before-upload="handleCertificateUpload"
            accept=".pem"
          >
            <el-button size="small">上传证书文件</el-button>
          </el-upload>
          <span v-if="form.has_certificate || form.certificate" class="cert-status success">
            <el-icon><Check /></el-icon> 已配置
          </span>
        </div>
        <el-input
          v-model="form.certificate"
          type="textarea"
          :rows="4"
          placeholder="请上传或粘贴商户证书内容（apiclient_cert.pem）"
        />
        <div class="form-tip">商户API证书，用于双向认证</div>
      </el-form-item>

      <el-divider content-position="left">回调配置</el-divider>

      <el-form-item label="支付回调地址">
        <el-input
          v-model="form.notify_url"
          placeholder="请输入支付结果回调地址"
          maxlength="500"
        />
        <div class="form-tip">微信支付结果通知回调地址，需要外网可访问。留空则使用系统默认地址</div>
      </el-form-item>

      <el-form-item label="启用状态">
        <el-switch v-model="form.enabled" />
        <span class="form-tip inline-tip">关闭后该商户号将不参与支付路由</span>
      </el-form-item>
    </el-form>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitLoading">
          {{ isEdit ? '保存' : '添加' }}
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Check } from '@element-plus/icons-vue'
import type { FormInstance, FormRules, UploadRawFile } from 'element-plus'
import type { MerchantAccount, CreateMerchantAccountRequest, UpdateMerchantAccountRequest } from '@/api/merchantAccount'

const props = defineProps<{
  visible: boolean
  merchant: MerchantAccount | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'submit', data: CreateMerchantAccountRequest | UpdateMerchantAccountRequest, isEdit: boolean): void
}>()

const formRef = ref<FormInstance>()
const submitLoading = ref(false)

const form = reactive({
  name: '',
  app_id: '',
  mch_id: '',
  api_key: '',
  api_key_v3: '',
  serial_no: '',
  private_key: '',
  certificate: '',
  notify_url: '',
  weight: 1,
  enabled: true,
  has_private_key: false,
  has_certificate: false
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入商户名称', trigger: 'blur' },
    { min: 2, max: 50, message: '名称长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  app_id: [
    { required: true, message: '请输入AppID', trigger: 'blur' }
  ],
  mch_id: [
    { required: true, message: '请输入商户号', trigger: 'blur' }
  ],
  api_key: [
    { required: true, message: '请输入API密钥', trigger: 'blur' },
    { min: 32, max: 32, message: 'API密钥长度应为32位', trigger: 'blur' }
  ],
  weight: [
    { required: true, message: '请输入权重', trigger: 'blur' }
  ]
}

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const isEdit = computed(() => !!props.merchant)

// Watch for merchant changes to populate form
watch(() => props.merchant, (merchant) => {
  if (merchant) {
    form.name = merchant.name
    form.app_id = merchant.app_id
    form.mch_id = merchant.mch_id
    form.api_key = '' // Don't show existing key
    form.api_key_v3 = ''
    form.serial_no = merchant.serial_no || ''
    form.private_key = ''
    form.certificate = ''
    form.notify_url = merchant.notify_url || ''
    form.weight = merchant.weight
    form.enabled = merchant.enabled
    form.has_private_key = merchant.has_private_key || false
    form.has_certificate = merchant.has_certificate || false
  } else {
    resetForm()
  }
}, { immediate: true })

function resetForm() {
  form.name = ''
  form.app_id = ''
  form.mch_id = ''
  form.api_key = ''
  form.api_key_v3 = ''
  form.serial_no = ''
  form.private_key = ''
  form.certificate = ''
  form.notify_url = ''
  form.weight = 1
  form.enabled = true
  form.has_private_key = false
  form.has_certificate = false
  formRef.value?.resetFields()
}

function handleClose() {
  resetForm()
  emit('update:visible', false)
}

// Handle private key file upload
function handlePrivateKeyUpload(file: UploadRawFile) {
  const reader = new FileReader()
  reader.onload = (e) => {
    const content = e.target?.result as string
    form.private_key = content
    form.has_private_key = true
    ElMessage.success('私钥文件已读取')
  }
  reader.onerror = () => {
    ElMessage.error('文件读取失败')
  }
  reader.readAsText(file)
  return false
}

// Handle certificate file upload
function handleCertificateUpload(file: UploadRawFile) {
  const reader = new FileReader()
  reader.onload = (e) => {
    const content = e.target?.result as string
    form.certificate = content
    form.has_certificate = true
    ElMessage.success('证书文件已读取')
  }
  reader.onerror = () => {
    ElMessage.error('文件读取失败')
  }
  reader.readAsText(file)
  return false
}

async function handleSubmit() {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    return
  }

  submitLoading.value = true
  try {
    if (isEdit.value) {
      // Update - only send changed fields
      const data: UpdateMerchantAccountRequest = {
        name: form.name,
        app_id: form.app_id,
        mch_id: form.mch_id,
        weight: form.weight,
        notify_url: form.notify_url || undefined
      }
      // Only include sensitive fields if they were changed
      if (form.api_key) data.api_key = form.api_key
      if (form.api_key_v3) data.api_key_v3 = form.api_key_v3
      if (form.serial_no) data.serial_no = form.serial_no
      if (form.private_key) data.private_key = form.private_key
      if (form.certificate) data.certificate = form.certificate
      
      emit('submit', data, true)
    } else {
      // Create
      const data: CreateMerchantAccountRequest = {
        name: form.name,
        app_id: form.app_id,
        mch_id: form.mch_id,
        api_key: form.api_key,
        weight: form.weight,
        enabled: form.enabled
      }
      if (form.api_key_v3) data.api_key_v3 = form.api_key_v3
      if (form.serial_no) data.serial_no = form.serial_no
      if (form.private_key) data.private_key = form.private_key
      if (form.certificate) data.certificate = form.certificate
      if (form.notify_url) data.notify_url = form.notify_url
      
      emit('submit', data, false)
    }
  } finally {
    submitLoading.value = false
  }
}

// Expose method to close dialog after successful submit
defineExpose({
  close: handleClose,
  setLoading: (loading: boolean) => { submitLoading.value = loading }
})
</script>

<style scoped>
.merchant-form {
  padding: 0 20px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.4;
}

.inline-tip {
  margin-left: 12px;
  margin-top: 0;
}

.cert-upload-area {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}

.cert-status {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
}

.cert-status.success {
  color: #67c23a;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

:deep(.el-divider__text) {
  font-weight: 500;
  color: #303133;
}
</style>
