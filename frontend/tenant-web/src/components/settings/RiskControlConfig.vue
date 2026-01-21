<template>
  <div class="risk-control-config">
    <div class="section-header">
      <span class="title">风控配置</span>
      <el-tag type="warning" size="small">安全保护</el-tag>
    </div>

    <el-form
      ref="formRef"
      :model="form"
      label-width="140px"
      class="config-form"
    >
      <!-- 频率控制 -->
      <el-divider content-position="left">频率控制</el-divider>

      <el-form-item label="启用冷却时间">
        <el-switch v-model="form.cooldown_enabled" @change="handleChange" />
        <span class="form-tip inline-tip">限制同一用户连续支付的时间间隔</span>
      </el-form-item>

      <template v-if="form.cooldown_enabled">
        <el-form-item label="冷却时间">
          <el-input-number
            v-model="form.cooldown_seconds"
            :min="10"
            :max="3600"
            :step="10"
            style="width: 200px"
            @change="handleChange"
          />
          <span class="unit-text">秒</span>
          <div class="form-tip">同一用户两次支付之间的最小间隔时间</div>
        </el-form-item>
      </template>

      <el-form-item label="每日支付限制">
        <el-input-number
          v-model="form.daily_limit_per_user"
          :min="0"
          :max="100"
          :step="1"
          style="width: 200px"
          @change="handleChange"
        />
        <span class="unit-text">次/天</span>
        <div class="form-tip">单个用户每天最多支付次数，0 表示不限制</div>
      </el-form-item>

      <!-- 夜间模式 -->
      <el-divider content-position="left">夜间模式</el-divider>

      <el-form-item label="启用夜间限制">
        <el-switch v-model="form.night_mode_enabled" @change="handleChange" />
        <span class="form-tip inline-tip">在夜间时段限制大额支付</span>
      </el-form-item>

      <template v-if="form.night_mode_enabled">
        <el-form-item label="夜间时段">
          <div class="time-range">
            <el-time-select
              v-model="form.night_mode_start"
              :max-time="form.night_mode_end"
              placeholder="开始时间"
              start="00:00"
              step="00:30"
              end="23:30"
              style="width: 140px"
              @change="handleChange"
            />
            <span class="range-separator">至</span>
            <el-time-select
              v-model="form.night_mode_end"
              :min-time="form.night_mode_start"
              placeholder="结束时间"
              start="00:00"
              step="00:30"
              end="23:30"
              style="width: 140px"
              @change="handleChange"
            />
          </div>
          <div class="form-tip">在此时间段内启用夜间限制</div>
        </el-form-item>

        <el-form-item label="夜间单笔限额">
          <el-input-number
            v-model="form.night_mode_max_amount"
            :min="0"
            :max="100000"
            :step="100"
            :precision="2"
            style="width: 200px"
            @change="handleChange"
          />
          <span class="unit-text">元</span>
          <div class="form-tip">夜间时段单笔支付最大金额，超过此金额将被拒绝</div>
        </el-form-item>
      </template>

      <!-- 新号养护 -->
      <el-divider content-position="left">新号养护</el-divider>

      <el-form-item label="启用新号保护">
        <el-switch v-model="form.new_merchant_protection" @change="handleChange" />
        <span class="form-tip inline-tip">对新添加的商户号进行交易限制保护</span>
      </el-form-item>

      <template v-if="form.new_merchant_protection">
        <el-form-item label="养护期天数">
          <el-input-number
            v-model="form.new_merchant_days"
            :min="1"
            :max="30"
            :step="1"
            style="width: 200px"
            @change="handleChange"
          />
          <span class="unit-text">天</span>
          <div class="form-tip">商户号添加后的养护期天数，期间会限制交易</div>
        </el-form-item>

        <el-form-item label="养护期单笔限额">
          <el-input-number
            v-model="form.new_merchant_max_amount"
            :min="0"
            :max="100000"
            :step="100"
            :precision="2"
            style="width: 200px"
            @change="handleChange"
          />
          <span class="unit-text">元</span>
          <div class="form-tip">养护期内单笔支付最大金额</div>
        </el-form-item>

        <el-form-item label="养护期日限额">
          <el-input-number
            v-model="form.new_merchant_daily_limit"
            :min="0"
            :max="1000000"
            :step="1000"
            :precision="2"
            style="width: 200px"
            @change="handleChange"
          />
          <span class="unit-text">元</span>
          <div class="form-tip">养护期内每日交易总额限制</div>
        </el-form-item>
      </template>

      <!-- 自动禁用 -->
      <el-divider content-position="left">自动禁用</el-divider>

      <el-form-item label="启用自动禁用">
        <el-switch v-model="form.auto_disable_enabled" @change="handleChange" />
        <span class="form-tip inline-tip">当商户号成功率过低时自动禁用</span>
      </el-form-item>

      <template v-if="form.auto_disable_enabled">
        <el-form-item label="成功率阈值">
          <el-slider
            v-model="form.auto_disable_threshold_percent"
            :min="50"
            :max="99"
            :step="1"
            :format-tooltip="(val: number) => `${val}%`"
            style="width: 300px"
            @change="handleThresholdChange"
          />
          <span class="threshold-value">{{ form.auto_disable_threshold_percent }}%</span>
          <div class="form-tip">当商户号成功率低于此阈值时自动禁用</div>
        </el-form-item>
      </template>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import type { FormInstance } from 'element-plus'
import type { PaymentRouterConfig } from '@/api/merchantAccount'

const props = defineProps<{
  config: Partial<PaymentRouterConfig>
}>()

const emit = defineEmits<{
  (e: 'update', config: Partial<PaymentRouterConfig>): void
}>()

const formRef = ref<FormInstance>()

const form = reactive({
  // 频率控制
  cooldown_enabled: false,
  cooldown_seconds: 60,
  daily_limit_per_user: 10,
  // 夜间模式
  night_mode_enabled: false,
  night_mode_start: '01:00',
  night_mode_end: '05:00',
  night_mode_max_amount: 200,
  // 新号养护
  new_merchant_protection: true,
  new_merchant_days: 7,
  new_merchant_max_amount: 500,
  new_merchant_daily_limit: 5000,
  // 自动禁用
  auto_disable_enabled: false,
  auto_disable_threshold: 0.80,
  auto_disable_threshold_percent: 80
})

// Watch for config changes
watch(() => props.config, (config) => {
  if (config) {
    form.cooldown_enabled = config.cooldown_enabled || false
    form.cooldown_seconds = config.cooldown_seconds || 60
    form.daily_limit_per_user = config.daily_limit_per_user || 10
    form.night_mode_enabled = config.night_mode_enabled || false
    form.night_mode_start = config.night_mode_start || '01:00'
    form.night_mode_end = config.night_mode_end || '05:00'
    form.night_mode_max_amount = config.night_mode_max_amount || 200
    form.new_merchant_protection = config.new_merchant_protection !== false
    form.new_merchant_days = config.new_merchant_days || 7
    form.new_merchant_max_amount = config.new_merchant_max_amount || 500
    form.new_merchant_daily_limit = config.new_merchant_daily_limit || 5000
    form.auto_disable_enabled = config.auto_disable_enabled || false
    form.auto_disable_threshold = config.auto_disable_threshold || 0.80
    form.auto_disable_threshold_percent = Math.round((config.auto_disable_threshold || 0.80) * 100)
  }
}, { immediate: true, deep: true })

function handleThresholdChange(val: number) {
  form.auto_disable_threshold = val / 100
  handleChange()
}

function handleChange() {
  emitUpdate()
}

function emitUpdate() {
  emit('update', {
    cooldown_enabled: form.cooldown_enabled,
    cooldown_seconds: form.cooldown_seconds,
    daily_limit_per_user: form.daily_limit_per_user,
    night_mode_enabled: form.night_mode_enabled,
    night_mode_start: form.night_mode_start,
    night_mode_end: form.night_mode_end,
    night_mode_max_amount: form.night_mode_max_amount,
    new_merchant_protection: form.new_merchant_protection,
    new_merchant_days: form.new_merchant_days,
    new_merchant_max_amount: form.new_merchant_max_amount,
    new_merchant_daily_limit: form.new_merchant_daily_limit,
    auto_disable_enabled: form.auto_disable_enabled,
    auto_disable_threshold: form.auto_disable_threshold
  })
}

// Expose method to get current form values
defineExpose({
  getFormData: () => ({
    cooldown_enabled: form.cooldown_enabled,
    cooldown_seconds: form.cooldown_seconds,
    daily_limit_per_user: form.daily_limit_per_user,
    night_mode_enabled: form.night_mode_enabled,
    night_mode_start: form.night_mode_start,
    night_mode_end: form.night_mode_end,
    night_mode_max_amount: form.night_mode_max_amount,
    new_merchant_protection: form.new_merchant_protection,
    new_merchant_days: form.new_merchant_days,
    new_merchant_max_amount: form.new_merchant_max_amount,
    new_merchant_daily_limit: form.new_merchant_daily_limit,
    auto_disable_enabled: form.auto_disable_enabled,
    auto_disable_threshold: form.auto_disable_threshold
  })
})
</script>

<style scoped>
.risk-control-config {
  background: #fff;
  border-radius: 4px;
}

.section-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
}

.section-header .title {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.config-form {
  max-width: 800px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.5;
}

.inline-tip {
  margin-left: 12px;
  margin-top: 0;
}

.unit-text {
  margin-left: 8px;
  color: #606266;
  font-size: 14px;
}

.time-range {
  display: flex;
  align-items: center;
  gap: 8px;
}

.range-separator {
  color: #909399;
}

.threshold-value {
  margin-left: 16px;
  font-weight: 500;
  color: #409eff;
  font-size: 16px;
}

:deep(.el-divider__text) {
  font-weight: 500;
  color: #303133;
}

:deep(.el-slider) {
  display: inline-block;
  vertical-align: middle;
}
</style>
