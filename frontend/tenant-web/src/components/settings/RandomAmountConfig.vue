<template>
  <div class="random-amount-config">
    <div class="section-header">
      <span class="title">随机金额配置</span>
      <el-tag type="info" size="small">风控优化</el-tag>
    </div>

    <el-form
      ref="formRef"
      :model="form"
      label-width="140px"
      class="config-form"
    >
      <el-form-item label="启用随机金额">
        <el-switch v-model="form.random_amount_enabled" @change="handleChange" />
        <span class="form-tip inline-tip">开启后每笔支付金额会有微小随机变化，降低风控风险</span>
      </el-form-item>

      <template v-if="form.random_amount_enabled">
        <el-form-item label="随机模式">
          <el-radio-group v-model="form.random_amount_mode" @change="handleChange">
            <el-radio-button value="reduce">随机立减</el-radio-button>
            <el-radio-button value="add">随机加价</el-radio-button>
            <el-radio-button value="both">双向随机</el-radio-button>
          </el-radio-group>
          <div class="form-tip">
            <span v-if="form.random_amount_mode === 'reduce'">在原价基础上随机减少金额，用户实际支付更少</span>
            <span v-else-if="form.random_amount_mode === 'add'">在原价基础上随机增加金额</span>
            <span v-else-if="form.random_amount_mode === 'both'">随机增加或减少金额</span>
          </div>
        </el-form-item>

        <el-form-item label="随机范围">
          <div class="range-inputs">
            <el-input-number
              v-model="form.random_amount_min"
              :min="1"
              :max="99"
              :step="1"
              style="width: 120px"
              @change="handleChange"
            />
            <span class="range-separator">至</span>
            <el-input-number
              v-model="form.random_amount_max"
              :min="1"
              :max="99"
              :step="1"
              style="width: 120px"
              @change="handleChange"
            />
            <span class="range-unit">分</span>
          </div>
          <div class="form-tip">随机金额范围为 {{ form.random_amount_min }} 分到 {{ form.random_amount_max }} 分（即 {{ formatYuan(form.random_amount_min) }} 元到 {{ formatYuan(form.random_amount_max) }} 元）</div>
        </el-form-item>

        <el-form-item label="示例说明">
          <el-alert
            type="info"
            :closable="false"
            show-icon
          >
            <template #title>
              随机金额计算示例
            </template>
            <template #default>
              <div class="example-content">
                <p>假设商品原价 <strong>99.00 元</strong>，随机范围 <strong>{{ form.random_amount_min }}-{{ form.random_amount_max }} 分</strong>：</p>
                <ul>
                  <li v-if="form.random_amount_mode === 'reduce' || form.random_amount_mode === 'both'">
                    立减模式：实际支付 <strong>{{ calculateExample('reduce') }}</strong>
                  </li>
                  <li v-if="form.random_amount_mode === 'add' || form.random_amount_mode === 'both'">
                    加价模式：实际支付 <strong>{{ calculateExample('add') }}</strong>
                  </li>
                </ul>
                <p class="note">注：同一订单多次计算结果相同（基于订单ID确定性随机）</p>
              </div>
            </template>
          </el-alert>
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
  random_amount_enabled: false,
  random_amount_min: 1,
  random_amount_max: 50,
  random_amount_mode: 'reduce' as 'reduce' | 'add' | 'both'
})

// Watch for config changes
watch(() => props.config, (config) => {
  if (config) {
    form.random_amount_enabled = config.random_amount_enabled || false
    form.random_amount_min = config.random_amount_min || 1
    form.random_amount_max = config.random_amount_max || 50
    form.random_amount_mode = config.random_amount_mode || 'reduce'
  }
}, { immediate: true, deep: true })

function formatYuan(cents: number): string {
  return (cents / 100).toFixed(2)
}

function calculateExample(mode: 'reduce' | 'add'): string {
  const basePrice = 99.00
  const avgCents = Math.floor((form.random_amount_min + form.random_amount_max) / 2)
  
  if (mode === 'reduce') {
    return `${(basePrice - avgCents / 100).toFixed(2)} 元（约减 ${formatYuan(avgCents)} 元）`
  } else {
    return `${(basePrice + avgCents / 100).toFixed(2)} 元（约加 ${formatYuan(avgCents)} 元）`
  }
}

function handleChange() {
  // Validate min <= max
  if (form.random_amount_min > form.random_amount_max) {
    form.random_amount_max = form.random_amount_min
  }
  emitUpdate()
}

function emitUpdate() {
  emit('update', {
    random_amount_enabled: form.random_amount_enabled,
    random_amount_min: form.random_amount_min,
    random_amount_max: form.random_amount_max,
    random_amount_mode: form.random_amount_mode
  })
}

// Expose method to get current form values
defineExpose({
  getFormData: () => ({
    random_amount_enabled: form.random_amount_enabled,
    random_amount_min: form.random_amount_min,
    random_amount_max: form.random_amount_max,
    random_amount_mode: form.random_amount_mode
  })
})
</script>

<style scoped>
.random-amount-config {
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

.range-inputs {
  display: flex;
  align-items: center;
  gap: 8px;
}

.range-separator {
  color: #909399;
}

.range-unit {
  color: #606266;
  font-size: 14px;
}

.example-content {
  font-size: 13px;
  line-height: 1.8;
}

.example-content p {
  margin: 0 0 8px 0;
}

.example-content ul {
  margin: 0;
  padding-left: 20px;
}

.example-content li {
  color: #606266;
}

.example-content .note {
  margin-top: 8px;
  color: #909399;
  font-size: 12px;
}

:deep(.el-radio-button__inner) {
  padding: 8px 16px;
}
</style>
