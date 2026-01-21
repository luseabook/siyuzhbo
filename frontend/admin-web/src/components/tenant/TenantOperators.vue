<template>
  <div class="tenant-operators">
    <div class="header">
      <span class="title">运营人员管理</span>
      <el-button type="primary" size="small" @click="showCreateDialog">
        <el-icon><Plus /></el-icon>
        添加运营人员
      </el-button>
    </div>

    <el-table :data="operators" v-loading="loading" size="small">
      <el-table-column prop="name" label="姓名" width="100" />
      <el-table-column prop="phone" label="手机号/账号" width="140" />
      <el-table-column prop="email" label="邮箱" width="180" />
      <el-table-column prop="role" label="角色" width="100">
        <template #default="{ row }">
          <el-tag :type="row.role === 'admin' ? 'primary' : 'info'" size="small">
            {{ row.role === 'admin' ? '管理员' : '运营' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 'active' ? 'success' : 'danger'" size="small">
            {{ row.status === 'active' ? '正常' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="last_login_at" label="最后登录" width="160">
        <template #default="{ row }">
          {{ row.last_login_at ? formatDate(row.last_login_at) : '从未登录' }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button size="small" type="primary" link @click="showEditDialog(row)">编辑</el-button>
          <el-button size="small" type="warning" link @click="handleResetPassword(row)">重置密码</el-button>
          <el-button 
            size="small" 
            :type="row.status === 'active' ? 'danger' : 'success'" 
            link 
            @click="toggleStatus(row)"
          >
            {{ row.status === 'active' ? '禁用' : '启用' }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pagination" v-if="total > perPage">
      <el-pagination
        v-model:current-page="page"
        :page-size="perPage"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="loadOperators"
      />
    </div>

    <!-- Create/Edit Dialog -->
    <el-dialog 
      v-model="dialogVisible" 
      :title="isEdit ? '编辑运营人员' : '添加运营人员'" 
      width="450px"
    >
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="手机号" prop="phone">
          <el-input 
            v-model="form.phone" 
            placeholder="手机号作为登录账号" 
            :disabled="isEdit"
          />
          <div class="form-tip" v-if="!isEdit">默认密码与手机号相同</div>
        </el-form-item>
        <el-form-item label="姓名" prop="name">
          <el-input v-model="form.name" placeholder="请输入姓名" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="form.email" placeholder="请输入邮箱（选填）" />
        </el-form-item>
        <el-form-item label="角色" prop="role">
          <el-select v-model="form.role" placeholder="请选择角色">
            <el-option label="管理员" value="admin" />
            <el-option label="运营" value="operator" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { operatorApi, type Operator, type CreateOperatorRequest } from '@/api/operator'
import { formatDateTime } from '@/utils/date'

const props = defineProps<{
  tenantId: string
}>()

const loading = ref(false)
const submitting = ref(false)
const operators = ref<Operator[]>([])
const total = ref(0)
const page = ref(1)
const perPage = 10
const dialogVisible = ref(false)
const isEdit = ref(false)
const currentOperator = ref<Operator | null>(null)
const formRef = ref<FormInstance>()

const form = reactive<CreateOperatorRequest & { role: string }>({
  phone: '',
  name: '',
  email: '',
  role: 'admin'
})

const rules: FormRules = {
  phone: [
    { required: true, message: '请输入手机号', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' }
  ],
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  email: [{ type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }]
}

function formatDate(dateStr: string) {
  return formatDateTime(dateStr)
}

async function loadOperators() {
  if (!props.tenantId) return
  loading.value = true
  try {
    const res = await operatorApi.list(props.tenantId, { page: page.value, per_page: perPage })
    operators.value = res.data || []
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load operators:', error)
  } finally {
    loading.value = false
  }
}

function showCreateDialog() {
  isEdit.value = false
  currentOperator.value = null
  form.phone = ''
  form.name = ''
  form.email = ''
  form.role = 'admin'
  dialogVisible.value = true
}

function showEditDialog(operator: Operator) {
  isEdit.value = true
  currentOperator.value = operator
  form.phone = operator.phone
  form.name = operator.name
  form.email = operator.email || ''
  form.role = operator.role
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate()
  
  submitting.value = true
  try {
    if (isEdit.value && currentOperator.value) {
      await operatorApi.update(props.tenantId, currentOperator.value.id, {
        name: form.name,
        email: form.email,
        role: form.role
      })
      ElMessage.success('更新成功')
    } else {
      await operatorApi.create(props.tenantId, form)
      ElMessage.success('添加成功')
    }
    dialogVisible.value = false
    loadOperators()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '操作失败')
  } finally {
    submitting.value = false
  }
}

async function handleResetPassword(operator: Operator) {
  try {
    await ElMessageBox.confirm(
      `确定要将 ${operator.name} 的密码重置为手机号吗？`,
      '重置密码',
      { type: 'warning' }
    )
    await operatorApi.resetPassword(props.tenantId, operator.id)
    ElMessage.success('密码已重置为手机号')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '操作失败')
    }
  }
}

async function toggleStatus(operator: Operator) {
  const newStatus = operator.status === 'active' ? 'disabled' : 'active'
  const action = newStatus === 'active' ? '启用' : '禁用'
  
  try {
    await ElMessageBox.confirm(`确定要${action} ${operator.name} 吗？`, `${action}确认`, { type: 'warning' })
    await operatorApi.update(props.tenantId, operator.id, { status: newStatus })
    ElMessage.success(`已${action}`)
    loadOperators()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '操作失败')
    }
  }
}

watch(() => props.tenantId, () => {
  page.value = 1
  loadOperators()
}, { immediate: true })

onMounted(() => {
  loadOperators()
})
</script>

<style scoped>
.tenant-operators {
  padding: 16px 0;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.title {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
</style>
