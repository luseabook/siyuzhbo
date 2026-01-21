<template>
  <el-dialog
    :model-value="visible"
    title="观看奖励红包配置"
    width="700px"
    :close-on-click-modal="false"
    @update:model-value="$emit('update:visible', $event)"
    @open="handleOpen"
  >
    <div v-loading="loading" class="config-container">
      <!-- Enable Switch -->
      <div class="config-section">
        <div class="section-header">
          <span class="section-title">功能开关</span>
        </div>
        <div class="section-content">
          <el-form-item label="启用观看奖励红包">
            <el-switch v-model="configData.enabled" />
            <span class="form-tip">开启后，用户观看直播可获得红包奖励</span>
          </el-form-item>
        </div>
      </div>

      <!-- Auto Claim Settings -->
      <div v-if="configData.enabled" class="config-section">
        <div class="section-header">
          <span class="section-title">自动领取设置</span>
        </div>
        <div class="section-content">
          <el-form-item label="启用自动领取">
            <el-switch v-model="configData.auto_claim_enabled" />
            <span class="form-tip">开启后，到达指定时间自动为符合条件的用户发放红包</span>
          </el-form-item>
          <el-form-item v-if="configData.auto_claim_enabled" label="自动领取时间">
            <el-time-picker
              v-model="autoClaimTime"
              placeholder="选择时间"
              format="HH:mm"
              value-format="HH:mm:ss"
              style="width: 200px"
            />
            <span class="form-tip">每天到达此时间自动发放红包</span>
          </el-form-item>
        </div>
      </div>

      <!-- Level Rewards Configuration -->
      <div v-if="configData.enabled" class="config-section">
        <div class="section-header">
          <span class="section-title">会员等级红包配置</span>
          <el-button type="primary" link @click="addLevelConfig">
            <el-icon><Plus /></el-icon>
            添加等级
          </el-button>
        </div>
        <div class="section-content">
          <el-table :data="configData.level_configs" border stripe>
            <el-table-column label="会员等级" min-width="150">
              <template #default="{ row, $index }">
                <el-select
                  v-model="row.level_id"
                  placeholder="选择等级"
                  style="width: 100%"
                  @change="(val: string) => handleLevelChange(val, $index)"
                >
                  <el-option
                    v-for="level in availableLevels($index)"
                    :key="level.id"
                    :label="level.name"
                    :value="level.id"
                  />
                </el-select>
              </template>
            </el-table-column>
            <el-table-column label="红包金额(元)" width="150">
              <template #default="{ row }">
                <el-input-number
                  v-model="row.amount"
                  :min="0.01"
                  :max="200"
                  :precision="2"
                  :step="0.1"
                  size="small"
                  style="width: 100%"
                />
              </template>
            </el-table-column>
            <el-table-column label="启用" width="80" align="center">
              <template #default="{ row }">
                <el-switch v-model="row.enabled" size="small" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="80" align="center">
              <template #default="{ $index }">
                <el-button
                  type="danger"
                  link
                  size="small"
                  @click="removeLevelConfig($index)"
                >
                  <el-icon><Delete /></el-icon>
                </el-button>
              </template>
            </el-table-column>
          </el-table>
          <div v-if="configData.level_configs.length === 0" class="empty-tip">
            暂无配置，请点击"添加等级"按钮添加会员等级红包配置
          </div>
        </div>
      </div>

      <!-- Preview -->
      <div v-if="configData.enabled && configData.level_configs.length > 0" class="config-section">
        <div class="section-header">
          <span class="section-title">配置预览</span>
        </div>
        <div class="section-content">
          <div class="preview-cards">
            <div
              v-for="config in enabledConfigs"
              :key="config.level_id"
              class="preview-card"
            >
              <div class="preview-level">{{ config.level_name }}</div>
              <div class="preview-amount">¥{{ config.amount.toFixed(2) }}</div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <el-button @click="$emit('update:visible', false)">取消</el-button>
      <el-button type="primary" :loading="saving" @click="handleSave">
        保存配置
      </el-button>
    </template>
  </el-dialog>
</template>


<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Delete } from '@element-plus/icons-vue'
import {
  getWatchRewardRedPacketConfig,
  updateWatchRewardRedPacketConfig,
  getMemberLevels,
  type WatchRewardRedPacketConfig,
  type WatchRewardRedPacketLevelConfig,
  type MemberLevel,
} from '@/api/live'

const props = defineProps<{
  visible: boolean
  roomId: string
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

// State
const loading = ref(false)
const saving = ref(false)
const memberLevels = ref<MemberLevel[]>([])
const autoClaimTime = ref<string>('')

// Default member levels if API doesn't return any
const defaultMemberLevels: MemberLevel[] = [
  { id: 'normal', name: '普通会员', sort_order: 1 },
  { id: 'silver', name: '银卡会员', sort_order: 2 },
  { id: 'gold', name: '金卡会员', sort_order: 3 },
  { id: 'diamond', name: '钻石会员', sort_order: 4 },
]

const configData = reactive<WatchRewardRedPacketConfig>({
  room_id: '',
  enabled: false,
  auto_claim_enabled: false,
  auto_claim_time: '',
  level_configs: [],
})

// Computed
const enabledConfigs = computed(() => {
  return configData.level_configs.filter(c => c.enabled && c.level_id)
})

// Get available levels for a specific row (exclude already selected levels)
function availableLevels(currentIndex: number): MemberLevel[] {
  const selectedIds = configData.level_configs
    .filter((_, idx) => idx !== currentIndex)
    .map(c => c.level_id)
  
  const levels = memberLevels.value.length > 0 ? memberLevels.value : defaultMemberLevels
  return levels.filter(l => !selectedIds.includes(l.id))
}

// Handle level change - update level name
function handleLevelChange(levelId: string, index: number) {
  const levels = memberLevels.value.length > 0 ? memberLevels.value : defaultMemberLevels
  const level = levels.find(l => l.id === levelId)
  if (level) {
    configData.level_configs[index].level_name = level.name
  }
}

// Add level config
function addLevelConfig() {
  const levels = memberLevels.value.length > 0 ? memberLevels.value : defaultMemberLevels
  const selectedIds = configData.level_configs.map(c => c.level_id)
  const availableLevel = levels.find(l => !selectedIds.includes(l.id))
  
  if (!availableLevel) {
    ElMessage.warning('已添加所有会员等级')
    return
  }
  
  configData.level_configs.push({
    level_id: availableLevel.id,
    level_name: availableLevel.name,
    amount: 1.00,
    enabled: true,
  })
}

// Remove level config
function removeLevelConfig(index: number) {
  configData.level_configs.splice(index, 1)
}

// Load member levels
async function loadMemberLevels() {
  try {
    const levels = await getMemberLevels()
    memberLevels.value = levels || []
  } catch (err) {
    console.warn('Failed to load member levels, using defaults:', err)
    memberLevels.value = defaultMemberLevels
  }
}

// Load config
async function loadConfig() {
  if (!props.roomId) return
  
  loading.value = true
  try {
    const config = await getWatchRewardRedPacketConfig(props.roomId)
    configData.room_id = config.room_id || props.roomId
    configData.enabled = config.enabled || false
    configData.auto_claim_enabled = config.auto_claim_enabled || false
    configData.auto_claim_time = config.auto_claim_time || ''
    configData.level_configs = config.level_configs || []
    
    // Set auto claim time for time picker
    if (config.auto_claim_time) {
      autoClaimTime.value = config.auto_claim_time
    }
  } catch (err) {
    // If config doesn't exist, use defaults
    console.warn('Config not found, using defaults:', err)
    configData.room_id = props.roomId
    configData.enabled = false
    configData.auto_claim_enabled = false
    configData.auto_claim_time = ''
    configData.level_configs = []
  } finally {
    loading.value = false
  }
}

// Handle dialog open
async function handleOpen() {
  await Promise.all([loadMemberLevels(), loadConfig()])
}

// Save config
async function handleSave() {
  // Validate
  if (configData.enabled) {
    if (configData.auto_claim_enabled && !autoClaimTime.value) {
      ElMessage.warning('请设置自动领取时间')
      return
    }
    
    // Validate level configs
    for (const config of configData.level_configs) {
      if (!config.level_id) {
        ElMessage.warning('请选择会员等级')
        return
      }
      if (config.amount <= 0) {
        ElMessage.warning('红包金额必须大于0')
        return
      }
    }
  }
  
  saving.value = true
  try {
    await updateWatchRewardRedPacketConfig(props.roomId, {
      enabled: configData.enabled,
      auto_claim_enabled: configData.auto_claim_enabled,
      auto_claim_time: autoClaimTime.value || undefined,
      level_configs: configData.level_configs,
    })
    ElMessage.success('保存成功')
    emit('update:visible', false)
    emit('success')
  } catch (err) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

// Watch for auto claim time changes
watch(autoClaimTime, (val) => {
  configData.auto_claim_time = val
})
</script>

<style scoped>
.config-container {
  min-height: 200px;
}

.config-section {
  margin-bottom: 24px;
  padding: 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.section-title {
  font-size: 15px;
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.section-content {
  padding: 0 8px;
}

.form-tip {
  margin-left: 12px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.empty-tip {
  padding: 24px;
  text-align: center;
  color: var(--el-text-color-secondary);
  font-size: 14px;
}

.preview-cards {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.preview-card {
  flex: 0 0 calc(25% - 9px);
  padding: 16px;
  background: linear-gradient(135deg, #ff6b6b 0%, #ee5a5a 100%);
  border-radius: 8px;
  text-align: center;
  color: #fff;
}

.preview-level {
  font-size: 13px;
  opacity: 0.9;
  margin-bottom: 8px;
}

.preview-amount {
  font-size: 20px;
  font-weight: 600;
}

:deep(.el-form-item) {
  margin-bottom: 16px;
}

:deep(.el-form-item__label) {
  font-weight: 400;
}
</style>
