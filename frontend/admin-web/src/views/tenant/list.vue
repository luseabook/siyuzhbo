<template>
  <div class="tenant-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>租户管理</span>
          <el-button type="primary" @click="showCreateDialog">
            <el-icon><Plus /></el-icon>
            新增租户
          </el-button>
        </div>
      </template>

      <!-- Search Bar -->
      <div class="search-bar">
        <el-input
          v-model="searchParams.name"
          placeholder="租户名称"
          clearable
          style="width: 200px"
          @keyup.enter="handleSearch"
        />
        <el-select
          v-model="searchParams.status"
          placeholder="状态筛选"
          clearable
          style="width: 150px"
          @change="handleSearch"
        >
          <el-option label="全部" value="" />
          <el-option label="待审核" value="pending" />
          <el-option label="已启用" value="active" />
          <el-option label="已禁用" value="disabled" />
        </el-select>
        <el-button type="primary" @click="handleSearch">
          <el-icon><Search /></el-icon>
          搜索
        </el-button>
      </div>

      <!-- Table -->
      <el-table :data="tenants" v-loading="loading" style="width: 100%">
        <el-table-column prop="id" label="ID" width="200">
          <template #default="{ row }">
            <el-text truncated>{{ row.id }}</el-text>
          </template>
        </el-table-column>
        <el-table-column prop="name" label="名称" min-width="150" />
        <el-table-column prop="contact_name" label="联系人" width="120" />
        <el-table-column prop="contact_phone" label="联系电话" width="140" />
        <el-table-column prop="email" label="邮箱" width="180" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">{{ getStatusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="300" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="viewDetail(row)">
              详情
            </el-button>
            <el-button
              v-if="row.status === 'active'"
              size="small"
              type="success"
              link
              @click="openTenantConsole(row)"
            >
              进入后台
            </el-button>
            <el-button 
              size="small" 
              type="info" 
              link 
              @click="showQuotaDialog(row)"
              v-if="row.status === 'active'"
            >
              配额
            </el-button>
            <el-button 
              size="small" 
              type="success" 
              link 
              @click="showAuditDialog(row)" 
              v-if="row.status === 'pending'"
            >
              审核
            </el-button>
            <el-button 
              size="small" 
              type="warning" 
              link 
              @click="disableTenant(row)" 
              v-if="row.status === 'active'"
            >
              禁用
            </el-button>
            <el-button 
              size="small" 
              type="success" 
              link 
              @click="enableTenant(row)" 
              v-if="row.status === 'disabled'"
            >
              启用
            </el-button>
            <el-popconfirm
              :title="`确定要删除租户 '${row.name}' 吗？此操作不可恢复！`"
              confirm-button-text="确定删除"
              cancel-button-text="取消"
              confirm-button-type="danger"
              @confirm="deleteTenant(row)"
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

    <!-- Create Dialog -->
    <el-dialog v-model="createDialogVisible" title="新增租户" width="500px">
      <el-form :model="createForm" :rules="createRules" ref="createFormRef" label-width="100px">
        <el-form-item label="租户名称" prop="name">
          <el-input v-model="createForm.name" placeholder="请输入租户名称" />
        </el-form-item>
        <el-form-item label="联系人" prop="contact_name">
          <el-input v-model="createForm.contact_name" placeholder="请输入联系人姓名" />
        </el-form-item>
        <el-form-item label="联系电话" prop="contact_phone">
          <el-input v-model="createForm.contact_phone" placeholder="请输入联系电话" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="createForm.email" placeholder="请输入邮箱地址" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="creating">确定</el-button>
      </template>
    </el-dialog>

    <!-- Audit Dialog -->
    <TenantAuditForm
      v-model="auditDialogVisible"
      :tenant="currentTenant"
      @success="handleAuditSuccess"
    />

    <!-- Quota Management Dialog -->
    <TenantQuotaForm
      v-model="quotaDialogVisible"
      :tenant-id="currentTenantId"
      @success="handleQuotaSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Search } from '@element-plus/icons-vue'
import { tenantApi, type Tenant, type CreateTenantRequest } from '@/api/tenant'
import TenantAuditForm from '@/components/tenant/TenantAuditForm.vue'
import TenantQuotaForm from '@/components/tenant/TenantQuotaForm.vue'
import { formatDateTime } from '@/utils/date'
import { buildTenantConsoleUrl } from '@/utils/tenantConsole'

const router = useRouter()

const loading = ref(false)
const creating = ref(false)
const tenants = ref<Tenant[]>([])
const createDialogVisible = ref(false)
const createFormRef = ref<FormInstance>()
const auditDialogVisible = ref(false)
const quotaDialogVisible = ref(false)
const currentTenant = ref<Tenant | null>(null)
const currentTenantId = ref('')

const searchParams = reactive({
  name: '',
  status: ''
})

const pagination = reactive({
  page: 1,
  perPage: 20,
  total: 0
})

const createForm = reactive<CreateTenantRequest>({
  name: '',
  contact_name: '',
  contact_phone: '',
  email: ''
})

const createRules: FormRules = {
  name: [{ required: true, message: '请输入租户名称', trigger: 'blur' }],
  contact_name: [{ required: true, message: '请输入联系人姓名', trigger: 'blur' }],
  contact_phone: [{ required: true, message: '请输入联系电话', trigger: 'blur' }],
  email: [
    { required: true, message: '请输入邮箱地址', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ]
}

// Format date
function formatDate(dateStr: string) {
  return formatDateTime(dateStr)
}

// Get status type
function getStatusType(status: string) {
  const map: Record<string, string> = {
    pending: 'warning',
    active: 'success',
    disabled: 'danger'
  }
  return map[status] || 'info'
}

// Get status text
function getStatusText(status: string) {
  const map: Record<string, string> = {
    pending: '待审核',
    active: '已启用',
    disabled: '已禁用'
  }
  return map[status] || '未知'
}

// Load tenants
async function loadTenants() {
  loading.value = true
  try {
    const res = await tenantApi.list({
      page: pagination.page,
      per_page: pagination.perPage,
      status: searchParams.status,
      name: searchParams.name
    })
    tenants.value = res.data || []
    pagination.total = res.total || 0
  } catch (error) {
    ElMessage.error('加载租户列表失败')
  } finally {
    loading.value = false
  }
}

// Search
function handleSearch() {
  pagination.page = 1
  loadTenants()
}

// Pagination
function handleSizeChange(size: number) {
  pagination.perPage = size
  pagination.page = 1
  loadTenants()
}

function handlePageChange(page: number) {
  pagination.page = page
  loadTenants()
}

// View detail
function viewDetail(tenant: Tenant) {
  router.push(`/tenants/${tenant.id}`)
}

function openTenantConsole(tenant: Tenant) {
  window.open(buildTenantConsoleUrl(window.location.origin, tenant.id), '_blank', 'noopener,noreferrer')
}

// Show create dialog
function showCreateDialog() {
  createForm.name = ''
  createForm.contact_name = ''
  createForm.contact_phone = ''
  createForm.email = ''
  createDialogVisible.value = true
}

// Create tenant
async function handleCreate() {
  if (!createFormRef.value) return
  
  await createFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    creating.value = true
    try {
      await tenantApi.create(createForm)
      ElMessage.success('创建成功')
      createDialogVisible.value = false
      loadTenants()
    } catch (error: any) {
      const msg = error.response?.data?.message || '创建失败'
      ElMessage.error(msg)
    } finally {
      creating.value = false
    }
  })
}

// Show audit dialog
function showAuditDialog(tenant: Tenant) {
  currentTenant.value = tenant
  auditDialogVisible.value = true
}

// Handle audit success
function handleAuditSuccess() {
  loadTenants()
}

// Show quota dialog
function showQuotaDialog(tenant: Tenant) {
  currentTenantId.value = tenant.id
  quotaDialogVisible.value = true
}

// Handle quota success
function handleQuotaSuccess() {
  // Quota updated, no need to reload list
}

// Disable tenant
async function disableTenant(tenant: Tenant) {
  try {
    await ElMessageBox.confirm(`确定要禁用租户 "${tenant.name}" 吗？`, '确认禁用', {
      type: 'warning'
    })
    await tenantApi.disable(tenant.id)
    ElMessage.success('已禁用')
    loadTenants()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '操作失败')
    }
  }
}

// Enable tenant
async function enableTenant(tenant: Tenant) {
  try {
    await ElMessageBox.confirm(`确定要启用租户 "${tenant.name}" 吗？`, '确认启用', {
      type: 'warning'
    })
    await tenantApi.enable(tenant.id)
    ElMessage.success('已启用')
    loadTenants()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.message || '操作失败')
    }
  }
}

// Delete tenant
async function deleteTenant(tenant: Tenant) {
  try {
    await tenantApi.delete(tenant.id)
    ElMessage.success('删除成功')
    loadTenants()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || '删除失败')
  }
}

onMounted(() => {
  loadTenants()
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
