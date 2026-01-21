<template>
  <div class="role-permission-page">
    <!-- 操作按钮区 -->
    <div class="action-bar">
      <el-button type="primary" @click="showCreateDialog">
        <el-icon><Plus /></el-icon>
        新建角色
      </el-button>
    </div>

    <!-- 角色列表 -->
    <el-card shadow="never">
      <el-table :data="roleList" v-loading="loading" stripe>
        <el-table-column label="角色名称" prop="name" min-width="150">
          <template #default="{ row }">
            <span>{{ row.name }}</span>
            <el-tag v-if="row.is_system" type="warning" size="small" class="system-tag">系统</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="描述" prop="description" min-width="200">
          <template #default="{ row }">
            {{ row.description || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="权限数量" width="100">
          <template #default="{ row }">
            <el-tag type="info" size="small">{{ row.permissions?.length || 0 }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" prop="created_at" min-width="160">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="showEditDialog(row)">编辑</el-button>
            <el-button 
              link 
              type="danger" 
              @click="handleDelete(row)"
              :disabled="row.is_system"
            >删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建/编辑弹窗 -->
    <el-dialog 
      v-model="dialogVisible" 
      :title="isEdit ? '编辑角色' : '新建角色'" 
      width="600px" 
      @close="resetForm"
    >
      <el-form ref="formRef" :model="roleForm" :rules="formRules" label-width="80px">
        <el-form-item label="角色名称" prop="name">
          <el-input v-model="roleForm.name" placeholder="请输入角色名称" :disabled="currentRole?.is_system" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input 
            v-model="roleForm.description" 
            type="textarea" 
            :rows="2" 
            placeholder="请输入角色描述" 
          />
        </el-form-item>
        <el-form-item label="权限" prop="permissions">
          <div class="permission-tree-wrapper">
            <PermissionTree 
              v-model="roleForm.permissions" 
              :permission-data="allPermissions"
              :disabled="currentRole?.is_system"
            />
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button 
          type="primary" 
          :loading="submitLoading" 
          @click="handleSubmit"
          :disabled="currentRole?.is_system"
        >确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import {
  getRoles,
  createRole,
  updateRole,
  deleteRole,
  getAllPermissions,
  type Role,
  type PermissionModule
} from '@/api/operator'
import PermissionTree from '@/components/settings/PermissionTree.vue'

interface PermissionNode {
  key: string
  label: string
  children?: { key: string; label: string }[]
}

const loading = ref(false)
const roleList = ref<Role[]>([])
const allPermissions = ref<PermissionNode[]>([])

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const currentRole = ref<Role | null>(null)

const roleForm = reactive({
  name: '',
  description: '',
  permissions: [] as string[]
})

const formRules: FormRules = {
  name: [
    { required: true, message: '请输入角色名称', trigger: 'blur' },
    { min: 2, max: 32, message: '角色名称长度为2-32个字符', trigger: 'blur' }
  ]
}

onMounted(() => {
  fetchRoleList()
  fetchAllPermissions()
})

async function fetchRoleList() {
  loading.value = true
  try {
    const res = await getRoles()
    roleList.value = res || []
  } catch (error: any) {
    ElMessage.error(error.message || '获取角色列表失败')
  } finally {
    loading.value = false
  }
}

async function fetchAllPermissions() {
  try {
    const res = await getAllPermissions()
    // 转换权限数据格式为树形结构
    allPermissions.value = (res || []).map((module: PermissionModule) => ({
      key: module.module,
      label: module.module_name,
      children: module.permissions.map(p => ({
        key: p.key,
        label: p.name
      }))
    }))
  } catch (error: any) {
    console.error('获取权限列表失败:', error)
  }
}

function showCreateDialog() {
  isEdit.value = false
  currentRole.value = null
  Object.assign(roleForm, {
    name: '',
    description: '',
    permissions: []
  })
  dialogVisible.value = true
}

function showEditDialog(role: Role) {
  isEdit.value = true
  currentRole.value = role
  Object.assign(roleForm, {
    name: role.name,
    description: role.description || '',
    permissions: [...(role.permissions || [])]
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
      if (isEdit.value && currentRole.value) {
        await updateRole(currentRole.value.id, {
          name: roleForm.name,
          description: roleForm.description,
          permissions: roleForm.permissions
        })
        ElMessage.success('更新成功')
      } else {
        await createRole({
          name: roleForm.name,
          description: roleForm.description,
          permissions: roleForm.permissions
        })
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchRoleList()
    } catch (error: any) {
      ElMessage.error(error.message || '操作失败')
    } finally {
      submitLoading.value = false
    }
  })
}

async function handleDelete(role: Role) {
  if (role.is_system) {
    ElMessage.warning('系统角色不能删除')
    return
  }

  try {
    await ElMessageBox.confirm(
      `确定要删除角色"${role.name}"吗？此操作不可恢复。`,
      '提示',
      { type: 'warning' }
    )
    await deleteRole(role.id)
    ElMessage.success('删除成功')
    fetchRoleList()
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
.role-permission-page {
  .action-bar {
    margin-bottom: 16px;
  }

  .system-tag {
    margin-left: 8px;
  }

  .permission-tree-wrapper {
    width: 100%;
    max-height: 400px;
    overflow-y: auto;
    border: 1px solid #dcdfe6;
    border-radius: 4px;
    padding: 12px;
  }
}
</style>
