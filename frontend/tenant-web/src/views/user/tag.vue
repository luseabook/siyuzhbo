<template>
  <div class="tag-page">
    <div class="page-header">
      <el-button type="primary" @click="handleAdd">
        <el-icon><Plus /></el-icon>添加标签
      </el-button>
    </div>

    <el-table :data="tagList" v-loading="loading" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="标签名称">
        <template #default="{ row }">
          <el-tag :color="row.color" effect="dark" style="color: #fff">{{ row.name }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="description" label="描述" />
      <el-table-column prop="member_count" label="用户数" width="100" />
      <el-table-column prop="auto_rule" label="自动规则" width="120">
        <template #default="{ row }">
          <el-tag v-if="row.auto_rule?.enabled" type="success" size="small">已启用</el-tag>
          <el-tag v-else type="info" size="small">未启用</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180" />
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleEdit(row)">编辑</el-button>
          <el-button type="success" link @click="handleAutoRule(row)">自动规则</el-button>
          <el-button type="warning" link @click="handleViewMembers(row)">查看用户</el-button>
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
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="2" placeholder="请输入描述" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="ruleVisible" title="自动标签规则" width="500px">
      <el-form :model="ruleForm" label-width="120px">
        <el-form-item label="启用自动规则">
          <el-switch v-model="ruleForm.enabled" />
        </el-form-item>
        <template v-if="ruleForm.enabled">
          <el-form-item label="最低消费金额">
            <el-input-number v-model="ruleForm.min_spent" :min="0" :precision="2" placeholder="不限制" />
            <span style="margin-left: 8px; color: #999">元</span>
          </el-form-item>
          <el-form-item label="最少订单数">
            <el-input-number v-model="ruleForm.min_orders" :min="0" placeholder="不限制" />
            <span style="margin-left: 8px; color: #999">单</span>
          </el-form-item>
          <el-form-item label="注册天数">
            <el-input-number v-model="ruleForm.register_days" :min="0" placeholder="不限制" />
            <span style="margin-left: 8px; color: #999">天内注册</span>
          </el-form-item>
          <el-form-item label="最后活跃天数">
            <el-input-number v-model="ruleForm.last_active_days" :min="0" placeholder="不限制" />
            <span style="margin-left: 8px; color: #999">天内活跃</span>
          </el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="ruleVisible = false">取消</el-button>
        <el-button type="primary" @click="saveAutoRule">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="membersVisible" :title="`标签用户 - ${currentTag?.name}`" width="800px">
      <el-table :data="tagMembers" border max-height="400">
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
        <el-table-column prop="order_count" label="订单数" width="80" />
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button type="danger" link @click="removeTagMember(row)">移除</el-button>
          </template>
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
const tagList = ref<any[]>([])
const dialogVisible = ref(false)
const ruleVisible = ref(false)
const membersVisible = ref(false)
const editingId = ref('')
const form = ref({ name: '', color: '#409EFF', description: '' })
const ruleForm = ref({ enabled: false, min_spent: null, min_orders: null, register_days: null, last_active_days: null })
const currentTag = ref<any>(null)
const tagMembers = ref<any[]>([])

const fetchList = async () => {
  loading.value = true
  try {
    const res = await request.get('/user-tags')
    tagList.value = res.data?.list || []
  } finally {
    loading.value = false
  }
}

const handleAdd = () => {
  editingId.value = ''
  form.value = { name: '', color: '#409EFF', description: '' }
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  editingId.value = row.id
  form.value = { name: row.name, color: row.color, description: row.description }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  if (editingId.value) {
    await request.put(`/user-tags/${editingId.value}`, form.value)
    ElMessage.success('更新成功')
  } else {
    await request.post('/user-tags', form.value)
    ElMessage.success('添加成功')
  }
  dialogVisible.value = false
  fetchList()
}

const handleAutoRule = (row: any) => {
  currentTag.value = row
  ruleForm.value = row.auto_rule ? { ...row.auto_rule } : { enabled: false, min_spent: null, min_orders: null, register_days: null, last_active_days: null }
  ruleVisible.value = true
}

const saveAutoRule = async () => {
  await request.put(`/user-tags/${currentTag.value.id}/auto-rule`, ruleForm.value)
  ElMessage.success('保存成功')
  ruleVisible.value = false
  fetchList()
}

const handleViewMembers = async (row: any) => {
  currentTag.value = row
  const res = await request.get(`/user-tags/${row.id}/members`)
  tagMembers.value = res.data?.list || []
  membersVisible.value = true
}

const removeTagMember = async (member: any) => {
  await ElMessageBox.confirm('确定从该标签移除此用户？', '提示')
  await request.delete(`/user-tags/${currentTag.value.id}/members/${member.id}`)
  ElMessage.success('已移除')
  handleViewMembers(currentTag.value)
}

const handleDelete = async (row: any) => {
  await ElMessageBox.confirm('确定删除该标签？', '提示')
  await request.delete(`/user-tags/${row.id}`)
  ElMessage.success('删除成功')
  fetchList()
}

onMounted(fetchList)
</script>

<style scoped>
.tag-page { padding: 20px; }
.page-header { margin-bottom: 16px; }
</style>
