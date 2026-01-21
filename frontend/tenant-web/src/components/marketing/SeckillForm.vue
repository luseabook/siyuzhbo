<template>
  <el-dialog
    v-model="dialogVisible"
    :title="isEdit ? '编辑秒杀活动' : '创建秒杀活动'"
    width="700px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
      class="seckill-form"
    >
      <el-form-item label="活动名称" prop="title">
        <el-input v-model="form.title" placeholder="请输入活动名称" maxlength="50" show-word-limit />
      </el-form-item>

      <el-form-item label="活动描述" prop="description">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="2"
          placeholder="请输入活动描述"
          maxlength="200"
          show-word-limit
        />
      </el-form-item>

      <el-divider content-position="left">商品信息</el-divider>

      <el-form-item label="商品ID" prop="product_id">
        <el-input v-model="form.product_id" placeholder="请输入商品ID" />
      </el-form-item>

      <el-form-item label="商品名称" prop="product_name">
        <el-input v-model="form.product_name" placeholder="请输入商品名称" />
      </el-form-item>

      <el-form-item label="商品图片" prop="product_image">
        <el-input v-model="form.product_image" placeholder="请输入商品图片URL">
          <template #append>
            <el-button @click="previewImage">预览</el-button>
          </template>
        </el-input>
      </el-form-item>

      <el-divider content-position="left">价格与库存</el-divider>

      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="原价" prop="original_price">
            <el-input-number
              v-model="form.original_price"
              :min="0.01"
              :precision="2"
              :step="10"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="秒杀价" prop="seckill_price">
            <el-input-number
              v-model="form.seckill_price"
              :min="0.01"
              :precision="2"
              :step="1"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
      </el-row>

      <div class="discount-preview" v-if="form.original_price > 0 && form.seckill_price > 0">
        <span class="discount-label">优惠幅度：</span>
        <el-tag type="danger">
          省 {{ calculateDiscountAmount() }} 元 ({{ calculateDiscountPercent() }}% off)
        </el-tag>
      </div>

      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="秒杀库存" prop="total_stock">
            <el-input-number
              v-model="form.total_stock"
              :min="1"
              :step="10"
              style="width: 100%"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="限购数量" prop="limit_per_user">
            <el-input-number
              v-model="form.limit_per_user"
              :min="1"
              :max="form.total_stock"
              :step="1"
              style="width: 100%"
            />
            <div class="form-tip">每人最多可购买数量</div>
          </el-form-item>
        </el-col>
      </el-row>

      <el-divider content-position="left">活动时间</el-divider>

      <el-form-item label="活动时间" prop="dateRange" required>
        <el-date-picker
          v-model="dateRange"
          type="datetimerange"
          range-separator="至"
          start-placeholder="开始时间"
          end-placeholder="结束时间"
          value-format="YYYY-MM-DDTHH:mm:ss"
          :default-time="[new Date(2000, 1, 1, 0, 0, 0), new Date(2000, 1, 1, 23, 59, 59)]"
          style="width: 100%"
        />
      </el-form-item>

      <el-form-item label="排序" prop="sort_order">
        <el-input-number
          v-model="form.sort_order"
          :min="0"
          :max="9999"
          :step="1"
          style="width: 200px"
        />
        <div class="form-tip">数值越大排序越靠前</div>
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

    <!-- 图片预览弹窗 -->
    <el-dialog v-model="previewVisible" title="图片预览" width="400px" append-to-body>
      <el-image :src="form.product_image" fit="contain" style="width: 100%" />
    </el-dialog>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import {
  createSeckill,
  updateSeckill,
  type Seckill,
  type CreateSeckillRequest
} from '@/api/seckill'

const props = defineProps<{
  visible: boolean
  seckill: Seckill | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

const formRef = ref<FormInstance>()
const submitLoading = ref(false)
const previewVisible = ref(false)
const dateRange = ref<[string, string] | null>(null)

const form = reactive({
  title: '',
  description: '',
  cover_image: '',
  product_id: '',
  product_name: '',
  product_image: '',
  original_price: 100,
  seckill_price: 50,
  total_stock: 100,
  limit_per_user: 1,
  sort_order: 0
})

const rules: FormRules = {
  title: [
    { required: true, message: '请输入活动名称', trigger: 'blur' },
    { min: 2, max: 50, message: '名称长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  product_id: [
    { required: true, message: '请输入商品ID', trigger: 'blur' }
  ],
  product_name: [
    { required: true, message: '请输入商品名称', trigger: 'blur' }
  ],
  original_price: [
    { required: true, message: '请输入原价', trigger: 'blur' }
  ],
  seckill_price: [
    { required: true, message: '请输入秒杀价', trigger: 'blur' }
  ],
  total_stock: [
    { required: true, message: '请输入秒杀库存', trigger: 'blur' }
  ],
  limit_per_user: [
    { required: true, message: '请输入限购数量', trigger: 'blur' }
  ]
}

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const isEdit = computed(() => !!props.seckill)

// Watch for seckill changes to populate form
watch(() => props.seckill, (seckill) => {
  if (seckill) {
    form.title = seckill.title
    form.description = seckill.description || ''
    form.cover_image = seckill.cover_image || ''
    form.product_id = seckill.product_id
    form.product_name = seckill.product_name
    form.product_image = seckill.product_image || ''
    form.original_price = seckill.original_price
    form.seckill_price = seckill.seckill_price
    form.total_stock = seckill.total_stock
    form.limit_per_user = seckill.limit_per_user
    form.sort_order = seckill.sort_order
    dateRange.value = [seckill.start_time, seckill.end_time]
  } else {
    resetForm()
  }
}, { immediate: true })

function calculateDiscountAmount(): string {
  const discount = form.original_price - form.seckill_price
  return discount.toFixed(2)
}

function calculateDiscountPercent(): string {
  if (form.original_price <= 0) return '0'
  const percent = ((form.original_price - form.seckill_price) / form.original_price * 100)
  return percent.toFixed(0)
}

function previewImage() {
  if (form.product_image) {
    previewVisible.value = true
  } else {
    ElMessage.warning('请先输入图片URL')
  }
}

function resetForm() {
  form.title = ''
  form.description = ''
  form.cover_image = ''
  form.product_id = ''
  form.product_name = ''
  form.product_image = ''
  form.original_price = 100
  form.seckill_price = 50
  form.total_stock = 100
  form.limit_per_user = 1
  form.sort_order = 0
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
    ElMessage.warning('请选择活动时间')
    return
  }

  // Validate price
  if (form.seckill_price >= form.original_price) {
    ElMessage.warning('秒杀价必须低于原价')
    return
  }

  submitLoading.value = true
  try {
    const data: CreateSeckillRequest = {
      title: form.title,
      product_id: form.product_id,
      product_name: form.product_name,
      original_price: form.original_price,
      seckill_price: form.seckill_price,
      total_stock: form.total_stock,
      limit_per_user: form.limit_per_user,
      start_time: dateRange.value[0],
      end_time: dateRange.value[1],
      sort_order: form.sort_order
    }

    if (form.description) data.description = form.description
    if (form.cover_image) data.cover_image = form.cover_image
    if (form.product_image) data.product_image = form.product_image

    if (isEdit.value && props.seckill) {
      await updateSeckill(props.seckill.id, data)
      ElMessage.success('更新成功')
    } else {
      await createSeckill(data)
      ElMessage.success('创建成功')
    }

    emit('success')
    handleClose()
  } catch (error) {
    console.error('Failed to save seckill:', error)
    ElMessage.error(isEdit.value ? '更新失败' : '创建失败')
  } finally {
    submitLoading.value = false
  }
}
</script>

<style scoped>
.seckill-form {
  padding: 0 20px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.4;
}

.discount-preview {
  margin: -10px 0 20px 100px;
  display: flex;
  align-items: center;
  gap: 8px;
}

.discount-label {
  font-size: 14px;
  color: #606266;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
