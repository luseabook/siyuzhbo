<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { waybillApi } from '@/api/advanced'

const loading = ref(false)
const dialogVisible = ref(false)
const items = ref<any[]>([])

const form = reactive({
  provider: 'kuaidi100', app_key: '', app_secret: '', customer: '',
  is_enabled: true, is_primary: false,
  sender_name: '', sender_phone: '', sender_province: '', sender_city: '', sender_district: '', sender_address: ''
})

const resetForm = () => {
  Object.assign(form, {
    provider: 'kuaidi100', app_key: '', app_secret: '', customer: '',
    is_enabled: true, is_primary: false,
    sender_name: '', sender_phone: '', sender_province: '', sender_city: '', sender_district: '', sender_address: ''
  })
}

const providerLabels: Record<string, string> = { kuaidi100: '快递100', kdniao: '快递鸟', cainiao: '菜鸟' }

const fetchList = async () => {
  loading.value = true
  try {
    const res = await waybillApi.list()
    items.value = (res as any).data || []
  } catch { ElMessage.error('加载失败') }
  finally { loading.value = false }
}

const handleAdd = () => { resetForm(); dialogVisible.value = true }

const handleDelete = async (row: any) => {
  await ElMessageBox.confirm(`删除面单配置「${providerLabels[row.provider] || row.provider}」？`, '提示', { type: 'warning' })
  try { await waybillApi.delete(row.id); ElMessage.success('删除成功'); fetchList() } catch { ElMessage.error('删除失败') }
}

const handleSubmit = async () => {
  if (!form.app_key) { ElMessage.warning('请输入AppKey'); return }
  try {
    await waybillApi.save(form)
    ElMessage.success('保存成功'); dialogVisible.value = false; fetchList()
  } catch { ElMessage.error('保存失败') }
}

onMounted(fetchList)
</script>

<template>
  <div style="padding: 20px">
    <el-card shadow="never">
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center">
          <span>电子面单配置</span>
          <el-button type="primary" @click="handleAdd">添加通道</el-button>
        </div>
      </template>
      <el-alert type="info" :closable="false" style="margin-bottom: 16px">
        配置电子面单后，发货时可一键打印快递面单。支持快递100、快递鸟、菜鸟等主流平台。
      </el-alert>
      <el-table :data="items" v-loading="loading" stripe>
        <el-table-column label="服务商" width="120"><template #default="{ row }">{{ providerLabels[row.provider] || row.provider }}</template></el-table-column>
        <el-table-column prop="app_key" label="AppKey" min-width="180" show-overflow-tooltip />
        <el-table-column prop="sender_name" label="寄件人" width="100" />
        <el-table-column prop="sender_phone" label="寄件电话" width="130" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.is_enabled ? 'success' : 'info'" size="small">{{ row.is_enabled ? '启用' : '停用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="默认" width="70">
          <template #default="{ row }"><el-tag v-if="row.is_primary" type="warning" size="small">默认</el-tag></template>
        </el-table-column>
        <el-table-column label="操作" width="80" fixed="right">
          <template #default="{ row }">
            <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" title="添加面单通道" width="600px" destroy-on-close>
      <el-form :model="form" label-width="100px">
        <el-form-item label="服务商" required>
          <el-select v-model="form.provider" style="width: 100%">
            <el-option label="快递100" value="kuaidi100" /><el-option label="快递鸟" value="kdniao" /><el-option label="菜鸟" value="cainiao" />
          </el-select>
        </el-form-item>
        <el-form-item label="AppKey" required><el-input v-model="form.app_key" /></el-form-item>
        <el-form-item label="AppSecret"><el-input v-model="form.app_secret" type="password" show-password /></el-form-item>
        <el-form-item label="Customer"><el-input v-model="form.customer" placeholder="部分平台需要" /></el-form-item>
        <el-divider>寄件人信息</el-divider>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="寄件人"><el-input v-model="form.sender_name" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="电话"><el-input v-model="form.sender_phone" /></el-form-item></el-col>
        </el-row>
        <el-row :gutter="12">
          <el-col :span="8"><el-form-item label="省"><el-input v-model="form.sender_province" /></el-form-item></el-col>
          <el-col :span="8"><el-form-item label="市"><el-input v-model="form.sender_city" /></el-form-item></el-col>
          <el-col :span="8"><el-form-item label="区"><el-input v-model="form.sender_district" /></el-form-item></el-col>
        </el-row>
        <el-form-item label="详细地址"><el-input v-model="form.sender_address" type="textarea" :rows="2" /></el-form-item>
        <el-form-item label="是否启用"><el-switch v-model="form.is_enabled" /></el-form-item>
        <el-form-item label="设为默认"><el-switch v-model="form.is_primary" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
