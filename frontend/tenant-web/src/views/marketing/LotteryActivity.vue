<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { lotteryApi } from '@/api/advanced'

const loading = ref(false)
const dialogVisible = ref(false)
const editingId = ref('')
const items = ref<any[]>([])
const total = ref(0)
const page = ref(1)

const form = reactive({
  name: '', type: 'wheel', cost_type: 'points', cost_amount: 0,
  daily_limit: 3, prizes: '[]', status: 'draft', start_time: '', end_time: ''
})

const resetForm = () => {
  Object.assign(form, {
    name: '', type: 'wheel', cost_type: 'points', cost_amount: 0,
    daily_limit: 3, prizes: '[]', status: 'draft', start_time: '', end_time: ''
  })
  editingId.value = ''
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await lotteryApi.list({ page: page.value, page_size: 20 })
    const data = (res as any).data || res
    items.value = data.items || []; total.value = data.total || 0
  } catch { ElMessage.error('加载失败') }
  finally { loading.value = false }
}

const handleAdd = () => { resetForm(); dialogVisible.value = true }
const handleEdit = (row: any) => { editingId.value = row.id; Object.assign(form, row); dialogVisible.value = true }
const handleDelete = async (row: any) => {
  await ElMessageBox.confirm(`删除抽奖活动「${row.name}」？`, '提示', { type: 'warning' })
  try { await lotteryApi.delete(row.id); ElMessage.success('删除成功'); fetchList() } catch { ElMessage.error('删除失败') }
}
const handleSubmit = async () => {
  if (!form.name) { ElMessage.warning('活动名称必填'); return }
  try {
    if (editingId.value) { await lotteryApi.update(editingId.value, form); ElMessage.success('更新成功') }
    else { await lotteryApi.create(form); ElMessage.success('创建成功') }
    dialogVisible.value = false; fetchList()
  } catch { ElMessage.error('操作失败') }
}

const typeLabel: Record<string, string> = { wheel: '大转盘', scratch: '刮刮乐', grid: '九宫格' }
const costLabel: Record<string, string> = { points: '积分', free: '免费' }

onMounted(fetchList)
</script>

<template>
  <div style="padding: 20px">
    <el-card shadow="never">
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center">
          <span>抽奖活动</span>
          <el-button type="primary" @click="handleAdd">创建活动</el-button>
        </div>
      </template>
      <el-table :data="items" v-loading="loading" stripe>
        <el-table-column prop="name" label="活动名称" min-width="150" />
        <el-table-column label="类型" width="100"><template #default="{ row }">{{ typeLabel[row.type] || row.type }}</template></el-table-column>
        <el-table-column label="消耗" width="120"><template #default="{ row }">{{ costLabel[row.cost_type] }}{{ row.cost_amount > 0 ? ' ' + row.cost_amount : '' }}</template></el-table-column>
        <el-table-column prop="daily_limit" label="每日限次" width="90" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'warning'" size="small">{{ row.status === 'active' ? '进行中' : '草稿' }}</el-tag>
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

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑抽奖' : '创建抽奖'" width="600px" destroy-on-close>
      <el-form :model="form" label-width="100px">
        <el-form-item label="活动名称" required><el-input v-model="form.name" /></el-form-item>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="抽奖类型">
            <el-select v-model="form.type" style="width:100%"><el-option label="大转盘" value="wheel" /><el-option label="刮刮乐" value="scratch" /><el-option label="九宫格" value="grid" /></el-select>
          </el-form-item></el-col>
          <el-col :span="12"><el-form-item label="消耗方式">
            <el-select v-model="form.cost_type" style="width:100%"><el-option label="积分" value="points" /><el-option label="免费" value="free" /></el-select>
          </el-form-item></el-col>
        </el-row>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="消耗数量"><el-input-number v-model="form.cost_amount" :min="0" style="width:100%" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="每日限次"><el-input-number v-model="form.daily_limit" :min="1" style="width:100%" /></el-form-item></el-col>
        </el-row>
        <el-form-item label="奖品配置">
          <el-input v-model="form.prizes" type="textarea" :rows="4" placeholder='[{"name":"一等奖","probability":0.01,"stock":10,"type":"coupon"}]' />
        </el-form-item>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="开始时间"><el-input v-model="form.start_time" placeholder="YYYY-MM-DD HH:mm" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="结束时间"><el-input v-model="form.end_time" placeholder="YYYY-MM-DD HH:mm" /></el-form-item></el-col>
        </el-row>
        <el-form-item v-if="editingId" label="状态">
          <el-select v-model="form.status"><el-option label="草稿" value="draft" /><el-option label="进行中" value="active" /></el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>
