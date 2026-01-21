<template>
  <div class="freight-template-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>运费模板管理</span>
          <el-button type="primary" @click="handleCreate">添加运费模板</el-button>
        </div>
      </template>

      <!-- 筛选区域 -->
      <div class="filter-container">
        <el-form :inline="true" :model="filterForm" class="filter-form">
          <el-form-item label="模板名称">
            <el-input 
              v-model="filterForm.name" 
              placeholder="请输入模板名称" 
              clearable 
              @keyup.enter="handleSearch" 
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">搜索</el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 运费模板表格 -->
      <el-table :data="templateList" v-loading="loading">
        <el-table-column label="ID" width="90" align="center">
          <template #default="{ row }">
            <el-tooltip :content="row.id" placement="top">
              <span class="id-text">{{ row.id.substring(0, 8) }}...</span>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column prop="name" label="模板名称" min-width="120" />
        <el-table-column label="计费方式" width="120">
          <template #default="{ row }">
            <el-tag :type="row.charge_type === 'piece' ? 'primary' : 'success'">
              {{ row.charge_type === 'piece' ? '按件计费' : '按重量计费' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="配送区域" width="120">
          <template #default="{ row }">
            <span>{{ (row.regions || []).length }} 个区域</span>
          </template>
        </el-table-column>
        <el-table-column label="包邮规则" width="120">
          <template #default="{ row }">
            <span v-if="(row.free_rules || []).length > 0">
              {{ (row.free_rules || []).length }} 条规则
            </span>
            <span v-else class="no-rule">无</span>
          </template>
        </el-table-column>
        <el-table-column prop="sort" label="排序" width="70" align="center" />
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
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="handleEdit(row)">编辑</el-button>
            <el-button link type="primary" @click="handleView(row)">查看详情</el-button>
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

    <!-- 运费模板表单抽屉 -->
    <FreightTemplateForm
      v-model="formVisible"
      :template-id="editingTemplateId"
      @success="handleFormSuccess"
    />

    <!-- 详情弹窗 -->
    <el-dialog
      v-model="detailVisible"
      title="运费模板详情"
      width="700px"
    >
      <div v-if="detailData" class="detail-content">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="模板名称">{{ detailData.name }}</el-descriptions-item>
          <el-descriptions-item label="计费方式">
            <el-tag :type="detailData.charge_type === 'piece' ? 'primary' : 'success'">
              {{ detailData.charge_type === 'piece' ? '按件计费' : '按重量计费' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="排序">{{ detailData.sort }}</el-descriptions-item>
          <el-descriptions-item label="是否默认">
            <el-tag v-if="detailData.is_default" type="warning">是</el-tag>
            <span v-else>否</span>
          </el-descriptions-item>
          <el-descriptions-item label="创建时间" :span="2">{{ formatDate(detailData.created_at) }}</el-descriptions-item>
        </el-descriptions>

        <div class="detail-section" v-if="detailData.regions && detailData.regions.length > 0">
          <h4>配送区域规则</h4>
          <el-table :data="detailData.regions" border size="small">
            <el-table-column label="配送区域" min-width="200">
              <template #default="{ row }">
                {{ (row.regions || []).join('、') || '全国' }}
              </template>
            </el-table-column>
            <el-table-column :label="detailData.charge_type === 'piece' ? '首件' : '首重'" width="100">
              <template #default="{ row }">
                {{ row.first_unit }}{{ detailData.charge_type === 'piece' ? '件' : 'kg' }}
              </template>
            </el-table-column>
            <el-table-column label="首费" width="100">
              <template #default="{ row }">
                ¥{{ row.first_price }}
              </template>
            </el-table-column>
            <el-table-column :label="detailData.charge_type === 'piece' ? '续件' : '续重'" width="100">
              <template #default="{ row }">
                {{ row.continue_unit }}{{ detailData.charge_type === 'piece' ? '件' : 'kg' }}
              </template>
            </el-table-column>
            <el-table-column label="续费" width="100">
              <template #default="{ row }">
                ¥{{ row.continue_price }}
              </template>
            </el-table-column>
          </el-table>
        </div>

        <div class="detail-section" v-if="detailData.free_rules && detailData.free_rules.length > 0">
          <h4>包邮规则</h4>
          <el-table :data="detailData.free_rules" border size="small">
            <el-table-column label="包邮区域" min-width="200">
              <template #default="{ row }">
                {{ (row.regions || []).join('、') || '全国' }}
              </template>
            </el-table-column>
            <el-table-column label="包邮条件" width="150">
              <template #default="{ row }">
                {{ row.free_type === 'amount' ? '满金额包邮' : '满件数包邮' }}
              </template>
            </el-table-column>
            <el-table-column label="条件值" width="150">
              <template #default="{ row }">
                {{ row.free_type === 'amount' ? `¥${row.free_value}` : `${row.free_value}件` }}
              </template>
            </el-table-column>
          </el-table>
        </div>

        <div class="detail-section" v-if="detailData.no_delivery && detailData.no_delivery.length > 0">
          <h4>不配送区域</h4>
          <div class="no-delivery-tags">
            <el-tag v-for="region in detailData.no_delivery" :key="region" type="danger" class="region-tag">
              {{ region }}
            </el-tag>
          </div>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import FreightTemplateForm from '@/components/logistics/FreightTemplateForm.vue'
import {
  type FreightTemplate,
  type FreightTemplateFilter,
  getFreightTemplateList,
  getFreightTemplate,
  deleteFreightTemplate
} from '@/api/freight'

// State
const loading = ref(false)
const templateList = ref<FreightTemplate[]>([])
const formVisible = ref(false)
const editingTemplateId = ref<string>()
const detailVisible = ref(false)
const detailData = ref<FreightTemplate | null>(null)

// Filter form
const filterForm = reactive<FreightTemplateFilter>({
  name: ''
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

// Load freight templates with pagination and filters
async function loadTemplateList() {
  loading.value = true
  try {
    const params: FreightTemplateFilter = {
      page: pagination.page,
      per_page: pagination.per_page
    }
    if (filterForm.name) {
      params.name = filterForm.name
    }
    
    const res = await getFreightTemplateList(params)
    templateList.value = res.data || []
    pagination.total = res.total || 0
  } catch (error: any) {
    console.error('Failed to load freight templates:', error)
    ElMessage.error(error?.response?.data?.message || '加载运费模板列表失败')
    templateList.value = []
    pagination.total = 0
  } finally {
    loading.value = false
  }
}

// Event handlers
function handleSearch() {
  pagination.page = 1
  loadTemplateList()
}

function handleReset() {
  filterForm.name = ''
  handleSearch()
}

function handleSizeChange() {
  pagination.page = 1
  loadTemplateList()
}

function handlePageChange() {
  loadTemplateList()
}

function handleCreate() {
  editingTemplateId.value = undefined
  formVisible.value = true
}

function handleEdit(row: FreightTemplate) {
  editingTemplateId.value = row.id
  formVisible.value = true
}

async function handleView(row: FreightTemplate) {
  try {
    const data = await getFreightTemplate(row.id)
    detailData.value = data
    detailVisible.value = true
  } catch (error) {
    ElMessage.error('加载模板详情失败')
  }
}

async function handleDelete(row: FreightTemplate) {
  try {
    await ElMessageBox.confirm('确定要删除该运费模板吗？删除后不可恢复', '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await deleteFreightTemplate(row.id)
    ElMessage.success('删除成功')
    loadTemplateList()
  } catch (error: any) {
    if (error !== 'cancel') {
      const msg = error?.response?.data?.message || '删除失败'
      ElMessage.error(msg)
    }
  }
}

function handleFormSuccess() {
  loadTemplateList()
}

// Initialize
onMounted(() => {
  loadTemplateList()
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

.no-rule {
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

.detail-content {
  padding: 0 10px;
}

.detail-section {
  margin-top: 20px;
}

.detail-section h4 {
  margin-bottom: 12px;
  color: #303133;
  font-size: 14px;
}

.no-delivery-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.region-tag {
  margin-right: 0;
}
</style>
