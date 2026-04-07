<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { bargainApi } from '@/api/advanced'

const loading = ref(false)
const dialogVisible = ref(false)
const editingId = ref('')
const items = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const statusFilter = ref('')

const form = reactive({
  product_id: '', product_name: '', product_image: '',
  original_price: 0, min_price: 0, bargain_count: 5,
  per_bargain_min: 0.01, per_bargain_max: 5, stock: 100,
  limit_per_user: 1, status: 'draft', start_time: '', end_time: ''
})

const resetForm = () => {
  Object.assign(form, {
    product_id: '', product_name: '', product_image: '',
    original_price: 0, min_price: 0, bargain_count: 5,
    per_bargain_min: 0.01, per_bargain_max: 5, stock: 100,
    limit_per_user: 1, status: 'draft', start_time: '', end_time: ''
  })
  editingId.value = ''
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await bargainApi.list({ status: statusFilter.value, page: page.value, page_size: 20 })
    const data = (res as any).data || res
    items.value = data.items || []
    total.value = data.total || 0
  } catch { ElMessage.error('加载失败') }
  finally { loading.value = false }
}

const handleAdd = () => { resetForm(); dialogVisible.value = true }
const handleEdit = (row: any) => { editingId.value = row.id; Object.assign(form, row); dialogVisible.value = true }

const handleDelete = async (row: any) => {
  await ElMessageBox.confirm(`删除砍价活动「${row.product_name}」？`, '提示', { type: 'warning' })
  try { await bargainApi.delete(row.id); ElMessage.success('删除成功'); fetchList() }
  catch { ElMessage.error('删除失败') }
}

const handleSubmit = async () => {
  if (!form.product_name) { ElMessage.warning('商品名称必填'); return }
  try {
    if (editingId.value) { await bargainApi.update(editingId.value, form); ElMessage.success('更新成功') }
    else { await bargainApi.create(form); ElMessage.success('创建成功') }
    dialogVisible.value = false; fetchList()
  } catch { ElMessage.error('操作失败') }
}

onMounted(fetchList)
</script>

<template>
  <div style="padding: 20px">
    <el-card shadow="never">
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center">
          <span>砍价活动</span>
          <div>
            <el-select v-model="statusFilter" placeholder="状态" clearable @change="fetchList" style="width: 120px; margin-right: 12px">
              <el-option label="草稿" value="draft" /><el-option label="进行中" value="active" /><el-option label="已结束" value="ended" />
            </el-select>
            <el-button type="primary" @click="handleAdd">创建活动</el-button>
          </div>
        </div>
      </template>
      <el-table :data="items" v-loading="loading" stripe>
        <el-table-column prop="product_name" label="商品名称" min-width="150" />
        <el-table-column label="原价" width="100"><template #default="{ row }">¥{{ row.original_price }}</template></el-table-column>
        <el-table-column label="底价" width="100"><template #default="{ row }">¥{{ row.min_price }}</template></el-table-column>
        <el-table-column prop="bargain_count" label="需砍次数" width="90" />
        <el-table-column label="库存/已售" width="100"><template #default="{ row }">{{ row.stock }}/{{ row.sold_count }}</template></el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : row.status === 'ended' ? 'info' : 'warning'" size="small">
              {{ { draft: '草稿', active: '进行中', ended: '已结束' }[row.status as string] }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div style="display: flex; justify-content: flex-end; margin-top: 16px">
        <el-pagination :current-page="page" :page-size="20" :total="total" layout="total, prev, pager, next" @current-change="(p: number) => { page = p; fetchList() }" />
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑砍价' : '创建砍价'" width="600px" destroy-on-close>
      <el-form :model="form" label-width="110px">
        <el-form-item label="商品名称" required><el-input v-model="form.product_name" /></el-form-item>
        <el-form-item label="商品图片"><el-input v-model="form.product_image" placeholder="图片URL" /></el-form-item>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="原价"><el-input-number v-model="form.original_price" :min="0" :precision="2" style="width:100%" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="底价"><el-input-number v-model="form.min_price" :min="0" :precision="2" style="width:100%" /></el-form-item></el-col>
        </el-row>
        <el-row :gutter="12">
          <el-col :span="8"><el-form-item label="砍价次数"><el-input-number v-model="form.bargain_count" :min="1" style="width:100%" /></el-form-item></el-col>
          <el-col :span="8"><el-form-item label="每刀最低"><el-input-number v-model="form.per_bargain_min" :min="0.01" :precision="2" style="width:100%" /></el-form-item></el-col>
          <el-col :span="8"><el-form-item label="每刀最高"><el-input-number v-model="form.per_bargain_max" :min="0.01" :precision="2" style="width:100%" /></el-form-item></el-col>
        </el-row>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="库存"><el-input-number v-model="form.stock" :min="0" style="width:100%" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="限购"><el-input-number v-model="form.limit_per_user" :min="1" style="width:100%" /></el-form-item></el-col>
        </el-row>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="开始时间"><el-input v-model="form.start_time" placeholder="YYYY-MM-DD HH:mm" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="结束时间"><el-input v-model="form.end_time" placeholder="YYYY-MM-DD HH:mm" /></el-form-item></el-col>
        </el-row>
        <el-form-item v-if="editingId" label="状态">
          <el-select v-model="form.status"><el-option label="草稿" value="draft" /><el-option label="进行中" value="active" /><el-option label="已结束" value="ended" /></el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>
