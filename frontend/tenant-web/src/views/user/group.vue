<template>
  <div class="group-page">
    <div class="page-header">
      <el-button type="primary" @click="handleAdd">
        <el-icon><Plus /></el-icon>添加分组
      </el-button>
    </div>

    <el-table :data="groupList" v-loading="loading" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="分组名称" />
      <el-table-column prop="description" label="描述" />
      <el-table-column prop="is_dynamic" label="类型" width="100">
        <template #default="{ row }">
          <el-tag :type="row.is_dynamic ? 'success' : 'info'">{{ row.is_dynamic ? '动态分组' : '静态分组' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="member_count" label="用户数" width="100" />
      <el-table-column prop="created_at" label="创建时间" width="180" />
      <el-table-column label="操作" width="250" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleEdit(row)">编辑</el-button>
          <el-button type="warning" link @click="handleViewMembers(row)">查看用户</el-button>
          <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑分组' : '添加分组'" width="500px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="分组名称" required>
          <el-input v-model="form.name" placeholder="请输入分组名称" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="2" placeholder="请输入描述" />
        </el-form-item>
        <el-form-item label="分组类型">
          <el-radio-group v-model="form.is_dynamic" :disabled="!!editingId">
            <el-radio :label="false">静态分组</el-radio>
            <el-radio :label="true">动态分组</el-radio>
          </el-radio-group>
          <div style="color: #999; font-size: 12px; margin-top: 4px">
            静态分组：手动添加用户；动态分组：根据条件自动匹配用户
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="membersVisible" :title="`分组用户 - ${currentGroup?.name}`" width="800px">
      <el-table :data="groupMembers" border max-height="400">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="avatar" label="头像" width="80">
          <template #default="{ row }">
            <el-avatar :src="row.avatar" :size="40" />
          </template>
        </el-table-column>
        <el-table-column prop="nickname" label="昵称" />
        <el-table-column prop="phone" label="手机号" width="120" />
        <el-table-column prop="total_spent" label="消费金额" width="100">
          <template #default="{ row }">¥{{ row.total_spent }}</template>
        </el-table-column>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '@/api/request'

const loading = ref(false)
const groupList = ref<any[]>([])
const dialogVisible = ref(false)
const membersVisible = ref(false)
const editingId = ref('')
const form = ref({ name: '', description: '', is_dynamic: false })
const currentGroup = ref<any>(null)
const groupMembers = ref<any[]>([])

const fetchList = async () => {
  loading.value = true
  try {
    const res = await request.get('/operator/user-groups')
    groupList.value = res.data?.list || []
  } finally {
    loading.value = false
  }
}

const handleAdd = () => {
  editingId.value = ''
  form.value = { name: '', description: '', is_dynamic: false }
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  editingId.value = row.id
  form.value = { name: row.name, description: row.description, is_dynamic: row.is_dynamic }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  if (editingId.value) {
    await request.put(`/operator/user-groups/${editingId.value}`, form.value)
    ElMessage.success('更新成功')
  } else {
    await request.post('/operator/user-groups', form.value)
    ElMessage.success('添加成功')
  }
  dialogVisible.value = false
  fetchList()
}

const handleViewMembers = async (row: any) => {
  currentGroup.value = row
  const res = await request.get(`/operator/user-groups/${row.id}/members`)
  groupMembers.value = res.data?.list || []
  membersVisible.value = true
}

const handleDelete = async (row: any) => {
  await ElMessageBox.confirm('确定删除该分组？', '提示')
  await request.delete(`/operator/user-groups/${row.id}`)
  ElMessage.success('删除成功')
  fetchList()
}

onMounted(fetchList)
</script>

<style scoped>
.group-page { padding: 20px; }
.page-header { margin-bottom: 16px; }
</style>
