<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listTaskConfigs, createTaskConfig, updateTaskConfig, deleteTaskConfig, listTaskRecords, type TaskConfig } from '@/api/marketing'

const activeTab = ref('configs')
const loading = ref(false)
const dialogVisible = ref(false)
const editingId = ref('')

const taskTypeOptions = [
  { label: '每日签到', value: 'daily_sign' },
  { label: '分享商品', value: 'share' },
  { label: '浏览商品', value: 'browse' },
  { label: '完成购买', value: 'purchase' },
  { label: '邀请好友', value: 'invite' },
  { label: '发表评价', value: 'review' }
]

const getTypeLabel = (val: string) => taskTypeOptions.find(o => o.value === val)?.label || val

// 任务配置列表
const configs = ref<TaskConfig[]>([])

const form = reactive<Partial<TaskConfig>>({
  name: '', type: 'daily_sign', description: '',
  reward_type: 'points', reward_amount: 1, daily_limit: 1,
  is_enabled: true, sort: 0, config: '{}'
})

const resetForm = () => {
  Object.assign(form, {
    name: '', type: 'daily_sign', description: '',
    reward_type: 'points', reward_amount: 1, daily_limit: 1,
    is_enabled: true, sort: 0, config: '{}'
  })
  editingId.value = ''
}

const fetchConfigs = async () => {
  loading.value = true
  try {
    const res = await listTaskConfigs()
    configs.value = (res as any).data || res || []
  } catch { ElMessage.error('加载任务配置失败') }
  finally { loading.value = false }
}

const handleAdd = () => { resetForm(); dialogVisible.value = true }

const handleEdit = (row: TaskConfig) => {
  editingId.value = row.id
  Object.assign(form, row)
  dialogVisible.value = true
}

const handleDelete = async (row: TaskConfig) => {
  await ElMessageBox.confirm('确定删除该任务？', '提示', { type: 'warning' })
  try {
    await deleteTaskConfig(row.id)
    ElMessage.success('删除成功')
    fetchConfigs()
  } catch { ElMessage.error('删除失败') }
}

const handleSubmit = async () => {
  if (!form.name || !form.type) {
    ElMessage.warning('请填写任务名称和类型')
    return
  }
  try {
    if (editingId.value) {
      await updateTaskConfig(editingId.value, form)
      ElMessage.success('更新成功')
    } else {
      await createTaskConfig(form)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchConfigs()
  } catch { ElMessage.error('操作失败') }
}

// 完成记录
const records = ref<any[]>([])
const recordTotal = ref(0)
const recordPage = ref(1)
const recordTypeFilter = ref('')

const fetchRecords = async () => {
  loading.value = true
  try {
    const res = await listTaskRecords({ task_type: recordTypeFilter.value, page: recordPage.value, page_size: 20 })
    const data = (res as any).data || res
    records.value = data.items || []
    recordTotal.value = data.total || 0
  } catch { ElMessage.error('加载完成记录失败') }
  finally { loading.value = false }
}

const handleTabChange = (tab: string) => {
  if (tab === 'records') fetchRecords()
}

onMounted(fetchConfigs)
</script>

<template>
  <div class="task-center">
    <el-card shadow="never">
      <el-tabs v-model="activeTab" @tab-change="handleTabChange">
        <!-- 任务配置 -->
        <el-tab-pane label="任务配置" name="configs">
          <div style="display: flex; justify-content: flex-end; margin-bottom: 16px">
            <el-button type="primary" @click="handleAdd">添加任务</el-button>
          </div>

          <el-table :data="configs" v-loading="loading" stripe>
            <el-table-column prop="name" label="任务名称" min-width="150" />
            <el-table-column label="任务类型" width="120">
              <template #default="{ row }">
                <el-tag size="small">{{ getTypeLabel(row.type) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="奖励" width="120">
              <template #default="{ row }">
                <span style="color: #e6a23c; font-weight: 600">{{ row.reward_amount }}</span>
                <span style="margin-left: 4px; color: #909399">{{ row.reward_type === 'points' ? '积分' : '券' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="每日上限" width="100">
              <template #default="{ row }">{{ row.daily_limit }}次</template>
            </el-table-column>
            <el-table-column label="状态" width="80">
              <template #default="{ row }">
                <el-tag :type="row.is_enabled ? 'success' : 'info'" size="small">{{ row.is_enabled ? '启用' : '禁用' }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="160" fixed="right">
              <template #default="{ row }">
                <el-button type="primary" link size="small" @click="handleEdit(row)">编辑</el-button>
                <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <!-- 完成记录 -->
        <el-tab-pane label="完成记录" name="records">
          <div style="margin-bottom: 16px">
            <el-select v-model="recordTypeFilter" placeholder="任务类型" clearable @change="fetchRecords" style="width: 160px">
              <el-option v-for="opt in taskTypeOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
            </el-select>
          </div>
          <el-table :data="records" v-loading="loading" stripe>
            <el-table-column prop="nickname" label="用户" min-width="120" />
            <el-table-column label="任务类型" width="120">
              <template #default="{ row }">{{ getTypeLabel(row.task_type) }}</template>
            </el-table-column>
            <el-table-column label="奖励" width="100">
              <template #default="{ row }">
                <span style="color: #67c23a; font-weight: 600">+{{ row.reward_amount }}</span>
              </template>
            </el-table-column>
            <el-table-column label="完成时间" width="180">
              <template #default="{ row }">{{ new Date(row.completed_at).toLocaleString('zh-CN') }}</template>
            </el-table-column>
          </el-table>
          <div style="display: flex; justify-content: flex-end; margin-top: 16px">
            <el-pagination :current-page="recordPage" :page-size="20" :total="recordTotal" layout="total, prev, pager, next" @current-change="(p: number) => { recordPage = p; fetchRecords() }" />
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 任务配置弹窗 -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑任务' : '添加任务'" width="550px" destroy-on-close>
      <el-form :model="form" label-width="100px">
        <el-form-item label="任务名称" required>
          <el-input v-model="form.name" placeholder="例如：每日签到" />
        </el-form-item>
        <el-form-item label="任务类型" required>
          <el-select v-model="form.type" style="width: 100%" :disabled="!!editingId">
            <el-option v-for="opt in taskTypeOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="任务说明">
          <el-input v-model="form.description" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="奖励类型">
          <el-radio-group v-model="form.reward_type">
            <el-radio value="points">积分</el-radio>
            <el-radio value="coupon">优惠券</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="奖励数量">
          <el-input-number v-model="form.reward_amount" :min="0" />
        </el-form-item>
        <el-form-item label="每日上限">
          <el-input-number v-model="form.daily_limit" :min="1" />
          <span style="margin-left: 8px; color: #909399">次</span>
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="form.is_enabled" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.task-center { padding: 20px; }
</style>
