<template>
  <div class="label-page">
    <div class="page-header">
      <el-button type="primary" @click="handleAdd">
        <el-icon><Plus /></el-icon>添加标签
      </el-button>
    </div>
    <el-table :data="labelList" v-loading="loading" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="标签名称">
        <template #default="{ row }">
          <el-tag :color="row.color" effect="dark">{{ row.name }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="product_count" label="商品数量" width="100" />
      <el-table-column prop="sort" label="排序" width="80" />
      <el-table-column prop="created_at" label="创建时间" width="180" />
      <el-table-column label="操作" width="150" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleEdit(row)">编辑</el-button>
          <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑标签' : '添加标签'" width="500px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="标签名称" required>
          <el-input v-model="form.name" placeholder="请输入标签名称" />
        </el-form-item>
        <el-form-item label="标签颜色">
          <el-color-picker v-model="form.color" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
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
const labelList = ref<any[]>([])
const dialogVisible = ref(false)
const editingId = ref('')
const form = ref({ name: '', color: '#409EFF', sort: 0 })

const fetchList = async () => {
  loading.value = true
  try {
    const res = await request.get('/operator/product-labels')
    labelList.value = res.data?.list || []
  } finally {
    loading.value = false
  }
}

const handleAdd = () => {
  editingId.value = ''
  form.value = { name: '', color: '#409EFF', sort: 0 }
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  editingId.value = row.id
  form.value = { ...row }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  if (editingId.value) {
    await request.put(`/operator/product-labels/${editingId.value}`, form.value)
    ElMessage.success('更新成功')
  } else {
    await request.post('/operator/product-labels', form.value)
    ElMessage.success('添加成功')
  }
  dialogVisible.value = false
  fetchList()
}

const handleDelete = async (row: any) => {
  await ElMessageBox.confirm('确定删除该标签？', '提示')
  await request.delete(`/operator/product-labels/${row.id}`)
  ElMessage.success('删除成功')
  fetchList()
}

onMounted(fetchList)
</script>

<style scoped>
.label-page { padding: 20px; }
.page-header { margin-bottom: 16px; }
</style>
