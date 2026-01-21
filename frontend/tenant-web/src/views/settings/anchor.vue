<template>
  <div class="anchor-page">
    <div class="page-header">
      <el-button type="primary" @click="handleAdd"><el-icon><Plus /></el-icon>添加主播</el-button>
    </div>
    <el-table :data="anchorList" v-loading="loading" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="avatar" label="头像" width="80">
        <template #default="{ row }"><el-avatar :src="row.avatar" :size="40" /></template>
      </el-table-column>
      <el-table-column prop="name" label="主播名称" />
      <el-table-column prop="phone" label="手机号" width="120" />
      <el-table-column prop="live_count" label="直播场次" width="100" />
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }"><el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="handleStatusChange(row)" /></template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180" />
      <el-table-column label="操作" width="150" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleEdit(row)">编辑</el-button>
          <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑主播' : '添加主播'" width="500px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="主播名称" required><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="头像"><el-input v-model="form.avatar" placeholder="请输入头像URL" /></el-form-item>
        <el-form-item label="手机号"><el-input v-model="form.phone" /></el-form-item>
        <el-form-item label="登录密码"><el-input v-model="form.password" type="password" show-password placeholder="不修改请留空" /></el-form-item>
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
const anchorList = ref<any[]>([])
const dialogVisible = ref(false)
const editingId = ref('')
const form = ref({ name: '', avatar: '', phone: '', password: '', status: 1 })

const fetchList = async () => { loading.value = true; try { const res = await request.get('/anchors'); anchorList.value = res.data?.list || [] } finally { loading.value = false } }
const handleAdd = () => { editingId.value = ''; form.value = { name: '', avatar: '', phone: '', password: '', status: 1 }; dialogVisible.value = true }
const handleEdit = (row: any) => { editingId.value = row.id; form.value = { name: row.name, avatar: row.avatar, phone: row.phone, password: '', status: row.status }; dialogVisible.value = true }
const handleSubmit = async () => {
  const data = { ...form.value }
  if (!data.password) delete (data as any).password
  if (editingId.value) { await request.put(`/anchors/${editingId.value}`, data); ElMessage.success('更新成功') }
  else { await request.post('/anchors', data); ElMessage.success('添加成功') }
  dialogVisible.value = false; fetchList()
}
const handleStatusChange = async (row: any) => { await request.put(`/anchors/${row.id}`, { status: row.status }); ElMessage.success('状态更新成功') }
const handleDelete = async (row: any) => { await ElMessageBox.confirm('确定删除？'); await request.delete(`/anchors/${row.id}`); ElMessage.success('已删除'); fetchList() }

onMounted(fetchList)
</script>

<style scoped>
.anchor-page { padding: 20px; }
.page-header { margin-bottom: 16px; }
</style>
