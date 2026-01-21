<template>
  <div class="brand-page">
    <div class="page-header">
      <el-button type="primary" @click="handleAdd">
        <el-icon><Plus /></el-icon>添加品牌
      </el-button>
    </div>
    <el-table :data="brandList" v-loading="loading" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="logo" label="品牌Logo" width="100">
        <template #default="{ row }">
          <el-image v-if="row.logo" :src="row.logo" style="width: 50px; height: 50px" fit="cover" />
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column prop="name" label="品牌名称" />
      <el-table-column prop="sort" label="排序" width="80" />
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="handleStatusChange(row)" />
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180" />
      <el-table-column label="操作" width="150" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleEdit(row)">编辑</el-button>
          <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" layout="total, prev, pager, next" @current-change="fetchList" style="margin-top: 16px" />

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑品牌' : '添加品牌'" width="500px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="品牌名称" required>
          <el-input v-model="form.name" placeholder="请输入品牌名称" />
        </el-form-item>
        <el-form-item label="品牌Logo">
          <el-input v-model="form.logo" placeholder="请输入Logo地址" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '@/api/request'

const loading = ref(false)
const brandList = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const dialogVisible = ref(false)
const editingId = ref('')
const form = ref({ name: '', logo: '', sort: 0, status: 1 })

const fetchList = async () => {
  loading.value = true
  try {
    const res = await request.get('/operator/brands', { params: { page: page.value, page_size: pageSize.value } })
    brandList.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally {
    loading.value = false
  }
}

const handleAdd = () => {
  editingId.value = ''
  form.value = { name: '', logo: '', sort: 0, status: 1 }
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  editingId.value = row.id
  form.value = { ...row }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  if (editingId.value) {
    await request.put(`/operator/brands/${editingId.value}`, form.value)
    ElMessage.success('更新成功')
  } else {
    await request.post('/operator/brands', form.value)
    ElMessage.success('添加成功')
  }
  dialogVisible.value = false
  fetchList()
}

const handleDelete = async (row: any) => {
  await ElMessageBox.confirm('确定删除该品牌？', '提示')
  await request.delete(`/operator/brands/${row.id}`)
  ElMessage.success('删除成功')
  fetchList()
}

const handleStatusChange = async (row: any) => {
  await request.put(`/operator/brands/${row.id}`, { status: row.status })
  ElMessage.success('状态更新成功')
}

onMounted(fetchList)
</script>

<style scoped>
.brand-page { padding: 20px; }
.page-header { margin-bottom: 16px; }
</style>
