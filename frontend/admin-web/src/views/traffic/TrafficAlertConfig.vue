<template>
  <div class="traffic-alert-config">
    <!-- Page Header -->
    <div class="page-header">
      <h2>告警配置</h2>
      <div class="header-actions">
        <el-button type="primary" @click="handleCreate">
          <el-icon><Plus /></el-icon>
          新建规则
        </el-button>
      </div>
    </div>

    <!-- Alert Rules List - Requirements: 8.1 -->
    <el-card class="rules-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span><el-icon><Bell /></el-icon> 告警规则列表</span>
          <el-button type="primary" link size="small" @click="loadAlertRules">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <el-table
        v-loading="loading"
        :data="alertRules"
        stripe
        style="width: 100%"
      >
        <el-table-column prop="name" label="规则名称" min-width="150">
          <template #default="{ row }">
            <div class="rule-name">
              <el-icon :color="getAlertLevelColor(row.alert_level)"><Warning /></el-icon>
              {{ row.name }}
            </div>
          </template>
        </el-table-column>

        <el-table-column prop="rule_type" label="规则类型" width="120">
          <template #default="{ row }">
            <el-tag :type="row.rule_type === 'threshold' ? 'primary' : 'warning'" size="small">
              {{ getRuleTypeLabel(row.rule_type) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="阈值" width="150">
          <template #default="{ row }">
            <span v-if="row.rule_type === 'threshold'">
              {{ formatTrafficBytes(row.threshold_bytes || 0) }}
            </span>
            <span v-else>
              {{ row.threshold_percentage }}%
            </span>
          </template>
        </el-table-column>

        <el-table-column prop="time_window_minutes" label="时间窗口" width="100">
          <template #default="{ row }">
            {{ row.time_window_minutes }} 分钟
          </template>
        </el-table-column>

        <el-table-column prop="alert_level" label="告警级别" width="100">
          <template #default="{ row }">
            <el-tag :type="getAlertLevelTagType(row.alert_level)" size="small">
              {{ getAlertLevelLabel(row.alert_level) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="is_enabled" label="状态" width="80">
          <template #default="{ row }">
            <el-switch
              v-model="row.is_enabled"
              @change="handleToggleEnabled(row)"
              :loading="row._toggling"
            />
          </template>
        </el-table-column>

        <el-table-column label="通知渠道" min-width="150">
          <template #default="{ row }">
            <div class="notify-channels">
              <el-tag
                v-for="channel in (row.notify_channels || []).filter((c: NotifyChannel) => c.enabled)"
                :key="channel.type"
                size="small"
                type="info"
                class="channel-tag"
              >
                {{ getChannelLabel(channel.type) }}
              </el-tag>
              <span v-if="!row.notify_channels?.length" class="no-channel">未配置</span>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleEdit(row)">
              编辑
            </el-button>
            <el-button type="danger" link size="small" @click="handleDelete(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-if="!loading && alertRules.length === 0" description="暂无告警规则" />
    </el-card>

    <!-- Create/Edit Dialog - Requirements: 8.2, 8.3 -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEditing ? '编辑告警规则' : '新建告警规则'"
      width="600px"
      :close-on-click-modal="false"
      @close="resetForm"
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="formRules"
        label-width="100px"
        label-position="right"
      >
        <el-form-item label="规则名称" prop="name">
          <el-input v-model="formData.name" placeholder="请输入规则名称" maxlength="100" />
        </el-form-item>

        <el-form-item label="规则类型" prop="rule_type">
          <el-radio-group v-model="formData.rule_type" @change="handleRuleTypeChange">
            <el-radio value="threshold">流量阈值</el-radio>
            <el-radio value="rate_change">变化率</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item v-if="formData.rule_type === 'threshold'" label="流量阈值" prop="threshold_bytes">
          <el-input-number
            v-model="thresholdGB"
            :min="0.01"
            :precision="2"
            :step="1"
            style="width: 200px"
          />
          <span class="unit-label">GB</span>
          <span class="hint-text">当流量超过此值时触发告警</span>
        </el-form-item>

        <el-form-item v-if="formData.rule_type === 'rate_change'" label="变化率阈值" prop="threshold_percentage">
          <el-input-number
            v-model="formData.threshold_percentage"
            :min="1"
            :max="1000"
            :precision="0"
            :step="10"
            style="width: 200px"
          />
          <span class="unit-label">%</span>
          <span class="hint-text">当流量变化率超过此值时触发告警</span>
        </el-form-item>

        <el-form-item label="时间窗口" prop="time_window_minutes">
          <el-select v-model="formData.time_window_minutes" style="width: 200px">
            <el-option :value="1" label="1 分钟" />
            <el-option :value="5" label="5 分钟" />
            <el-option :value="15" label="15 分钟" />
            <el-option :value="30" label="30 分钟" />
            <el-option :value="60" label="1 小时" />
          </el-select>
        </el-form-item>

        <el-form-item label="告警级别" prop="alert_level">
          <el-radio-group v-model="formData.alert_level">
            <el-radio value="info">
              <el-tag type="info" size="small">提示</el-tag>
            </el-radio>
            <el-radio value="warning">
              <el-tag type="warning" size="small">警告</el-tag>
            </el-radio>
            <el-radio value="critical">
              <el-tag type="danger" size="small">严重</el-tag>
            </el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="通知渠道">
          <div class="notify-config">
            <div class="channel-item" v-for="(channel, index) in formData.notify_channels" :key="index">
              <el-checkbox v-model="channel.enabled">
                {{ getChannelLabel(channel.type) }}
              </el-checkbox>
              <el-input
                v-if="channel.enabled"
                v-model="channel.target"
                :placeholder="getChannelPlaceholder(channel.type)"
                size="small"
                style="width: 300px; margin-left: 12px"
              />
            </div>
          </div>
        </el-form-item>

        <el-form-item label="启用状态">
          <el-switch v-model="formData.is_enabled" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">
          {{ isEditing ? '保存' : '创建' }}
        </el-button>
      </template>
    </el-dialog>

    <!-- Delete Confirmation Dialog -->
    <el-dialog
      v-model="deleteDialogVisible"
      title="删除确认"
      width="400px"
    >
      <div class="delete-confirm">
        <el-icon class="warning-icon" :size="48"><WarningFilled /></el-icon>
        <p>确定要删除告警规则 <strong>{{ deleteTarget?.name }}</strong> 吗？</p>
        <p class="warning-text">此操作不可恢复</p>
      </div>
      <template #footer>
        <el-button @click="deleteDialogVisible = false">取消</el-button>
        <el-button type="danger" @click="confirmDelete" :loading="deleting">
          确认删除
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { Plus, Bell, Refresh, Warning, WarningFilled } from '@element-plus/icons-vue'
import {
  trafficStatsApi,
  formatTrafficBytes,
  getAlertLevelColor,
  getAlertLevelTagType,
  gbToBytes,
  bytesToGB,
  type TrafficAlertRule,
  type CreateAlertRuleRequest,
  type NotifyChannel
} from '@/api/traffic'

// State
const loading = ref(false)
const submitting = ref(false)
const deleting = ref(false)
const alertRules = ref<(TrafficAlertRule & { _toggling?: boolean })[]>([])

// Dialog state
const dialogVisible = ref(false)
const isEditing = ref(false)
const editingId = ref<number | null>(null)

// Delete dialog state
const deleteDialogVisible = ref(false)
const deleteTarget = ref<TrafficAlertRule | null>(null)

// Form
const formRef = ref<FormInstance>()
const defaultNotifyChannels: NotifyChannel[] = [
  { type: 'email', target: '', enabled: false },
  { type: 'sms', target: '', enabled: false },
  { type: 'webhook', target: '', enabled: false },
  { type: 'dingtalk', target: '', enabled: false }
]

const formData = reactive<CreateAlertRuleRequest>({
  name: '',
  rule_type: 'threshold',
  threshold_bytes: gbToBytes(10),
  threshold_percentage: 50,
  time_window_minutes: 5,
  alert_level: 'warning',
  notify_channels: JSON.parse(JSON.stringify(defaultNotifyChannels)),
  is_enabled: true
})

// Computed threshold in GB for easier input
const thresholdGB = computed({
  get: () => bytesToGB(formData.threshold_bytes || 0),
  set: (val: number) => {
    formData.threshold_bytes = gbToBytes(val)
  }
})

// Form validation rules
const formRules: FormRules = {
  name: [
    { required: true, message: '请输入规则名称', trigger: 'blur' },
    { min: 2, max: 100, message: '规则名称长度为 2-100 个字符', trigger: 'blur' }
  ],
  rule_type: [
    { required: true, message: '请选择规则类型', trigger: 'change' }
  ],
  time_window_minutes: [
    { required: true, message: '请选择时间窗口', trigger: 'change' }
  ],
  alert_level: [
    { required: true, message: '请选择告警级别', trigger: 'change' }
  ]
}

// Load alert rules - Requirements: 8.1
async function loadAlertRules() {
  loading.value = true
  try {
    const res = await trafficStatsApi.getAlertRules()
    alertRules.value = res.data || []
  } catch (error) {
    console.error('Failed to load alert rules:', error)
    // Use mock data for demo
    alertRules.value = getMockAlertRules()
  } finally {
    loading.value = false
  }
}

// Handle create new rule
function handleCreate() {
  isEditing.value = false
  editingId.value = null
  resetForm()
  dialogVisible.value = true
}

// Handle edit rule - Requirements: 8.3
function handleEdit(rule: TrafficAlertRule) {
  isEditing.value = true
  editingId.value = rule.id
  
  // Populate form with rule data
  formData.name = rule.name
  formData.rule_type = rule.rule_type
  formData.threshold_bytes = rule.threshold_bytes || gbToBytes(10)
  formData.threshold_percentage = rule.threshold_percentage || 50
  formData.time_window_minutes = rule.time_window_minutes
  formData.alert_level = rule.alert_level
  formData.is_enabled = rule.is_enabled
  
  // Merge notify channels with defaults
  const channels = JSON.parse(JSON.stringify(defaultNotifyChannels))
  if (rule.notify_channels) {
    rule.notify_channels.forEach(ch => {
      const existing = channels.find((c: NotifyChannel) => c.type === ch.type)
      if (existing) {
        existing.enabled = ch.enabled
        existing.target = ch.target
      }
    })
  }
  formData.notify_channels = channels
  
  dialogVisible.value = true
}

// Handle delete rule
function handleDelete(rule: TrafficAlertRule) {
  deleteTarget.value = rule
  deleteDialogVisible.value = true
}

// Confirm delete
async function confirmDelete() {
  if (!deleteTarget.value) return
  
  deleting.value = true
  try {
    await trafficStatsApi.deleteAlertRule(deleteTarget.value.id)
    ElMessage.success('删除成功')
    deleteDialogVisible.value = false
    await loadAlertRules()
  } catch (error: any) {
    const msg = error.response?.data?.message || '删除失败'
    ElMessage.error(msg)
  } finally {
    deleting.value = false
  }
}

// Handle toggle enabled status
async function handleToggleEnabled(rule: TrafficAlertRule & { _toggling?: boolean }) {
  rule._toggling = true
  try {
    await trafficStatsApi.updateAlertRule(rule.id, {
      name: rule.name,
      rule_type: rule.rule_type,
      threshold_bytes: rule.threshold_bytes,
      threshold_percentage: rule.threshold_percentage,
      time_window_minutes: rule.time_window_minutes,
      alert_level: rule.alert_level,
      notify_channels: rule.notify_channels,
      is_enabled: rule.is_enabled
    })
    ElMessage.success(rule.is_enabled ? '规则已启用' : '规则已禁用')
  } catch (error: any) {
    // Revert the change
    rule.is_enabled = !rule.is_enabled
    const msg = error.response?.data?.message || '操作失败'
    ElMessage.error(msg)
  } finally {
    rule._toggling = false
  }
}

// Handle rule type change
function handleRuleTypeChange() {
  // Reset threshold values when type changes
  if (formData.rule_type === 'threshold') {
    formData.threshold_bytes = gbToBytes(10)
    formData.threshold_percentage = undefined
  } else {
    formData.threshold_percentage = 50
    formData.threshold_bytes = undefined
  }
}

// Handle form submit - Requirements: 8.2, 8.3
async function handleSubmit() {
  if (!formRef.value) return
  
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    
    submitting.value = true
    try {
      // Filter enabled notify channels
      const enabledChannels = formData.notify_channels?.filter(ch => ch.enabled && ch.target) || []
      
      const data: CreateAlertRuleRequest = {
        name: formData.name,
        rule_type: formData.rule_type,
        time_window_minutes: formData.time_window_minutes,
        alert_level: formData.alert_level,
        notify_channels: enabledChannels,
        is_enabled: formData.is_enabled
      }
      
      // Set threshold based on rule type
      if (formData.rule_type === 'threshold') {
        data.threshold_bytes = formData.threshold_bytes
      } else {
        data.threshold_percentage = formData.threshold_percentage
      }
      
      if (isEditing.value && editingId.value) {
        await trafficStatsApi.updateAlertRule(editingId.value, data)
        ElMessage.success('更新成功')
      } else {
        await trafficStatsApi.createAlertRule(data)
        ElMessage.success('创建成功')
      }
      
      dialogVisible.value = false
      await loadAlertRules()
    } catch (error: any) {
      const msg = error.response?.data?.message || (isEditing.value ? '更新失败' : '创建失败')
      ElMessage.error(msg)
    } finally {
      submitting.value = false
    }
  })
}

// Reset form
function resetForm() {
  formData.name = ''
  formData.rule_type = 'threshold'
  formData.threshold_bytes = gbToBytes(10)
  formData.threshold_percentage = 50
  formData.time_window_minutes = 5
  formData.alert_level = 'warning'
  formData.notify_channels = JSON.parse(JSON.stringify(defaultNotifyChannels))
  formData.is_enabled = true
  formRef.value?.resetFields()
}

// Helper functions
function getRuleTypeLabel(type: string): string {
  return type === 'threshold' ? '流量阈值' : '变化率'
}

function getAlertLevelLabel(level: string): string {
  const labels: Record<string, string> = {
    info: '提示',
    warning: '警告',
    critical: '严重'
  }
  return labels[level] || level
}

function getChannelLabel(type: string): string {
  const labels: Record<string, string> = {
    email: '邮件',
    sms: '短信',
    webhook: 'Webhook',
    dingtalk: '钉钉'
  }
  return labels[type] || type
}

function getChannelPlaceholder(type: string): string {
  const placeholders: Record<string, string> = {
    email: '请输入邮箱地址',
    sms: '请输入手机号',
    webhook: '请输入 Webhook URL',
    dingtalk: '请输入钉钉机器人 Webhook'
  }
  return placeholders[type] || '请输入'
}

// Mock data for demo
function getMockAlertRules(): TrafficAlertRule[] {
  return [
    {
      id: 1,
      name: '日流量超限告警',
      rule_type: 'threshold',
      threshold_bytes: gbToBytes(100),
      time_window_minutes: 60,
      alert_level: 'warning',
      notify_channels: [
        { type: 'email', target: 'admin@example.com', enabled: true },
        { type: 'dingtalk', target: 'https://oapi.dingtalk.com/robot/send?access_token=xxx', enabled: true }
      ],
      is_enabled: true,
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z'
    },
    {
      id: 2,
      name: '流量突增告警',
      rule_type: 'rate_change',
      threshold_percentage: 200,
      time_window_minutes: 5,
      alert_level: 'critical',
      notify_channels: [
        { type: 'sms', target: '13800138000', enabled: true }
      ],
      is_enabled: true,
      created_at: '2026-01-02T00:00:00Z',
      updated_at: '2026-01-02T00:00:00Z'
    },
    {
      id: 3,
      name: '月度流量预警',
      rule_type: 'threshold',
      threshold_bytes: gbToBytes(500),
      time_window_minutes: 60,
      alert_level: 'info',
      notify_channels: [],
      is_enabled: false,
      created_at: '2026-01-03T00:00:00Z',
      updated_at: '2026-01-03T00:00:00Z'
    }
  ]
}

// Initialize
onMounted(() => {
  loadAlertRules()
})
</script>

<style scoped>
.traffic-alert-config {
  padding: 20px;
  background: #f5f7fa;
  min-height: calc(100vh - 60px);
}

/* Page Header */
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: #303133;
}

/* Rules Card */
.rules-card {
  border-radius: 8px;
}

.rules-card :deep(.el-card__header) {
  padding: 12px 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header > span {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 500;
}

/* Table styles */
.rule-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.notify-channels {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.channel-tag {
  margin: 0;
}

.no-channel {
  color: #909399;
  font-size: 12px;
}

/* Form styles */
.unit-label {
  margin-left: 8px;
  color: #606266;
}

.hint-text {
  margin-left: 12px;
  color: #909399;
  font-size: 12px;
}

.notify-config {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.channel-item {
  display: flex;
  align-items: center;
}

/* Delete dialog */
.delete-confirm {
  text-align: center;
  padding: 20px 0;
}

.warning-icon {
  color: #E6A23C;
  margin-bottom: 16px;
}

.delete-confirm p {
  margin: 8px 0;
  color: #606266;
}

.delete-confirm .warning-text {
  color: #F56C6C;
  font-size: 12px;
}

/* Responsive */
@media (max-width: 768px) {
  .page-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }
  
  .channel-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
  
  .channel-item .el-input {
    margin-left: 0 !important;
    width: 100% !important;
  }
}
</style>
