<template>
  <el-dialog
    :model-value="visible"
    :title="isEdit ? '编辑红包' : '创建红包'"
    width="600px"
    :close-on-click-modal="false"
    @update:model-value="$emit('update:visible', $event)"
    @closed="handleClosed"
  >
    <el-form
      ref="formRef"
      :model="formData"
      :rules="rules"
      label-width="120px"
      @submit.prevent
    >
      <!-- Basic Info -->
      <el-form-item label="红包名称" prop="name">
        <el-input
          v-model="formData.name"
          placeholder="请输入红包名称"
          maxlength="50"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="红包类型" prop="type">
        <el-radio-group v-model="formData.type" :disabled="isEdit">
          <el-radio value="random">随机红包</el-radio>
          <el-radio value="fixed">固定红包</el-radio>
        </el-radio-group>
        <div class="form-tip">
          {{ formData.type === 'random' ? '每个红包金额随机，在设定范围内' : '每个红包金额固定' }}
        </div>
      </el-form-item>

      <el-form-item label="提现方式" prop="cashout_type">
        <el-radio-group v-model="formData.cashout_type">
          <el-radio value="balance">余额</el-radio>
          <el-radio value="wechat">微信零钱</el-radio>
        </el-radio-group>
        <div class="form-tip">
          {{ formData.cashout_type === 'balance' ? '红包金额存入用户余额，可用于商城消费' : '红包金额直接转入用户微信零钱（需配置微信支付）' }}
        </div>
      </el-form-item>

      <!-- Total Amount -->
      <el-form-item label="总金额" prop="total_amount">
        <el-input-number
          v-model="formData.total_amount"
          :min="0.01"
          :precision="2"
          :step="10"
          style="width: 200px"
        />
        <span class="form-unit">元</span>
      </el-form-item>

      <!-- Total Number -->
      <el-form-item label="红包数量" prop="total_num">
        <el-input-number
          v-model="formData.total_num"
          :min="1"
          :max="1000"
          :step="1"
          style="width: 200px"
        />
        <span class="form-unit">个</span>
      </el-form-item>

      <!-- Random Amount Range -->
      <template v-if="formData.type === 'random'">
        <el-form-item label="最小金额" prop="min_amount">
          <el-input-number
            v-model="formData.min_amount"
            :min="0.01"
            :max="formData.max_amount || 999999"
            :precision="2"
            :step="0.1"
            style="width: 200px"
          />
          <span class="form-unit">元</span>
        </el-form-item>

        <el-form-item label="最大金额" prop="max_amount">
          <el-input-number
            v-model="formData.max_amount"
            :min="formData.min_amount || 0.01"
            :precision="2"
            :step="1"
            style="width: 200px"
          />
          <span class="form-unit">元</span>
        </el-form-item>
      </template>

      <!-- Fixed Amount -->
      <template v-if="formData.type === 'fixed'">
        <el-form-item label="单个金额" prop="fixed_amount">
          <el-input-number
            v-model="formData.fixed_amount"
            :min="0.01"
            :precision="2"
            :step="1"
            style="width: 200px"
          />
          <span class="form-unit">元</span>
          <div class="form-tip">
            每个红包固定金额，总金额 = 单个金额 × 红包数量
          </div>
        </el-form-item>
      </template>

      <!-- Countdown -->
      <el-form-item label="开抢倒计时" prop="countdown">
        <el-input-number
          v-model="formData.countdown"
          :min="1"
          :max="300"
          :step="5"
          style="width: 200px"
        />
        <span class="form-unit">秒</span>
        <div class="form-tip">红包发放后，用户需等待倒计时结束才能开抢</div>
      </el-form-item>

      <!-- Expire Time -->
      <el-form-item label="有效期" prop="expire_minutes">
        <el-input-number
          v-model="formData.expire_minutes"
          :min="1"
          :max="1440"
          :step="5"
          style="width: 200px"
        />
        <span class="form-unit">分钟</span>
        <div class="form-tip">红包发放后的有效领取时间</div>
      </el-form-item>

      <!-- Summary -->
      <el-form-item label="红包概要">
        <div class="summary-card">
          <div class="summary-item">
            <span class="label">总金额：</span>
            <span class="value">¥{{ formData.total_amount.toFixed(2) }}</span>
          </div>
          <div class="summary-item">
            <span class="label">红包数量：</span>
            <span class="value">{{ formData.total_num }} 个</span>
          </div>
          <div class="summary-item">
            <span class="label">平均金额：</span>
            <span class="value">¥{{ avgAmount }}</span>
          </div>
          <div v-if="formData.type === 'random'" class="summary-item">
            <span class="label">金额范围：</span>
            <span class="value">¥{{ formData.min_amount?.toFixed(2) || '0.00' }} - ¥{{ formData.max_amount?.toFixed(2) || '0.00' }}</span>
          </div>
          <div v-if="formData.type === 'fixed'" class="summary-item">
            <span class="label">单个金额：</span>
            <span class="value">¥{{ formData.fixed_amount?.toFixed(2) || '0.00' }}</span>
          </div>
        </div>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="$emit('update:visible', false)">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="handleSubmit">
        {{ isEdit ? '保存' : '创建' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import {
  createRedPacket,
  updateRedPacket,
  type RedPacket,
  type RedPacketType,
} from '@/api/redPacket'

const props = defineProps<{
  visible: boolean
  redPacket?: RedPacket | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

const formRef = ref<FormInstance>()
const submitting = ref(false)

const isEdit = computed(() => !!props.redPacket?.id)

interface FormData {
  name: string
  type: RedPacketType
  cashout_type: 'balance' | 'wechat'
  total_amount: number
  total_num: number
  min_amount: number | undefined
  max_amount: number | undefined
  fixed_amount: number | undefined
  countdown: number
  expire_minutes: number
}

const defaultFormData = (): FormData => ({
  name: '',
  type: 'random',
  cashout_type: 'balance',
  total_amount: 100,
  total_num: 10,
  min_amount: 0.1,
  max_amount: 20,
  fixed_amount: 10,
  countdown: 10,
  expire_minutes: 30,
})

const formData = reactive<FormData>(defaultFormData())

// Computed average amount
const avgAmount = computed(() => {
  if (formData.total_num <= 0) return '0.00'
  return (formData.total_amount / formData.total_num).toFixed(2)
})

// Validation rules
const validateRandomAmount = (_rule: unknown, _value: unknown, callback: (error?: Error) => void) => {
  if (formData.type === 'random') {
    if (!formData.min_amount || formData.min_amount <= 0) {
      callback(new Error('请输入最小金额'))
      return
    }
    if (!formData.max_amount || formData.max_amount <= 0) {
      callback(new Error('请输入最大金额'))
      return
    }
    if (formData.min_amount > formData.max_amount) {
      callback(new Error('最小金额不能大于最大金额'))
      return
    }
    // Check if total amount is feasible
    const minTotal = formData.min_amount * formData.total_num
    const maxTotal = formData.max_amount * formData.total_num
    if (formData.total_amount < minTotal) {
      callback(new Error(`总金额不能小于 ${minTotal.toFixed(2)} 元（最小金额 × 数量）`))
      return
    }
    if (formData.total_amount > maxTotal) {
      callback(new Error(`总金额不能大于 ${maxTotal.toFixed(2)} 元（最大金额 × 数量）`))
      return
    }
  }
  callback()
}

const validateFixedAmount = (_rule: unknown, _value: unknown, callback: (error?: Error) => void) => {
  if (formData.type === 'fixed') {
    if (!formData.fixed_amount || formData.fixed_amount <= 0) {
      callback(new Error('请输入单个红包金额'))
      return
    }
    // Auto-calculate total amount for fixed type
    const expectedTotal = formData.fixed_amount * formData.total_num
    if (Math.abs(formData.total_amount - expectedTotal) > 0.01) {
      // Auto-correct total amount
      formData.total_amount = expectedTotal
    }
  }
  callback()
}

const rules: FormRules = {
  name: [
    { required: true, message: '请输入红包名称', trigger: 'blur' },
    { max: 50, message: '名称不能超过50个字符', trigger: 'blur' },
  ],
  type: [
    { required: true, message: '请选择红包类型', trigger: 'change' },
  ],
  total_amount: [
    { required: true, message: '请输入总金额', trigger: 'blur' },
  ],
  total_num: [
    { required: true, message: '请输入红包数量', trigger: 'blur' },
  ],
  min_amount: [
    { validator: validateRandomAmount, trigger: 'blur' },
  ],
  max_amount: [
    { validator: validateRandomAmount, trigger: 'blur' },
  ],
  fixed_amount: [
    { validator: validateFixedAmount, trigger: 'blur' },
  ],
  expire_minutes: [
    { required: true, message: '请输入有效期', trigger: 'blur' },
  ],
}

// Auto-calculate total amount for fixed type
watch(
  () => [formData.fixed_amount, formData.total_num, formData.type],
  () => {
    if (formData.type === 'fixed' && formData.fixed_amount && formData.total_num) {
      formData.total_amount = formData.fixed_amount * formData.total_num
    }
  }
)

// Reset form
function resetForm() {
  Object.assign(formData, defaultFormData())
  formRef.value?.clearValidate()
}

// Handle dialog closed
function handleClosed() {
  resetForm()
}

// Watch for redPacket changes
watch(
  () => props.redPacket,
  (redPacket) => {
    if (redPacket) {
      formData.name = redPacket.name
      formData.type = redPacket.type
      formData.cashout_type = redPacket.cashout_type || 'balance'
      formData.total_amount = redPacket.total_amount
      formData.total_num = redPacket.total_num
      formData.min_amount = redPacket.min_amount
      formData.max_amount = redPacket.max_amount
      formData.fixed_amount = redPacket.fixed_amount
      formData.expire_minutes = redPacket.expire_minutes
    } else {
      resetForm()
    }
  },
  { immediate: true }
)

// Submit form
async function handleSubmit() {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    return
  }

  submitting.value = true
  try {
    const payload = {
      name: formData.name,
      type: formData.type,
      cashout_type: formData.cashout_type,
      total_amount: formData.total_amount,
      total_num: formData.total_num,
      expire_minutes: formData.expire_minutes,
      ...(formData.type === 'random' ? {
        min_amount: formData.min_amount,
        max_amount: formData.max_amount,
      } : {
        fixed_amount: formData.fixed_amount,
      }),
    }

    if (isEdit.value && props.redPacket) {
      await updateRedPacket(props.redPacket.id, payload)
      ElMessage.success('保存成功')
    } else {
      await createRedPacket(payload)
      ElMessage.success('创建成功')
    }
    emit('update:visible', false)
    emit('success')
  } catch (err) {
    ElMessage.error(isEdit.value ? '保存失败' : '创建失败')
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.form-tip {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
}

.form-unit {
  margin-left: 8px;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.summary-card {
  padding: 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
  width: 100%;
}

.summary-item {
  display: flex;
  justify-content: space-between;
  padding: 6px 0;
  font-size: 14px;
}

.summary-item .label {
  color: var(--el-text-color-secondary);
}

.summary-item .value {
  font-weight: 500;
  color: var(--el-color-primary);
}
</style>
