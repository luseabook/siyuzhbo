<template>
  <div class="newcomer-page">
    <div class="page-header">
      <div>
        <h2>新人专享</h2>
        <p class="page-desc">配置新用户注册后自动赠送的优惠券、折扣或赠品</p>
      </div>
      <el-button type="primary" @click="openDialog()">新建福利</el-button>
    </div>

    <el-card shadow="never">
      <el-table :data="list" v-loading="loading" stripe>
        <el-table-column prop="name" label="福利名称" min-width="160" />
        <el-table-column prop="type" label="类型" width="100">
          <template #default="{ row }">{{ typeMap[row.type] || row.type }}</template>
        </el-table-column>
        <el-table-column prop="valid_days" label="有效天数" width="90" />
        <el-table-column prop="is_enabled" label="状态" width="80">
          <template #default="{ row }">
            <el-switch v-model="row.is_enabled" @change="toggleStatus(row)" />
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="170">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="openDialog(row)">编辑</el-button>
            <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 新建/编辑 -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑福利' : '新建福利'" width="500px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="福利名称" required>
          <el-input v-model="form.name" placeholder="如：新人专享 10 元优惠券" />
        </el-form-item>
        <el-form-item label="福利类型" required>
          <el-select v-model="form.type" style="width: 100%">
            <el-option label="赠送优惠券" value="coupon" />
            <el-option label="专享折扣" value="discount" />
            <el-option label="赠品" value="gift" />
          </el-select>
        </el-form-item>
        <el-form-item label="有效天数">
          <el-input-number v-model="form.valid_days" :min="1" :max="365" /> <span style="margin-left: 8px; color: #909399">天</span>
        </el-form-item>
        <el-form-item label="是否启用">
          <el-switch v-model="form.is_enabled" />
        </el-form-item>

        <!-- 优惠券配置 -->
        <template v-if="form.type === 'coupon'">
          <el-form-item label="优惠券面额">
            <el-input-number v-model="config.coupon_amount" :min="0" :precision="2" /> 元
          </el-form-item>
          <el-form-item label="最低使用">
            <el-input-number v-model="config.min_amount" :min="0" :precision="2" /> 元
          </el-form-item>
        </template>

        <!-- 折扣配置 -->
        <template v-if="form.type === 'discount'">
          <el-form-item label="折扣率">
            <el-input-number v-model="config.discount_rate" :min="0.1" :max="0.99" :step="0.05" :precision="2" /> (如 0.9 = 9折)
          </el-form-item>
        </template>

        <!-- 赠品配置 -->
        <template v-if="form.type === 'gift'">
          <el-form-item label="赠品名称">
            <el-input v-model="config.gift_name" placeholder="赠品名称" />
          </el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '@/api/request'

const loading = ref(false)
const submitting = ref(false)
const list = ref<any[]>([])
const dialogVisible = ref(false)
const editingId = ref('')
const form = ref({ name: '', type: 'coupon', valid_days: 7, is_enabled: true })
const config = ref<any>({ coupon_amount: 10, min_amount: 0, discount_rate: 0.9, gift_name: '' })

const typeMap: Record<string, string> = { coupon: '赠送优惠券', discount: '专享折扣', gift: '赠品' }

function formatDate(dateStr: string) {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

function openDialog(row?: any) {
  if (row) {
    editingId.value = row.id
    form.value = { name: row.name, type: row.type, valid_days: row.valid_days, is_enabled: row.is_enabled }
    try { config.value = typeof row.config === 'string' ? JSON.parse(row.config) : row.config || {} } catch { config.value = {} }
  } else {
    editingId.value = ''
    form.value = { name: '', type: 'coupon', valid_days: 7, is_enabled: true }
    config.value = { coupon_amount: 10, min_amount: 0, discount_rate: 0.9, gift_name: '' }
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!form.value.name) { ElMessage.warning('请输入名称'); return }
  submitting.value = true
  try {
    const payload = { ...form.value, config: JSON.stringify(config.value) }
    if (editingId.value) {
      await request.put(`/operator/newcomer-benefits/${editingId.value}`, payload)
      ElMessage.success('已更新')
    } else {
      await request.post('/operator/newcomer-benefits', payload)
      ElMessage.success('已创建')
    }
    dialogVisible.value = false
    loadList()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '操作失败')
  } finally { submitting.value = false }
}

async function toggleStatus(row: any) {
  try {
    await request.put(`/operator/newcomer-benefits/${row.id}/status`, { is_enabled: row.is_enabled })
    ElMessage.success('状态已更新')
  } catch (e: any) {
    row.is_enabled = !row.is_enabled
    ElMessage.error(e.response?.data?.error || '操作失败')
  }
}

async function handleDelete(row: any) {
  try {
    await ElMessageBox.confirm(`确定删除「${row.name}」？`, '删除', { type: 'warning' })
    await request.delete(`/operator/newcomer-benefits/${row.id}`)
    ElMessage.success('已删除')
    loadList()
  } catch { /* cancel */ }
}

async function loadList() {
  loading.value = true
  try {
    const res = await request.get<any, any[]>('/operator/newcomer-benefits')
    list.value = res || []
  } catch { list.value = [] }
  finally { loading.value = false }
}

onMounted(() => loadList())
</script>

<style scoped lang="scss">
.newcomer-page { padding: 20px; }
.page-header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 20px;
  h2 { margin: 0 0 4px; } .page-desc { margin: 0; font-size: 13px; color: #909399; } }
</style>
