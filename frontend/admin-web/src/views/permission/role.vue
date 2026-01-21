<template>
  <div class="role-manage">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>角色管理</span>
          <el-button type="primary" @click="handleCreate">
            <el-icon><Plus /></el-icon>
            新增角色
          </el-button>
        </div>
      </template>

      <!-- Table -->
      <el-table :data="roles" v-loading="loading" style="width: 100%">
        <el-table-column prop="name" label="角色名称" width="150" />
        <el-table-column prop="description" label="描述" min-width="200">
          <template #default="{ row }">
            {{ row.description || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="权限数量" width="120">
          <template #default="{ row }">
            <el-tag type="info">{{ row.permissions?.length || 0 }} 个权限</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="handleEdit(row)">
              编辑
            </el-button>
            <el-button size="small" type="info" link @click="handleViewPermissions(row)">
              查看权限
            </el-button>
            <el-popconfirm
              title="确定要删除该角色吗？"
              @confirm="handleDelete(row)"
            >
              <template #reference>
                <el-button size="small" type="danger" link>删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <!-- Pagination -->
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.perPage"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>

    <!-- Form Dialog -->
    <RoleForm
      v-model:visible="formVisible"
      :role="currentRole"
      @success="handleFormSuccess"
    />

    <!-- Permission View Dialog -->
    <el-dialog
      v-model="permissionDialogVisible"
      title="角色权限详情"
      width="600px"
    >
      <div v-if="viewingRole">
        <div class="permission-header">
          <span class="role-name">{{ viewingRole.name }}</span>
          <el-tag type="info">共 {{ viewingRole.permissions?.length || 0 }} 个权限</el-tag>
        </div>
        <el-divider />
        <div v-if="viewingRole.permissions?.length" class="permission-list">
          <div
            v-for="group in groupedViewPermissions"
            :key="group.module"
            class="permission-group"
          >
            <div class="group-title">{{ group.moduleName }}</div>
            <div class="group-permissions">
              <el-tag
                v-for="perm in group.permissions"
                :key="perm.code"
                size="small"
                class="permission-tag"
              >
                {{ perm.name }}
              </el-tag>
            </div>
          </div>
        </div>
        <el-empty v-else description="暂无权限" />
      </div>
      <template #footer>
        <el-button @click="permissionDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { roleApi, type Role, type Permission } from '@/api/admin'
import RoleForm from '@/components/admin/RoleForm.vue'
import { formatDateTime } from '@/utils/date'

const loading = ref(false)
const roles = ref<Role[]>([])
const formVisible = ref(false)
const currentRole = ref<Role | null>(null)
const permissionDialogVisible = ref(false)
const viewingRole = ref<Role | null>(null)
const allPermissions = ref<Permission[]>([])

const pagination = reactive({
  page: 1,
  perPage: 20,
  total: 0
})

// Module name mapping
const moduleNames: Record<string, string> = {
  system: '系统管理',
  tenant: '租户管理',
  traffic: '流量管理',
  key: '密钥管理'
}

// Group permissions for viewing
const groupedViewPermissions = computed(() => {
  if (!viewingRole.value?.permissions || !allPermissions.value.length) return []
  
  const rolePermCodes = viewingRole.value.permissions
  const groups: Record<string, { module: string; moduleName: string; permissions: Permission[] }> = {}
  
  allPermissions.value.forEach(perm => {
    if (rolePermCodes.includes(perm.code)) {
      if (!groups[perm.module]) {
        groups[perm.module] = {
          module: perm.module,
          moduleName: moduleNames[perm.module] || perm.module,
          permissions: []
        }
      }
      groups[perm.module].permissions.push(perm)
    }
  })
  
  return Object.values(groups)
})

// Format date
function formatDate(dateStr: string) {
  return formatDateTime(dateStr)
}

// Load roles
async function loadRoles() {
  loading.value = true
  try {
    const res = await roleApi.list({
      page: pagination.page,
      per_page: pagination.perPage
    })
    roles.value = res.data || []
    pagination.total = res.total || 0
  } catch (error) {
    ElMessage.error('加载角色列表失败')
  } finally {
    loading.value = false
  }
}

// Load all permissions
async function loadPermissions() {
  try {
    const res = await roleApi.getPermissions()
    allPermissions.value = res || []
  } catch (error) {
    console.error('Failed to load permissions:', error)
  }
}

// Pagination
function handleSizeChange(size: number) {
  pagination.perPage = size
  pagination.page = 1
  loadRoles()
}

function handlePageChange(page: number) {
  pagination.page = page
  loadRoles()
}

// Create
function handleCreate() {
  currentRole.value = null
  formVisible.value = true
}

// Edit
function handleEdit(role: Role) {
  currentRole.value = role
  formVisible.value = true
}

// View permissions
function handleViewPermissions(role: Role) {
  viewingRole.value = role
  permissionDialogVisible.value = true
}

// Delete
async function handleDelete(role: Role) {
  try {
    await roleApi.delete(role.id)
    ElMessage.success('删除成功')
    loadRoles()
  } catch (error: any) {
    const msg = error.response?.data?.message || '删除失败'
    ElMessage.error(msg)
  }
}

// Form success callback
function handleFormSuccess() {
  loadRoles()
}

onMounted(() => {
  loadRoles()
  loadPermissions()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.permission-header {
  display: flex;
  align-items: center;
  gap: 12px;
}

.role-name {
  font-size: 16px;
  font-weight: 600;
}

.permission-list {
  max-height: 400px;
  overflow-y: auto;
}

.permission-group {
  margin-bottom: 16px;
}

.group-title {
  font-weight: 600;
  margin-bottom: 8px;
  color: #606266;
}

.group-permissions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.permission-tag {
  margin: 0;
}
</style>
