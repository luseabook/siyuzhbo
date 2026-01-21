<template>
  <div class="spec-page">
    <div class="page-header">
      <el-button type="primary" @click="handleAdd">
        <el-icon><Plus /></el-icon>添加规格模板
      </el-button>
    </div>
    <el-table :data="specList" v-loading="loading" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="模板名称" />
      <el-table-column prop="specs" label="规格项">
        <template #default="{ row }">
          <div v-for="spec in row.specs" :key="spec.name" style="margin-bottom: 4px">
            <strong>{{ spec.name }}：</strong>
            <el-tag v-for="val in spec.values" :key="val" size="small" style="margin-right: 4px">{{ val }}</el-tag>
          </div>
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

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑规格模板' : '添加规格模板'" width="600px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="模板名称" required>
          <el-input v-model="form.name" placeholder="请输入模板名称" />
        </el-form-item>
        <el-form-item label="规格项">
          <div v-for="(spec, idx) in form.specs" :key="idx" style="margin-bottom: 12px; width: 100%">
            <el-row :gutter="8">
              <el-col :span="6">
                <el-input v-model="spec.name" placeholder="规格名称" />
              </el-col>
              <el-col :span="14">
                <el-select v-model="spec.values" multiple filterable allow-create default-first-option placeholder="输入规格值后回车" style="width: 100%" />
              </el-col>
              <el-col :span="4">
                <el-button type="danger" @click="form.specs.splice(idx, 1)">删除</el-button>
              </el-col>
            </el-row>
          </div>
          <el-button type="primary" link @click="form.specs.push({ name: '', values: [] })">+ 添加规格项</el-button>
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
const specList = ref<any[]>([])
const dialogVisible = ref(false)
const editingId = ref('')
const form = ref<{ name: string; specs: { name: string; values: string[] }[] }>({ name: '', specs: [{ name: '', values: [] }] })

const fetchList = async () => {
  loading.value = true
  try {
    const res = await request.get('/operator/spec-templates')
    specList.value = res.data?.list || []
  } finally {
    loading.value = false
  }
}

const handleAdd = () => {
  editingId.value = ''
  form.value = { name: '', specs: [{ name: '', values: [] }] }
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  editingId.value = row.id
  form.value = { name: row.name, specs: JSON.parse(JSON.stringify(row.specs || [])) }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  if (editingId.value) {
    await request.put(`/operator/spec-templates/${editingId.value}`, form.value)
    ElMessage.success('更新成功')
  } else {
    await request.post('/operator/spec-templates', form.value)
    ElMessage.success('添加成功')
  }
  dialogVisible.value = false
  fetchList()
}

const handleDelete = async (row: any) => {
  await ElMessageBox.confirm('确定删除该规格模板？', '提示')
  await request.delete(`/operator/spec-templates/${row.id}`)
  ElMessage.success('删除成功')
  fetchList()
}

onMounted(fetchList)
</script>

<style scoped>
.spec-page { padding: 20px; }
.page-header { margin-bottom: 16px; }
</style>
