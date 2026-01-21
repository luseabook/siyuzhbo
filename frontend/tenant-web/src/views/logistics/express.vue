<template>
  <div class="express-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>快递公司管理</span>
          <el-button type="primary" @click="handleCreate">添加快递公司</el-button>
        </div>
      </template>

      <!-- 筛选区域 -->
      <div class="filter-container">
        <el-form :inline="true" :model="filterForm" class="filter-form">
          <el-form-item label="公司名称">
            <el-input 
              v-model="filterForm.name" 
              placeholder="请输入公司名称" 
              clearable 
              @keyup.enter="handleSearch" 
            />
          </el-form-item>
          <el-form-item label="启用状态">
            <el-select v-model="filterForm.is_enabled" placeholder="全部状态" clearable style="width: 120px">
              <el-option label="已启用" :value="true" />
              <el-option label="已禁用" :value="false" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">搜索</el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 快递公司表格 -->
      <el-table :data="expressList" v-loading="loading">
        <el-table-column label="ID" width="90" align="center">
          <template #default="{ row }">
            <el-tooltip :content="row.id" placement="top">
              <span class="id-text">{{ row.id.substring(0, 8) }}...</span>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column label="Logo" width="70" align="center">
          <template #default="{ row }">
            <el-image 
              v-if="row.logo" 
              :src="row.logo" 
              fit="contain"
              style="width: 40px; height: 40px;"
            />
            <span v-else class="no-logo">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="name" label="公司名称" min-width="120" />
        <el-table-column prop="code" label="编码" width="80" align="center" />
        <el-table-column prop="sort" label="排序" width="70" align="center" />
        <el-table-column label="状态" width="80" align="center">
          <template #default="{ row }">
            <el-tag :type="row.is_enabled ? 'success' : 'info'">
              {{ row.is_enabled ? '已启用' : '已禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="默认" width="70" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.is_default" type="warning">默认</el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="160" align="center">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="handleEdit(row)">编辑</el-button>
            <el-button 
              link 
              :type="row.is_enabled ? 'warning' : 'success'" 
              @click="handleToggleStatus(row)"
            >
              {{ row.is_enabled ? '禁用' : '启用' }}
            </el-button>
            <el-button 
              v-if="!row.is_default"
              link 
              type="primary" 
              @click="handleSetDefault(row)"
            >
              设为默认
            </el-button>
            <el-button link type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.per_page"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>

    <!-- 快递公司表单弹窗 -->
    <ExpressForm
      v-model="formVisible"
      :express-id="editingExpressId"
      @success="handleFormSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import ExpressForm from '@/components/logistics/ExpressForm.vue'
import {
  type ExpressCompany,
  type ExpressCompanyFilter,
  getExpressCompanyList,
  deleteExpressCompany,
  enableExpressCompany,
  disableExpressCompany,
  setExpressCompanyDefault
} from '@/api/express'

// State
const loading = ref(false)
const expressList = ref<ExpressCompany[]>([])
const formVisible = ref(false)
const editingExpressId = ref<string>()

// Filter form
const filterForm = reactive<ExpressCompanyFilter>({
  name: '',
  is_enabled: undefined
})

// Pagination
const pagination = reactive({
  page: 1,
  per_page: 10,
  total: 0
})

// Format date helper
function formatDate(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

// Load express companies with pagination and filters
async function loadExpressList() {
  loading.value = true
  try {
    const params: ExpressCompanyFilter = {
      page: pagination.page,
      per_page: pagination.per_page
    }
    if (filterForm.name) {
      params.name = filterForm.name
    }
    if (filterForm.is_enabled !== undefined && filterForm.is_enabled !== null) {
      params.is_enabled = filterForm.is_enabled
    }
    
    const res = await getExpressCompanyList(params)
    expressList.value = res.data || []
    pagination.total = res.total || 0
  } catch (error: any) {
    console.error('Failed to load express companies:', error)
    ElMessage.error(error?.response?.data?.message || '加载快递公司列表失败')
    expressList.value = []
    pagination.total = 0
  } finally {
    loading.value = false
  }
}

// Event handlers
function handleSearch() {
  pagination.page = 1
  loadExpressList()
}

function handleReset() {
  filterForm.name = ''
  filterForm.is_enabled = undefined
  handleSearch()
}

function handleSizeChange() {
  pagination.page = 1
  loadExpressList()
}

function handlePageChange() {
  loadExpressList()
}

function handleCreate() {
  editingExpressId.value = undefined
  formVisible.value = true
}

function handleEdit(row: ExpressCompany) {
  editingExpressId.value = row.id
  formVisible.value = true
}

async function handleToggleStatus(row: ExpressCompany) {
  const action = row.is_enabled ? '禁用' : '启用'
  
  try {
    await ElMessageBox.confirm(`确定要${action}该快递公司吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    if (row.is_enabled) {
      await disableExpressCompany(row.id)
    } else {
      await enableExpressCompany(row.id)
    }
    ElMessage.success(`${action}成功`)
    loadExpressList()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(`${action}失败`)
    }
  }
}

async function handleSetDefault(row: ExpressCompany) {
  try {
    await ElMessageBox.confirm(`确定要将"${row.name}"设为默认快递公司吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await setExpressCompanyDefault(row.id)
    ElMessage.success('设置成功')
    loadExpressList()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('设置失败')
    }
  }
}

async function handleDelete(row: ExpressCompany) {
  try {
    await ElMessageBox.confirm('确定要删除该快递公司吗？删除后不可恢复', '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await deleteExpressCompany(row.id)
    ElMessage.success('删除成功')
    loadExpressList()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

function handleFormSuccess() {
  loadExpressList()
}

// Initialize
onMounted(() => {
  loadExpressList()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-container {
  margin-bottom: 16px;
}

.filter-form {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.no-logo {
  color: #909399;
  font-size: 12px;
}

.id-text {
  color: #909399;
  font-size: 12px;
  cursor: pointer;
}

.pagination-container {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
