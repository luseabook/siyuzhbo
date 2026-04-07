<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { presaleApi } from '@/api/advanced'

const loading = ref(false)
const dialogVisible = ref(false)
const editingId = ref('')
const items = ref<any[]>([])
const total = ref(0)
const page = ref(1)

const form = reactive({
  product_id: '', product_name: '', product_image: '',
  presale_price: 0, original_price: 0, deposit: 0, stock: 100,
  limit_per_user: 1, status: 'draft',
  presale_start: '', presale_end: '', delivery_start: '', delivery_end: ''
})

const resetForm = () => {
  Object.assign(form, {
    product_id: '', product_name: '', product_image: '',
    presale_price: 0, original_price: 0, deposit: 0, stock: 100,
    limit_per_user: 1, status: 'draft',
    presale_start: '', presale_end: '', delivery_start: '', delivery_end: ''
  })
  editingId.value = ''
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await presaleApi.list({ page: page.value, page_size: 20 })
    const data = (res as any).data || res
    items.value = data.items || []; total.value = data.total || 0
  } catch { ElMessage.error('加载失败') }
  finally { loading.value = false }
}

const handleAdd = () => { resetForm(); dialogVisible.value = true }
const handleEdit = (row: any) => { editingId.value = row.id; Object.assign(form, row); dialogVisible.value = true }
const handleDelete = async (row: any) => {
  await ElMessageBox.confirm(`删除预售「${row.product_name}」？`, '提示', { type: 'warning' })
  try { await presaleApi.delete(row.id); ElMessage.success('删除成功'); fetchList() } catch { ElMessage.error('删除失败') }
}
const handleSubmit = async () => {
  if (!form.product_name) { ElMessage.warning('商品名称必填'); return }
  try {
    if (editingId.value) { await presaleApi.update(editingId.value, form); ElMessage.success('更新成功') }
    else { await presaleApi.create(form); ElMessage.success('创建成功') }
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
          <span>预售活动</span>
          <el-button type="primary" @click="handleAdd">创建预售</el-button>
        </div>
      </template>
      <el-table :data="items" v-loading="loading" stripe>
        <el-table-column prop="product_name" label="商品名称" min-width="150" />
        <el-table-column label="预售价" width="100"><template #default="{ row }">¥{{ row.presale_price }}</template></el-table-column>
        <el-table-column label="原价" width="100"><template #default="{ row }">¥{{ row.original_price }}</template></el-table-column>
        <el-table-column label="定金" width="80"><template #default="{ row }">{{ row.deposit > 0 ? '¥' + row.deposit : '全款' }}</template></el-table-column>
        <el-table-column label="库存/已售" width="100"><template #default="{ row }">{{ row.stock }}/{{ row.sold_count }}</template></el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : row.status === 'ended' ? 'info' : 'warning'" size="small">
              {{ { draft: '草稿', active: '预售中', ended: '已结束' }[row.status as string] }}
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

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑预售' : '创建预售'" width="600px" destroy-on-close>
      <el-form :model="form" label-width="100px">
        <el-form-item label="商品名称" required><el-input v-model="form.product_name" /></el-form-item>
        <el-form-item label="商品图片"><el-input v-model="form.product_image" placeholder="图片URL" /></el-form-item>
        <el-row :gutter="12">
          <el-col :span="8"><el-form-item label="预售价"><el-input-number v-model="form.presale_price" :min="0" :precision="2" style="width:100%" /></el-form-item></el-col>
          <el-col :span="8"><el-form-item label="原价"><el-input-number v-model="form.original_price" :min="0" :precision="2" style="width:100%" /></el-form-item></el-col>
          <el-col :span="8"><el-form-item label="定金"><el-input-number v-model="form.deposit" :min="0" :precision="2" style="width:100%" /></el-form-item></el-col>
        </el-row>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="库存"><el-input-number v-model="form.stock" :min="0" style="width:100%" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="限购"><el-input-number v-model="form.limit_per_user" :min="1" style="width:100%" /></el-form-item></el-col>
        </el-row>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="预售开始"><el-input v-model="form.presale_start" placeholder="YYYY-MM-DD HH:mm" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="预售结束"><el-input v-model="form.presale_end" placeholder="YYYY-MM-DD HH:mm" /></el-form-item></el-col>
        </el-row>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="发货开始"><el-input v-model="form.delivery_start" placeholder="YYYY-MM-DD HH:mm" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="发货截止"><el-input v-model="form.delivery_end" placeholder="YYYY-MM-DD HH:mm" /></el-form-item></el-col>
        </el-row>
        <el-form-item v-if="editingId" label="状态">
          <el-select v-model="form.status"><el-option label="草稿" value="draft" /><el-option label="预售中" value="active" /><el-option label="已结束" value="ended" /></el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>
