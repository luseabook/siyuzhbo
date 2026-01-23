<template>
  <el-dialog
    v-model="dialogVisible"
    :title="isEdit ? '编辑汇付商户号' : '添加汇付商户号'"
    width="700px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="130px"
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
          <el-form-item label="系统号" prop="sys_id">
            <el-input
              v-model="form.sys_id"
              placeholder="请输入系统号"
              maxlength="50"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="产品号" prop="product_id">
            <el-input
              v-model="form.product_id"
              placeholder="请输入产品号"
              maxlength="50"
            />
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="商户号" prop="huifu_id">
            <el-input
              v-model="form.huifu_id"
              placeholder="请输入汇付商户号"
              maxlength="50"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="小程序AppID" prop="sub_appid">
            <el-input
              v-model="form.sub_appid"
              placeholder="请输入微信小程序AppID"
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
        <div class="form-tip">权重越高，被选中的概率越大</div>
      </el-form-item>

      <el-divider content-position="left">密钥配置</el-divider>

      <el-form-item label="商户私钥" prop="private_key">
        <div class="cert-upload-area">
          <el-upload
            :show-file-list="false"
            :before-upload="handlePrivateKeyUpload"
            accept=".pem,.txt"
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
          placeholder="请上传或粘贴商户私钥内容"
        />
        <div class="form-tip">汇付天下分配的商户私钥</div>
      </el-form-item>

      <el-form-item label="汇付公钥" prop="public_key">
        <div class="cert-upload-area">
          <el-upload
            :show-file-list="false"
            :before-upload="handlePublicKeyUpload"
            accept=".pem,.txt"
          >
            <el-button size="small">上传公钥文件</el-button>
          </el-upload>
          <span v-if="form.has_public_key || form.public_key" class="cert-status success">
            <el-icon><Check /></el-icon> 已配置
          </span>
        </div>
        <el-input
          v-model="form.public_key"
          type="textarea"
          :rows="4"
          placeholder="请上传或粘贴汇付公钥内容"
        />
        <div class="form-tip">汇付天下平台公钥</div>
      </el-form-item>

      <el-divider content-position="left">回调配置</el-divider>

      <el-form-item label="异步通知地址">
        <el-input
          v-model="form.notify_url"
          placeholder="请输入支付结果异步通知地址"
          maxlength="500"
        />
        <div class="form-tip">汇付天下支付结果通知地址，需要外网可访问。留空则使用系统默认地址</div>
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
import type { HuifuMerchantAccount, CreateHuifuMerchantRequest, UpdateHuifuMerchantRequest } from '@/api/merchantAccount'

const props = defineProps<{
  visible: boolean
  merchant: HuifuMerchantAccount | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'submit', data: CreateHuifuMerchantRequest | UpdateHuifuMerchantRequest, isEdit: boolean): void
}>()

const formRef = ref<FormInstance>()
const submitLoading = ref(false)

const form = reactive({
  name: '',
  sys_id: '',
  product_id: '',
  huifu_id: '',
  sub_appid: '',
  private_key: '',
  public_key: '',
  notify_url: '',
  weight: 1,
  enabled: true,
  has_private_key: false,
  has_public_key: false
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入商户名称', trigger: 'blur' },
    { min: 2, max: 50, message: '名称长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  sys_id: [{ required: true, message: '请输入系统号', trigger: 'blur' }],
  product_id: [{ required: true, message: '请输入产品号', trigger: 'blur' }],
  huifu_id: [{ required: true, message: '请输入商户号', trigger: 'blur' }],
  sub_appid: [{ required: true, message: '请输入小程序AppID', trigger: 'blur' }],
  weight: [{ required: true, message: '请输入权重', trigger: 'blur' }]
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
    form.sys_id = merchant.sys_id
    form.product_id = merchant.product_id
    form.huifu_id = merchant.huifu_id
    form.huifu_id = merchant.huifu_id
    form.sub_appid = merchant.sub_appid
    form.private_key = merchant.private_key || ''
    form.public_key = merchant.public_key || ''
    form.notify_url = merchant.notify_url || ''
    form.weight = merchant.weight
    form.enabled = merchant.enabled
    form.has_private_key = merchant.has_private_key || false
    form.has_public_key = merchant.has_public_key || false
  } else {
    resetForm()
  }
}, { immediate: true })

function resetForm() {
  form.name = ''
  form.sys_id = ''
  form.product_id = ''
  form.huifu_id = ''
  form.sub_appid = ''
  form.private_key = ''
  form.public_key = ''
  form.notify_url = ''
  form.weight = 1
  form.enabled = true
  form.has_private_key = false
  form.has_public_key = false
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

// Handle public key file upload
function handlePublicKeyUpload(file: UploadRawFile) {
  const reader = new FileReader()
  reader.onload = (e) => {
    const content = e.target?.result as string
    form.public_key = content
    form.has_public_key = true
    ElMessage.success('公钥文件已读取')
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
    
    // Check keys
    if (!isEdit.value) {
      if (!form.private_key) {
        ElMessage.warning('请配置商户私钥')
        return
      }
      if (!form.public_key) {
        ElMessage.warning('请配置汇付公钥')
        return
      }
    }
  } catch {
    return
  }

  submitLoading.value = true
  try {
    if (isEdit.value) {
      // Update - only send changed fields
      const data: UpdateHuifuMerchantRequest = {
        name: form.name,
        sys_id: form.sys_id,
        product_id: form.product_id,
        huifu_id: form.huifu_id,
        sub_appid: form.sub_appid,
        weight: form.weight,
        notify_url: form.notify_url || undefined
      }
      // Only include sensitive fields if they were changed
      if (form.private_key) data.private_key = form.private_key
      if (form.public_key) data.public_key = form.public_key
      
      emit('submit', data, true)
    } else {
      // Create
      const data: CreateHuifuMerchantRequest = {
        name: form.name,
        sys_id: form.sys_id,
        product_id: form.product_id,
        huifu_id: form.huifu_id,
        sub_appid: form.sub_appid,
        private_key: form.private_key,
        public_key: form.public_key,
        weight: form.weight,
        enabled: form.enabled,
        notify_url: form.notify_url || undefined
      }
      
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
