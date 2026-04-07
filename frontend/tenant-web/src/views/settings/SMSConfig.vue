<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listSMSConfigs, createSMSConfig, updateSMSConfig, deleteSMSConfig, type SMSChannelConfig } from '@/api/points'

const loading = ref(false)
const configs = ref<SMSChannelConfig[]>([])
const dialogVisible = ref(false)
const editingId = ref('')

const providerOptions = [
  { label: '阿里云', value: 'aliyun' },
  { label: '腾讯云', value: 'tencent' },
  { label: '华为云', value: 'huawei' }
]

const form = reactive<Partial<SMSChannelConfig>>({
  provider: 'aliyun',
  access_key: '',
  secret_key: '',
  sign_name: '',
  region: '',
  sdk_app_id: '',
  is_enabled: true,
  is_primary: false
})

const resetForm = () => {
  Object.assign(form, {
    provider: 'aliyun',
    access_key: '',
    secret_key: '',
    sign_name: '',
    region: '',
    sdk_app_id: '',
    is_enabled: true,
    is_primary: false
  })
  editingId.value = ''
}

const fetchData = async () => {
  loading.value = true
  try {
    const res = await listSMSConfigs()
    configs.value = (res as any).data || res || []
  } catch {
    ElMessage.error('加载短信配置失败')
  } finally {
    loading.value = false
  }
}

const handleAdd = () => {
  resetForm()
  dialogVisible.value = true
}

const handleEdit = (row: SMSChannelConfig) => {
  editingId.value = row.id
  Object.assign(form, row)
  dialogVisible.value = true
}

const handleDelete = async (row: SMSChannelConfig) => {
  await ElMessageBox.confirm('确定删除该短信通道？', '提示', { type: 'warning' })
  try {
    await deleteSMSConfig(row.id)
    ElMessage.success('删除成功')
    fetchData()
  } catch {
    ElMessage.error('删除失败')
  }
}

const handleSubmit = async () => {
  try {
    if (editingId.value) {
      await updateSMSConfig(editingId.value, form)
      ElMessage.success('更新成功')
    } else {
      await createSMSConfig(form)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchData()
  } catch {
    ElMessage.error('操作失败')
  }
}

const getProviderLabel = (val: string) => {
  return providerOptions.find(o => o.value === val)?.label || val
}

onMounted(fetchData)
</script>

<template>
  <div class="sms-config">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span class="title">短信通道配置</span>
          <el-button type="primary" @click="handleAdd">添加通道</el-button>
        </div>
      </template>

      <el-table :data="configs" v-loading="loading" stripe>
        <el-table-column label="服务商" width="120">
          <template #default="{ row }">
            {{ getProviderLabel(row.provider) }}
          </template>
        </el-table-column>
        <el-table-column prop="sign_name" label="签名" width="150" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.is_enabled ? 'success' : 'info'" size="small">
              {{ row.is_enabled ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="主通道" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.is_primary" type="warning" size="small">主通道</el-tag>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="access_key" label="AccessKey" min-width="200">
          <template #default="{ row }">
            {{ row.access_key ? row.access_key.substring(0, 8) + '****' : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑短信通道' : '添加短信通道'" width="550px" destroy-on-close>
      <el-form :model="form" label-width="120px">
        <el-form-item label="服务商" required>
          <el-select v-model="form.provider" style="width: 100%">
            <el-option v-for="opt in providerOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="AccessKey" required>
          <el-input v-model="form.access_key" placeholder="AccessKey ID" />
        </el-form-item>
        <el-form-item label="SecretKey" required>
          <el-input v-model="form.secret_key" type="password" show-password placeholder="AccessKey Secret" />
        </el-form-item>
        <el-form-item label="签名">
          <el-input v-model="form.sign_name" placeholder="短信签名" />
        </el-form-item>
        <el-form-item v-if="form.provider === 'tencent' || form.provider === 'huawei'" label="区域">
          <el-input v-model="form.region" placeholder="例如：ap-guangzhou" />
        </el-form-item>
        <el-form-item v-if="form.provider === 'tencent'" label="SDK AppID">
          <el-input v-model="form.sdk_app_id" placeholder="腾讯云 SDK AppID" />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="form.is_enabled" />
        </el-form-item>
        <el-form-item label="设为主通道">
          <el-switch v-model="form.is_primary" />
          <span style="margin-left: 8px; color: #909399; font-size: 12px">仅一个通道可为主通道</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.sms-config {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.card-header .title {
  font-size: 16px;
  font-weight: 600;
}
.text-muted {
  color: #c0c4cc;
}
</style>
