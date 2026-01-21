<template>
  <el-dialog
    v-model="dialogVisible"
    :title="isEdit ? '编辑促销活动' : '创建促销活动'"
    width="800px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
      class="promotion-form"
    >
      <el-form-item label="活动名称" prop="name">
        <el-input v-model="form.name" placeholder="请输入活动名称" maxlength="50" show-word-limit />
      </el-form-item>

      <el-form-item label="活动类型" prop="type">
        <el-radio-group v-model="form.type" @change="handleTypeChange">
          <el-radio-button value="full_reduce">满减</el-radio-button>
          <el-radio-button value="full_discount">满折</el-radio-button>
          <el-radio-button value="full_gift">满赠</el-radio-button>
        </el-radio-group>
        <div class="form-tip">
          <span v-if="form.type === 'full_reduce'">满足条件后减免固定金额</span>
          <span v-else-if="form.type === 'full_discount'">满足条件后按折扣比例优惠</span>
          <span v-else-if="form.type === 'full_gift'">满足条件后赠送指定商品</span>
        </div>
      </el-form-item>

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

      <el-form-item label="适用范围" prop="scope">
        <el-radio-group v-model="form.scope">
          <el-radio value="all">全场通用</el-radio>
          <el-radio value="category">指定分类</el-radio>
          <el-radio value="product">指定商品</el-radio>
        </el-radio-group>
        <div class="form-tip" v-if="form.scope !== 'all'">
          {{ form.scope === 'category' ? '选择参与活动的商品分类' : '选择参与活动的商品' }}
        </div>
      </el-form-item>

      <!-- 优惠规则配置 -->
      <el-form-item label="优惠规则" required>
        <div class="rules-container">
          <div v-for="(rule, index) in form.rules" :key="index" class="rule-item">
            <div class="rule-header">
              <span class="rule-title">规则 {{ index + 1 }}</span>
              <el-button
                v-if="form.rules.length > 1"
                type="danger"
                size="small"
                link
                @click="removeRule(index)"
              >
                <el-icon><Delete /></el-icon>
                删除
              </el-button>
            </div>
            <div class="rule-content">
              <!-- 条件配置 -->
              <div class="rule-row">
                <span class="rule-label">满足条件：</span>
                <el-select v-model="rule.condition_type" style="width: 100px">
                  <el-option label="按金额" value="amount" />
                  <el-option label="按数量" value="quantity" />
                </el-select>
                <span class="rule-text">满</span>
                <el-input-number
                  v-model="rule.condition_value"
                  :min="0"
                  :precision="rule.condition_type === 'amount' ? 2 : 0"
                  :step="rule.condition_type === 'amount' ? 10 : 1"
                  style="width: 120px"
                />
                <span class="rule-text">{{ rule.condition_type === 'amount' ? '元' : '件' }}</span>
              </div>

              <!-- 优惠配置 - 满减 -->
              <div class="rule-row" v-if="form.type === 'full_reduce'">
                <span class="rule-label">优惠内容：</span>
                <span class="rule-text">减</span>
                <el-input-number
                  v-model="rule.discount_value"
                  :min="0"
                  :precision="2"
                  :step="1"
                  style="width: 120px"
                />
                <span class="rule-text">元</span>
              </div>

              <!-- 优惠配置 - 满折 -->
              <div class="rule-row" v-if="form.type === 'full_discount'">
                <span class="rule-label">优惠内容：</span>
                <span class="rule-text">打</span>
                <el-input-number
                  v-model="rule.discount_value"
                  :min="0.01"
                  :max="0.99"
                  :precision="2"
                  :step="0.1"
                  style="width: 120px"
                />
                <span class="rule-text">折（如0.8表示8折）</span>
              </div>
              <div class="rule-row" v-if="form.type === 'full_discount'">
                <span class="rule-label">最高优惠：</span>
                <el-input-number
                  v-model="rule.max_discount"
                  :min="0"
                  :precision="2"
                  :step="10"
                  style="width: 120px"
                  placeholder="不限"
                />
                <span class="rule-text">元（0表示不限）</span>
              </div>

              <!-- 优惠配置 - 满赠 -->
              <div class="rule-row" v-if="form.type === 'full_gift'">
                <span class="rule-label">赠送商品：</span>
                <el-input
                  v-model="rule.gift_product_name"
                  placeholder="输入赠品名称"
                  style="width: 200px"
                />
                <span class="rule-text">×</span>
                <el-input-number
                  v-model="rule.gift_quantity"
                  :min="1"
                  :step="1"
                  style="width: 80px"
                />
                <span class="rule-text">件</span>
              </div>
            </div>
          </div>

          <el-button type="primary" link @click="addRule" class="add-rule-btn">
            <el-icon><Plus /></el-icon>
            添加阶梯规则
          </el-button>
          <div class="form-tip">支持配置多个阶梯规则，如满100减10、满200减30</div>
        </div>
      </el-form-item>

      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="优先级" prop="priority">
            <el-input-number
              v-model="form.priority"
              :min="0"
              :max="100"
              :step="1"
              style="width: 100%"
            />
            <div class="form-tip">数值越大优先级越高</div>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="可叠加" prop="stackable">
            <el-switch v-model="form.stackable" />
            <div class="form-tip">是否可与其他促销活动叠加使用</div>
          </el-form-item>
        </el-col>
      </el-row>

      <el-form-item label="活动说明" prop="description">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          placeholder="请输入活动说明"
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
import { Plus, Delete } from '@element-plus/icons-vue'
import {
  createPromotion,
  updatePromotion,
  type Promotion,
  type PromotionType,
  type PromotionScope,
  type ConditionType,
  type DiscountType,
  type CreatePromotionRequest,
  type CreatePromotionRuleRequest
} from '@/api/promotion'

interface RuleForm {
  condition_type: ConditionType
  condition_value: number
  discount_type: DiscountType
  discount_value: number
  gift_product_id: string
  gift_product_name: string
  gift_quantity: number
  max_discount: number
  sort_order: number
}

const props = defineProps<{
  visible: boolean
  promotion: Promotion | null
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
  type: 'full_reduce' as PromotionType,
  scope: 'all' as PromotionScope,
  scope_ids: [] as string[],
  stackable: false,
  priority: 0,
  description: '',
  rules: [] as RuleForm[]
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入活动名称', trigger: 'blur' },
    { min: 2, max: 50, message: '名称长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  type: [
    { required: true, message: '请选择活动类型', trigger: 'change' }
  ],
  scope: [
    { required: true, message: '请选择适用范围', trigger: 'change' }
  ]
}

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const isEdit = computed(() => !!props.promotion)

// Watch for promotion changes to populate form
watch(() => props.promotion, (promotion) => {
  if (promotion) {
    form.name = promotion.name
    form.type = promotion.type
    form.scope = promotion.scope
    form.scope_ids = promotion.scope_ids || []
    form.stackable = promotion.stackable
    form.priority = promotion.priority
    form.description = promotion.description || ''
    dateRange.value = [promotion.start_time, promotion.end_time]
    
    // Convert rules
    form.rules = promotion.rules.map(rule => ({
      condition_type: rule.condition_type,
      condition_value: rule.condition_value,
      discount_type: rule.discount_type,
      discount_value: rule.discount_value,
      gift_product_id: rule.gift_product_id || '',
      gift_product_name: rule.gift_product_name || '',
      gift_quantity: rule.gift_quantity || 1,
      max_discount: rule.max_discount || 0,
      sort_order: rule.sort_order
    }))
  } else {
    resetForm()
  }
}, { immediate: true })

function getDefaultRule(): RuleForm {
  return {
    condition_type: 'amount',
    condition_value: 100,
    discount_type: getDiscountTypeForPromotionType(form.type),
    discount_value: form.type === 'full_discount' ? 0.9 : 10,
    gift_product_id: '',
    gift_product_name: '',
    gift_quantity: 1,
    max_discount: 0,
    sort_order: form.rules.length
  }
}

function getDiscountTypeForPromotionType(type: PromotionType): DiscountType {
  switch (type) {
    case 'full_reduce':
      return 'fixed'
    case 'full_discount':
      return 'percent'
    case 'full_gift':
      return 'gift'
    default:
      return 'fixed'
  }
}

function handleTypeChange() {
  // Update discount type for all rules when promotion type changes
  const discountType = getDiscountTypeForPromotionType(form.type)
  form.rules.forEach(rule => {
    rule.discount_type = discountType
    if (form.type === 'full_discount') {
      rule.discount_value = 0.9
    } else if (form.type === 'full_reduce') {
      rule.discount_value = 10
    }
  })
}

function addRule() {
  form.rules.push(getDefaultRule())
}

function removeRule(index: number) {
  form.rules.splice(index, 1)
  // Update sort order
  form.rules.forEach((rule, i) => {
    rule.sort_order = i
  })
}

function resetForm() {
  form.name = ''
  form.type = 'full_reduce'
  form.scope = 'all'
  form.scope_ids = []
  form.stackable = false
  form.priority = 0
  form.description = ''
  form.rules = [getDefaultRule()]
  dateRange.value = null
  formRef.value?.resetFields()
}

function handleClose() {
  resetForm()
  emit('update:visible', false)
}

function validateRules(): boolean {
  if (form.rules.length === 0) {
    ElMessage.warning('请至少添加一条优惠规则')
    return false
  }

  for (let i = 0; i < form.rules.length; i++) {
    const rule = form.rules[i]
    
    if (rule.condition_value <= 0) {
      ElMessage.warning(`规则 ${i + 1}: 条件值必须大于0`)
      return false
    }

    if (form.type === 'full_reduce' && rule.discount_value <= 0) {
      ElMessage.warning(`规则 ${i + 1}: 优惠金额必须大于0`)
      return false
    }

    if (form.type === 'full_discount') {
      if (rule.discount_value <= 0 || rule.discount_value >= 1) {
        ElMessage.warning(`规则 ${i + 1}: 折扣值必须在 0.01 到 0.99 之间`)
        return false
      }
    }

    if (form.type === 'full_gift') {
      if (!rule.gift_product_name) {
        ElMessage.warning(`规则 ${i + 1}: 请输入赠品名称`)
        return false
      }
      if (rule.gift_quantity <= 0) {
        ElMessage.warning(`规则 ${i + 1}: 赠品数量必须大于0`)
        return false
      }
    }
  }

  return true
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

  // Validate rules
  if (!validateRules()) {
    return
  }

  submitLoading.value = true
  try {
    // Build rules data
    const rulesData: CreatePromotionRuleRequest[] = form.rules.map((rule, index) => {
      const ruleData: CreatePromotionRuleRequest = {
        condition_type: rule.condition_type,
        condition_value: rule.condition_value,
        discount_type: rule.discount_type,
        discount_value: rule.discount_value,
        sort_order: index
      }

      if (form.type === 'full_discount' && rule.max_discount > 0) {
        ruleData.max_discount = rule.max_discount
      }

      if (form.type === 'full_gift') {
        ruleData.gift_product_name = rule.gift_product_name
        ruleData.gift_quantity = rule.gift_quantity
        if (rule.gift_product_id) {
          ruleData.gift_product_id = rule.gift_product_id
        }
      }

      return ruleData
    })

    const data: CreatePromotionRequest = {
      name: form.name,
      type: form.type,
      start_time: dateRange.value[0],
      end_time: dateRange.value[1],
      scope: form.scope,
      stackable: form.stackable,
      priority: form.priority,
      rules: rulesData
    }

    if (form.scope_ids.length > 0) {
      data.scope_ids = form.scope_ids
    }
    if (form.description) {
      data.description = form.description
    }

    if (isEdit.value && props.promotion) {
      await updatePromotion(props.promotion.id, data)
      ElMessage.success('更新成功')
    } else {
      await createPromotion(data)
      ElMessage.success('创建成功')
    }

    emit('success')
    handleClose()
  } catch (error) {
    console.error('Failed to save promotion:', error)
    ElMessage.error(isEdit.value ? '更新失败' : '创建失败')
  } finally {
    submitLoading.value = false
  }
}
</script>

<style scoped>
.promotion-form {
  padding: 0 20px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.4;
}

.rules-container {
  width: 100%;
}

.rule-item {
  background: #f5f7fa;
  border-radius: 8px;
  padding: 16px;
  margin-bottom: 12px;
}

.rule-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid #e4e7ed;
}

.rule-title {
  font-weight: 600;
  color: #303133;
}

.rule-content {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.rule-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.rule-label {
  width: 80px;
  color: #606266;
  font-size: 14px;
}

.rule-text {
  color: #606266;
  font-size: 14px;
}

.add-rule-btn {
  margin-top: 8px;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
