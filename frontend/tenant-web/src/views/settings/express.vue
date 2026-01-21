<template>
  <div class="express-page">
    <div class="page-header">
      <el-button type="primary" @click="handleAdd"><el-icon><Plus /></el-icon>添加快递公司</el-button>
    </div>
    <el-table :data="expressList" v-loading="loading" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="快递公司名称" />
      <el-table-column prop="code" label="快递编码" width="120" />
      <el-table-column prop="sort" label="排序" width="80" />
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }"><el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="handleStatusChange(row)" /></template>
      </el-table-column>
      <el-table-column label="操作" width="150" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleEdit(row)">编辑</el-button>
          <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑快递公司' : '添加快递公司'" width="500px">
      <el-form :model="form" label-width="120px">
        <el-form-item label="快递公司名称" required><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="快递编码" required><el-input v-model="form.code" placeholder="如：SF、YTO、ZTO" /></el-form-item>
        <el-form-item label="排序"><el-input-number v-model="form.sort" :min="0" /></el-form-item>
        <el-form-item label="状态"><el-switch v-model="form.status" :active-value="1" :inactive-value="0" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="dialogVisible = false">取消</el-button><el-button type="primary" @click="handleSubmit">确定</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '@/api/request'

const loading = ref(false)
const expressList = ref<any[]>([])
const dialogVisible = ref(false)
const editingId = ref('')
const form = ref({ name: '', code: '', sort: 0, status: 1 })

const fetchList = async () => { loading.value = true; try { const res = await request.get('/freight/express'); expressList.value = res.data?.list || [] } finally { loading.value = false } }
const handleAdd = () => { editingId.value = ''; form.value = { name: '', code: '', sort: 0, status: 1 }; dialogVisible.value = true }
const handleEdit = (row: any) => { editingId.value = row.id; form.value = { ...row }; dialogVisible.value = true }
const handleSubmit = async () => {
  if (editingId.value) { await request.put(`/freight/express/${editingId.value}`, form.value); ElMessage.success('更新成功') }
  else { await request.post('/freight/express', form.value); ElMessage.success('添加成功') }
  dialogVisible.value = false; fetchList()
}
const handleStatusChange = async (row: any) => { await request.put(`/freight/express/${row.id}`, { status: row.status }); ElMessage.success('状态更新成功') }
const handleDelete = async (row: any) => { await ElMessageBox.confirm('确定删除？'); await request.delete(`/freight/express/${row.id}`); ElMessage.success('已删除'); fetchList() }

onMounted(fetchList)
</script>

<style scoped>
.express-page { padding: 20px; }
.page-header { margin-bottom: 16px; }
</style>
