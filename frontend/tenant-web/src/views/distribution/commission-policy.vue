<template>
  <div class="commission-policy-page">
    <!-- 操作按钮区 -->
    <div class="action-bar">
      <el-button type="primary" @click="showCreateDialog">
        <el-icon><Plus /></el-icon>
        新建分佣政策
      </el-button>
    </div>

    <!-- 政策列表 -->
    <el-card shadow="never">
      <el-table :data="policyList" v-loading="loading">
        <el-table-column label="政策名称" prop="name" min-width="150">
          <template #default="{ row }">
            <span>{{ row.name }}</span>
            <el-tag v-if="row.is_default" type="success" size="small" style="margin-left: 8px">默认</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="一级佣金" prop="level1_rate" width="100">
          <template #default="{ row }">
            {{ row.level1_rate }}%
          </template>
        </el-table-column>
        <el-table-column label="二级佣金" prop="level2_rate" width="100">
          <template #default="{ row }">
            {{ row.level2_rate }}%
          </template>
        </el-table-column>
        <el-table-column label="团队佣金" prop="team_rate" width="100">
          <template #default="{ row }">
            {{ row.team_rate }}%
          </template>
        </el-table-column>
        <el-table-column label="总监佣金" prop="director_rate" width="100">
          <template #default="{ row }">
            {{ row.director_rate }}%
          </template>
        </el-table-column>
        <el-table-column label="关联推广员" prop="promoter_count" width="100">
          <template #default="{ row }">
            {{ row.promoter_count || 0 }}人
          </template>
        </el-table-column>
        <el-table-column label="状态" prop="status" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" prop="created_at" width="160">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="showEditDialog(row)">编辑</el-button>
            <el-button link type="primary" @click="handleSetDefault(row)" v-if="!row.is_default">设为默认</el-button>
            <el-button link type="danger" @click="handleDelete(row)" :disabled="row.promoter_count > 0">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-wrapper">
        <el-pagination v-model:current-page="pagination.page" v-model:page-size="pagination.pageSize" :total="pagination.total" :page-sizes="[10, 20, 50]" layout="total, sizes, prev, pager, next" @size-change="fetchPolicyList" @current-change="fetchPolicyList" />
      </div>
    </el-card>

    <!-- 创建/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑分佣政策' : '新建分佣政策'" width="500px">
      <el-form ref="formRef" :model="policyForm" :rules="formRules" label-width="100px">
        <el-form-item label="政策名称" prop="name">
          <el-input v-model="policyForm.name" placeholder="请输入政策名称" />
        </el-form-item>
        <el-form-item label="政策描述" prop="description">
          <el-input v-model="policyForm.description" type="textarea" :rows="2" placeholder="请输入政策描述（选填）" />
        </el-form-item>
        <el-form-item label="一级佣金" prop="level1_rate">
          <el-input-number v-model="policyForm.level1_rate" :min="0" :max="100" :precision="2" :step="0.5" />
          <span style="margin-left: 8px">%</span>
        </el-form-item>
        <el-form-item label="二级佣金" prop="level2_rate">
          <el-input-number v-model="policyForm.level2_rate" :min="0" :max="100" :precision="2" :step="0.5" />
          <span style="margin-left: 8px">%</span>
        </el-form-item>
        <el-form-item label="团队佣金" prop="team_rate">
          <el-input-number v-model="policyForm.team_rate" :min="0" :max="100" :precision="2" :step="0.5" />
          <span style="margin-left: 8px">%</span>
        </el-form-item>
        <el-form-item label="总监佣金" prop="director_rate">
          <el-input-number v-model="policyForm.director_rate" :min="0" :max="100" :precision="2" :step="0.5" />
          <span style="margin-left: 8px">%</span>
        </el-form-item>
        <el-form-item label="设为默认" prop="is_default">
          <el-switch v-model="policyForm.is_default" />
          <span style="margin-left: 8px; color: #999; font-size: 12px">未关联政策的推广员将使用默认政策</span>
        </el-form-item>
        <el-form-item label="状态" prop="status" v-if="isEdit">
          <el-switch v-model="policyForm.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import request from '@/utils/request'

interface CommissionPolicy {
  id: string
  name: string
  description: string
  level1_rate: number
  level2_rate: number
  team_rate: number
  director_rate: number
  is_default: boolean
  status: number
  promoter_count: number
  created_at: string
}

const loading = ref(false)
const policyList = ref<CommissionPolicy[]>([])

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const formRef = ref<FormInstance>()
const currentPolicy = ref<CommissionPolicy | null>(null)

const policyForm = reactive({
  name: '',
  description: '',
  level1_rate: 10,
  level2_rate: 5,
  team_rate: 0,
  director_rate: 0,
  is_default: false,
  status: 1
})

const formRules: FormRules = {
  name: [{ required: true, message: '请输入政策名称', trigger: 'blur' }]
}

onMounted(() => {
  fetchPolicyList()
})

async function fetchPolicyList() {
  loading.value = true
  try {
    const res = await request.get('/distribution/commission-policies', {
      params: {
        page: pagination.page,
        page_size: pagination.pageSize
      }
    })
    policyList.value = res.data?.list || []
    pagination.total = res.data?.total || 0
  } catch (error: any) {
    ElMessage.error(error.message || '获取政策列表失败')
  } finally {
    loading.value = false
  }
}

function showCreateDialog() {
  isEdit.value = false
  currentPolicy.value = null
  Object.assign(policyForm, {
    name: '',
    description: '',
    level1_rate: 10,
    level2_rate: 5,
    team_rate: 0,
    director_rate: 0,
    is_default: false,
    status: 1
  })
  dialogVisible.value = true
}

function showEditDialog(policy: CommissionPolicy) {
  isEdit.value = true
  currentPolicy.value = policy
  Object.assign(policyForm, {
    name: policy.name,
    description: policy.description,
    level1_rate: Number(policy.level1_rate) || 0,
    level2_rate: Number(policy.level2_rate) || 0,
    team_rate: Number(policy.team_rate) || 0,
    director_rate: Number(policy.director_rate) || 0,
    is_default: policy.is_default,
    status: policy.status
  })
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return

    submitLoading.value = true
    try {
      if (isEdit.value && currentPolicy.value) {
        await request.put(`/distribution/commission-policies/${currentPolicy.value.id}`, policyForm)
        ElMessage.success('更新成功')
      } else {
        await request.post('/distribution/commission-policies', policyForm)
        ElMessage.success('创建成功')
      }
      dialogVisible.value = false
      fetchPolicyList()
    } catch (error: any) {
      ElMessage.error(error.message || '操作失败')
    } finally {
      submitLoading.value = false
    }
  })
}

async function handleSetDefault(policy: CommissionPolicy) {
  try {
    await ElMessageBox.confirm(`确定要将"${policy.name}"设为默认政策吗？`, '提示', {
      type: 'warning'
    })
    await request.post(`/distribution/commission-policies/${policy.id}/default`)
    ElMessage.success('设置成功')
    fetchPolicyList()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '设置失败')
    }
  }
}

async function handleDelete(policy: CommissionPolicy) {
  if (policy.promoter_count > 0) {
    ElMessage.warning('该政策已关联推广员，无法删除')
    return
  }

  try {
    await ElMessageBox.confirm(`确定要删除政策"${policy.name}"吗？`, '提示', {
      type: 'warning'
    })
    await request.delete(`/distribution/commission-policies/${policy.id}`)
    ElMessage.success('删除成功')
    fetchPolicyList()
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
.commission-policy-page {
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
