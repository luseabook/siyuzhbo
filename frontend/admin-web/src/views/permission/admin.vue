<template>
  <div class="admin-user-manage">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>管理员管理</span>
          <el-button type="primary" @click="handleCreate">
            <el-icon><Plus /></el-icon>
            新增管理员
          </el-button>
        </div>
      </template>

      <!-- Search Bar -->
      <div class="search-bar">
        <el-select
          v-model="searchParams.status"
          placeholder="状态筛选"
          clearable
          style="width: 150px"
          @change="handleSearch"
        >
          <el-option label="全部" value="" />
          <el-option label="启用" value="active" />
          <el-option label="禁用" value="disabled" />
        </el-select>
        <el-button type="primary" @click="handleSearch">
          <el-icon><Search /></el-icon>
          搜索
        </el-button>
      </div>

      <!-- Table -->
      <el-table :data="users" v-loading="loading" style="width: 100%">
        <el-table-column prop="username" label="用户名" width="150" />
        <el-table-column prop="real_name" label="真实姓名" width="120" />
        <el-table-column prop="email" label="邮箱" width="200" />
        <el-table-column prop="phone" label="手机号" width="150" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'danger'">
              {{ row.status === 'active' ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="last_login_at" label="最后登录" width="180">
          <template #default="{ row }">
            {{ row.last_login_at ? formatDate(row.last_login_at) : '-' }}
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
            <el-button
              size="small"
              :type="row.status === 'active' ? 'warning' : 'success'"
              link
              @click="handleToggleStatus(row)"
            >
              {{ row.status === 'active' ? '禁用' : '启用' }}
            </el-button>
            <el-popconfirm
              title="确定要删除该管理员吗？"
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
    <AdminUserForm
      v-model:visible="formVisible"
      :user="currentUser"
      @success="handleFormSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Search } from '@element-plus/icons-vue'
import { adminUserApi, type AdminUser } from '@/api/admin'
import AdminUserForm from '@/components/admin/AdminUserForm.vue'
import { formatDateTime } from '@/utils/date'

const loading = ref(false)
const users = ref<AdminUser[]>([])
const formVisible = ref(false)
const currentUser = ref<AdminUser | null>(null)

const searchParams = reactive({
  status: ''
})

const pagination = reactive({
  page: 1,
  perPage: 20,
  total: 0
})

// Format date
function formatDate(dateStr: string) {
  return formatDateTime(dateStr)
}

// Load users
async function loadUsers() {
  loading.value = true
  try {
    const params: { page: number; per_page: number; status?: string } = {
      page: pagination.page,
      per_page: pagination.perPage
    }
    if (searchParams.status) {
      params.status = searchParams.status
    }
    const res = await adminUserApi.list(params)
    users.value = res.data || []
    pagination.total = res.total || 0
  } catch (error) {
    ElMessage.error('加载管理员列表失败')
  } finally {
    loading.value = false
  }
}

// Search
function handleSearch() {
  pagination.page = 1
  loadUsers()
}

// Pagination
function handleSizeChange(size: number) {
  pagination.perPage = size
  pagination.page = 1
  loadUsers()
}

function handlePageChange(page: number) {
  pagination.page = page
  loadUsers()
}

// Create
function handleCreate() {
  currentUser.value = null
  formVisible.value = true
}

// Edit
function handleEdit(user: AdminUser) {
  currentUser.value = user
  formVisible.value = true
}

// Toggle status
async function handleToggleStatus(user: AdminUser) {
  const newStatus = user.status === 'active' ? 'disabled' : 'active'
  try {
    await adminUserApi.update(user.id, { status: newStatus })
    ElMessage.success(newStatus === 'active' ? '已启用' : '已禁用')
    loadUsers()
  } catch (error) {
    ElMessage.error('操作失败')
  }
}

// Delete
async function handleDelete(user: AdminUser) {
  try {
    await adminUserApi.delete(user.id)
    ElMessage.success('删除成功')
    loadUsers()
  } catch (error: any) {
    const msg = error.response?.data?.message || '删除失败'
    ElMessage.error(msg)
  }
}

// Form success callback
function handleFormSuccess() {
  loadUsers()
}

onMounted(() => {
  loadUsers()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.search-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.pagination-wrapper {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
