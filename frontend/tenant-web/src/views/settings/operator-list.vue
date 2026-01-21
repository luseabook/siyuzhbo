<template>
  <div class="operator-list-page">
    <!-- 搜索筛选区 -->
    <el-card shadow="never" class="search-card">
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="关键词">
          <el-input v-model="searchForm.keyword" placeholder="用户名/姓名/手机号" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" placeholder="全部状态" clearable>
            <el-option label="启用" :value="1" />
            <el-option label="禁用" :value="0" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
          <el-button @click="handleReset">
            <el-icon><Refresh /></el-icon>
            重置
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 操作按钮区 -->
    <div class="action-bar">
      <el-button type="primary" @click="showCreateDialog">
        <el-icon><Plus /></el-icon>
        新建操作员
      </el-button>
    </div>

    <!-- 操作员列表 -->
    <el-card shadow="never">
      <el-table :data="operatorList" v-loading="loading" stripe>
        <el-table-column label="用户名" prop="username" min-width="120" />
        <el-table-column label="姓名" prop="name" min-width="100">
          <template #default="{ row }">
            {{ row.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="手机号" prop="phone" min-width="120">
          <template #default="{ row }">
            {{ row.phone || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="邮箱" prop="email" min-width="150">
          <template #default="{ row }">
            {{ row.email || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="角色" prop="role_name" min-width="100">
          <template #default="{ row }">
            <el-tag v-if="row.role_name" type="info" size="small">{{ row.role_name }}</el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" prop="status" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="最后登录" prop="last_login_at" min-width="160">
          <template #default="{ row }">
            {{ formatTime(row.last_login_at) }}
          </template>
        </el-table-column>
        <el-table-column label="创建时间" prop="created_at" min-width="160">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="showEditDialog(row)">编辑</el-button>
            <el-button link type="primary" @click="showResetPasswordDialog(row)">重置密码</el-button>
            <el-button v-if="row.status === 1" link type="warning" @click="handleDisable(row)">禁用</el-button>
            <el-button v-else link type="success" @click="handleEnable(row)">启用</el-button>
            <el-button link type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next"
          @size-change="fetchOperatorList"
          @current-change="fetchOperatorList"
        />
      </div>
    </el-card>

    <!-- 创建/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑操作员' : '新建操作员'" width="500px" @close="resetForm">
      <el-form ref="formRef" :model="operatorForm" :rules="formRules" label-width="80px">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="operatorForm.username" placeholder="请输入用户名" :disabled="isEdit" />
        </el-form-item>
        <el-form-item v-if="!isEdit" label="密码" prop="password">
          <el-input v-model="operatorForm.password" type="password" show-password placeholder="请输入密码" />
        </el-form-item>
        <el-form-item label="姓名" prop="name">
          <el-input v-model="operatorForm.name" placeholder="请输入姓名" />
        </el-form-item>
        <el-form-item label="手机号" prop="phone">
          <el-input v-model="operatorForm.phone" placeholder="请输入手机号" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="operatorForm.email" placeholder="请输入邮箱" />
        </el-form-item>
        <el-form-item label="角色" prop="role_id">
          <el-select v-model="operatorForm.role_id" placeholder="请选择角色" clearable style="width: 100%">
            <el-option v-for="role in roleList" :key="role.id" :label="role.name" :value="role.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="isEdit" label="状态" prop="status">
          <el-switch v-model="operatorForm.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 重置密码弹窗 -->
    <el-dialog v-model="resetPasswordDialogVisible" title="重置密码" width="400px">
      <el-form ref="resetPasswordFormRef" :model="resetPasswordForm" :rules="resetPasswordRules" label-width="80px">
        <el-form-item label="新密码" prop="new_password">
          <el-input v-model="resetPasswordForm.new_password" type="password" show-password placeholder="请输入新密码" />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirm_password">
          <el-input v-model="resetPasswordForm.confirm_password" type="password" show-password placeholder="请再次输入新密码" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="resetPasswordDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="resetPasswordLoading" @click="handleResetPassword">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Search, Refresh } from '@element-plus/icons-vue'
import {
  getOperators,
  createOperator,
  updateOperator,
  deleteOperator,
  disableOperator,
  enableOperator,
  resetOperatorPassword,
  getRoles,
  type Operator,
  type Role,
  type OperatorStatus
} from '@/api/operator'

const loading = ref(false)
const operatorList = ref<Operator[]>([])
const roleList = ref<Role[]>([])

const searchForm = reactive({
  keyword: '',
  status: undefined as number | undefined
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const currentOperator = ref<Operator | null>(null)

const operatorForm = reactive({
  username: '',
  password: '',
  name: '',
  phone: '',
  email: '',
  role_id: '',
  status: 1
})

const formRules: FormRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 32, message: '用户名长度为3-32个字符', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
  ],
  phone: [
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' }
  ],
  email: [
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ]
}

// 重置密码相关
const resetPasswordDialogVisible = ref(false)
const resetPasswordLoading = ref(false)
const resetPasswordFormRef = ref<FormInstance>()
const resetPasswordOperator = ref<Operator | null>(null)

const resetPasswordForm = reactive({
  new_password: '',
  confirm_password: ''
})

const validateConfirmPassword = (_rule: any, value: string, callback: any) => {
  if (value !== resetPasswordForm.new_password) {
    callback(new Error('两次输入的密码不一致'))
  } else {
    callback()
  }
}

const resetPasswordRules: FormRules = {
  new_password: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
  ],
  confirm_password: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    { validator: validateConfirmPassword, trigger: 'blur' }
  ]
}

onMounted(() => {
  fetchOperatorList()
  fetchRoleList()
})

async function fetchOperatorList() {
  loading.value = true
  try {
    const res = await getOperators({
      keyword: searchForm.keyword || undefined,
      status: searchForm.status as OperatorStatus | undefined,
      page: pagination.page,
      page_size: pagination.pageSize
    })
    operatorList.value = res.list || []
    pagination.total = res.total || 0
  } catch (error: any) {
    ElMessage.error(error.message || '获取操作员列表失败')
  } finally {
    loading.value = false
  }
}

async function fetchRoleList() {
  try {
    const res = await getRoles()
    roleList.value = res || []
  } catch (error: any) {
    console.error('获取角色列表失败:', error)
  }
}

function handleSearch() {
  pagination.page = 1
  fetchOperatorList()
}

function handleReset() {
  searchForm.keyword = ''
  searchForm.status = undefined
  pagination.page = 1
  fetchOperatorList()
}

function showCreateDialog() {
  isEdit.value = false
  currentOperator.value = null
  Object.assign(operatorForm, {
    username: '',
    password: '',
    name: '',
    phone: '',
    email: '',
    role_id: '',
    status: 1
  })
  dialogVisible.value = true
}

function showEditDialog(operator: Operator) {
  isEdit.value = true
  currentOperator.value = operator
  Object.assign(operatorForm, {
    username: operator.username,
    password: '',
    name: operator.name || '',
    phone: operator.phone || '',
    email: operator.email || '',
    role_id: operator.role_id || '',
    status: operator.status
  })
  dialogVisible.value = true
}

function resetForm() {
  formRef.value?.resetFields()
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return

    submitLoading.value = true
    try {
      if (isEdit.value && currentOperator.value) {
        await updateOperator(currentOperator.value.id, {
          name: operatorForm.name,
          phone: operatorForm.phone,
          email: operatorForm.email,
          role_id: operatorForm.role_id,
          status: operatorForm.status as OperatorStatus
        })
        ElMessage.success('更新成功')
      } else {
        await createOperator({
          username: operatorForm.username,
          password: operatorForm.password,
          name: operatorForm.name,
          phone: operatorForm.phone,
          email: operatorForm.email,
          role_id: operatorForm.role_id
        })
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchOperatorList()
    } catch (error: any) {
      ElMessage.error(error.message || '操作失败')
    } finally {
      submitLoading.value = false
    }
  })
}

function showResetPasswordDialog(operator: Operator) {
  resetPasswordOperator.value = operator
  resetPasswordForm.new_password = ''
  resetPasswordForm.confirm_password = ''
  resetPasswordDialogVisible.value = true
}

async function handleResetPassword() {
  if (!resetPasswordFormRef.value || !resetPasswordOperator.value) return
  await resetPasswordFormRef.value.validate(async (valid) => {
    if (!valid) return

    resetPasswordLoading.value = true
    try {
      await resetOperatorPassword(resetPasswordOperator.value!.id, {
        new_password: resetPasswordForm.new_password
      })
      ElMessage.success('密码重置成功')
      resetPasswordDialogVisible.value = false
    } catch (error: any) {
      ElMessage.error(error.message || '密码重置失败')
    } finally {
      resetPasswordLoading.value = false
    }
  })
}

async function handleDisable(operator: Operator) {
  try {
    await ElMessageBox.confirm(`确定要禁用操作员"${operator.username}"吗？禁用后该操作员将无法登录系统。`, '提示', {
      type: 'warning'
    })
    await disableOperator(operator.id)
    ElMessage.success('禁用成功')
    fetchOperatorList()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '禁用失败')
    }
  }
}

async function handleEnable(operator: Operator) {
  try {
    await ElMessageBox.confirm(`确定要启用操作员"${operator.username}"吗？`, '提示', {
      type: 'info'
    })
    await enableOperator(operator.id)
    ElMessage.success('启用成功')
    fetchOperatorList()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '启用失败')
    }
  }
}

async function handleDelete(operator: Operator) {
  try {
    await ElMessageBox.confirm(`确定要删除操作员"${operator.username}"吗？此操作不可恢复。`, '提示', {
      type: 'warning'
    })
    await deleteOperator(operator.id)
    ElMessage.success('删除成功')
    fetchOperatorList()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '删除失败')
    }
  }
}

function formatTime(time: string) {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}
</script>

<style lang="scss" scoped>
.operator-list-page {
  .search-card {
    margin-bottom: 16px;
  }

  .search-form {
    .el-form-item {
      margin-bottom: 0;
    }
  }

  .action-bar {
    margin-bottom: 16px;
  }

  .pagination-wrapper {
    margin-top: 16px;
    display: flex;
    justify-content: flex-end;
  }
}
</style>
