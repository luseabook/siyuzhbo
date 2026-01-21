<template>
  <el-dialog
    v-model="dialogVisible"
    :title="isEdit ? '编辑优惠券' : '创建优惠券'"
    width="700px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
      class="coupon-form"
    >
      <el-form-item label="优惠券名称" prop="name">
        <el-input v-model="form.name" placeholder="请输入优惠券名称" maxlength="50" show-word-limit />
      </el-form-item>

      <el-form-item label="优惠券类型" prop="type">
        <el-radio-group v-model="form.type" @change="handleTypeChange">
          <el-radio-button value="full_reduce">满减券</el-radio-button>
          <el-radio-button value="discount">折扣券</el-radio-button>
          <el-radio-button value="product">商品券</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item :label="valueLabel" prop="value">
            <el-input-number
              v-model="form.value"
              :min="form.type === 'discount' ? 0.01 : 0.01"
              :max="form.type === 'discount' ? 0.99 : 99999"
              :precision="2"
              :step="form.type === 'discount' ? 0.1 : 1"
              style="width: 100%"
            />
            <div class="form-tip" v-if="form.type === 'discount'">
              折扣值范围 0.01-0.99，如 0.8 表示 8 折
            </div>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="使用门槛" prop="min_price">
            <el-input-number
              v-model="form.min_price"
              :min="0"
              :precision="2"
              :step="10"
              style="width: 100%"
            />
            <div class="form-tip">0 表示无门槛</div>
          </el-form-item>
        </el-col>
      </el-row>

      <el-form-item label="有效期" prop="dateRange" required>
        <el-date-picker
          v-model="dateRange"
          type="datetimerange"
          range-separator="至"
          start-placeholder="开始时间"
          end-placeholder="结束时间"
          value-format="YYYY-MM-DDTHH:mm:ss"
          style="width: 100%"
        />
      </el-form-item>

      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="发放总量" prop="total">
            <el-input-number
              v-model="form.total"
              :min="0"
              :step="100"
              style="width: 100%"
            />
            <div class="form-tip">0 表示不限量</div>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="每人限领" prop="per_limit">
            <el-input-number
              v-model="form.per_limit"
              :min="0"
              :step="1"
              style="width: 100%"
            />
            <div class="form-tip">0 表示不限制</div>
          </el-form-item>
        </el-col>
      </el-row>

      <el-form-item label="适用范围" prop="scope">
        <el-radio-group v-model="form.scope">
          <el-radio value="all">全场通用</el-radio>
          <el-radio value="category">指定分类</el-radio>
          <el-radio value="product">指定商品</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="领取方式" prop="receive_type">
        <el-radio-group v-model="form.receive_type">
          <el-radio value="manual">用户领取</el-radio>
          <el-radio value="admin">管理员发放</el-radio>
          <el-radio value="auto">自动发放</el-radio>
        </el-radio-group>
        <div class="form-tip">
          <span v-if="form.receive_type === 'manual'">用户可在领券中心主动领取</span>
          <span v-else-if="form.receive_type === 'admin'">由管理员手动发放给指定用户</span>
          <span v-else-if="form.receive_type === 'auto'">满足条件时系统自动发放</span>
        </div>
      </el-form-item>

      <el-form-item label="优惠券说明" prop="description">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          placeholder="请输入优惠券使用说明"
          maxlength="500"
          show-word-limit
        />
      </el-form-item>
    </el-form>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitLoading">
          {{ isEdit ? '保存' : '创建' }}
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import {
  createCoupon,
  updateCoupon,
  type Coupon,
  type CouponType,
  type CouponScope,
  type CouponReceiveType,
  type CreateCouponRequest
} from '@/api/coupon'

const props = defineProps<{
  visible: boolean
  coupon: Coupon | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

const formRef = ref<FormInstance>()
const submitLoading = ref(false)
const dateRange = ref<[string, string] | null>(null)

const form = reactive({
  name: '',
  type: 'full_reduce' as CouponType,
  value: 10,
  min_price: 0,
  total: 0,
  per_limit: 1,
  scope: 'all' as CouponScope,
  scope_ids: '',
  receive_type: 'manual' as CouponReceiveType,
  description: ''
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入优惠券名称', trigger: 'blur' },
    { min: 2, max: 50, message: '名称长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  type: [
    { required: true, message: '请选择优惠券类型', trigger: 'change' }
  ],
  value: [
    { required: true, message: '请输入优惠金额/折扣', trigger: 'blur' }
  ],
  scope: [
    { required: true, message: '请选择适用范围', trigger: 'change' }
  ],
  receive_type: [
    { required: true, message: '请选择领取方式', trigger: 'change' }
  ]
}

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const isEdit = computed(() => !!props.coupon)

const valueLabel = computed(() => {
  switch (form.type) {
    case 'full_reduce':
      return '优惠金额'
    case 'discount':
      return '折扣'
    case 'product':
      return '优惠金额'
    default:
      return '优惠金额'
  }
})

// Watch for coupon changes to populate form
watch(() => props.coupon, (coupon) => {
  if (coupon) {
    form.name = coupon.name
    form.type = coupon.type
    form.value = coupon.value
    form.min_price = coupon.min_price
    form.total = coupon.total
    form.per_limit = coupon.per_limit
    form.scope = coupon.scope
    form.scope_ids = coupon.scope_ids || ''
    form.receive_type = coupon.receive_type
    form.description = coupon.description || ''
    dateRange.value = [coupon.use_start_time, coupon.use_end_time]
  } else {
    resetForm()
  }
}, { immediate: true })

function handleTypeChange() {
  // Reset value when type changes
  if (form.type === 'discount') {
    form.value = 0.9
  } else {
    form.value = 10
  }
}

function resetForm() {
  form.name = ''
  form.type = 'full_reduce'
  form.value = 10
  form.min_price = 0
  form.total = 0
  form.per_limit = 1
  form.scope = 'all'
  form.scope_ids = ''
  form.receive_type = 'manual'
  form.description = ''
  dateRange.value = null
  formRef.value?.resetFields()
}

function handleClose() {
  resetForm()
  emit('update:visible', false)
}

async function handleSubmit() {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    return
  }

  // Validate date range
  if (!dateRange.value || dateRange.value.length !== 2) {
    ElMessage.warning('请选择有效期')
    return
  }

  // Validate discount value
  if (form.type === 'discount' && (form.value <= 0 || form.value >= 1)) {
    ElMessage.warning('折扣值必须在 0.01 到 0.99 之间')
    return
  }

  submitLoading.value = true
  try {
    const data: CreateCouponRequest = {
      name: form.name,
      type: form.type,
      value: form.value,
      min_price: form.min_price,
      use_start_time: dateRange.value[0],
      use_end_time: dateRange.value[1],
      total: form.total,
      per_limit: form.per_limit,
      scope: form.scope,
      receive_type: form.receive_type
    }

    if (form.scope_ids) {
      data.scope_ids = form.scope_ids
    }
    if (form.description) {
      data.description = form.description
    }

    if (isEdit.value && props.coupon) {
      await updateCoupon(props.coupon.id, data)
      ElMessage.success('更新成功')
    } else {
      await createCoupon(data)
      ElMessage.success('创建成功')
    }

    emit('success')
    handleClose()
  } catch (error) {
    console.error('Failed to save coupon:', error)
    ElMessage.error(isEdit.value ? '更新失败' : '创建失败')
  } finally {
    submitLoading.value = false
  }
}
</script>

<style scoped>
.coupon-form {
  padding: 0 20px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.4;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
