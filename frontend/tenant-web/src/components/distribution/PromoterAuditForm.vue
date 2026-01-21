<template>
  <el-dialog
    v-model="visible"
    :title="title"
    width="500px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
    >
      <el-form-item v-if="mode === 'audit'" label="审核结果" prop="approved">
        <el-radio-group v-model="form.approved">
          <el-radio :label="true">通过</el-radio>
          <el-radio :label="false">拒绝</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item v-if="mode === 'level'" label="推广员等级" prop="level">
        <el-select v-model="form.level" placeholder="请选择等级" style="width: 100%">
          <el-option
            v-for="level in levels"
            :key="level.id"
            :label="level.name"
            :value="level.id"
          />
        </el-select>
      </el-form-item>

      <el-form-item v-if="mode === 'disable'" label="清退原因" prop="reason">
        <el-input
          v-model="form.reason"
          type="textarea"
          :rows="3"
          placeholder="请输入清退原因"
        />
      </el-form-item>

      <el-form-item v-if="mode !== 'disable'" label="备注" prop="remark">
        <el-input
          v-model="form.remark"
          type="textarea"
          :rows="3"
          :placeholder="mode === 'audit' && !form.approved ? '请输入拒绝原因' : '请输入备注（可选）'"
        />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" :loading="loading" @click="handleSubmit">
        确定
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage } from 'element-plus'
import {
  auditPromoter,
  updatePromoterLevel,
  disablePromoter,
  type PromoterLevel
} from '@/api/distribution'

type FormMode = 'audit' | 'level' | 'disable'

const props = defineProps<{
  modelValue: boolean
  mode: FormMode
  promoterId: string
  levels?: PromoterLevel[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const title = computed(() => {
  const titles: Record<FormMode, string> = {
    audit: '审核推广员',
    level: '调整等级',
    disable: '清退推广员'
  }
  return titles[props.mode]
})

const formRef = ref<FormInstance>()
const loading = ref(false)

const form = ref({
  approved: true,
  level: '',
  reason: '',
  remark: ''
})

const rules = computed<FormRules>(() => {
  const baseRules: FormRules = {}
  
  if (props.mode === 'audit') {
    baseRules.approved = [{ required: true, message: '请选择审核结果', trigger: 'change' }]
  }
  
  if (props.mode === 'level') {
    baseRules.level = [{ required: true, message: '请选择等级', trigger: 'change' }]
  }
  
  if (props.mode === 'disable') {
    baseRules.reason = [{ required: true, message: '请输入清退原因', trigger: 'blur' }]
  }
  
  return baseRules
})

watch(() => props.modelValue, (val) => {
  if (val) {
    form.value = {
      approved: true,
      level: '',
      reason: '',
      remark: ''
    }
  }
})

function handleClose() {
  visible.value = false
  formRef.value?.resetFields()
}

async function handleSubmit() {
  if (!formRef.value) return
  
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    if (props.mode === 'audit') {
      await auditPromoter(props.promoterId, {
        approved: form.value.approved,
        remark: form.value.remark || undefined
      })
      ElMessage.success(form.value.approved ? '审核通过' : '已拒绝')
    } else if (props.mode === 'level') {
      await updatePromoterLevel(props.promoterId, {
        level: form.value.level,
        remark: form.value.remark || undefined
      })
      ElMessage.success('等级调整成功')
    } else if (props.mode === 'disable') {
      await disablePromoter(props.promoterId, {
        reason: form.value.reason
      })
      ElMessage.success('清退成功')
    }
    
    emit('success')
    handleClose()
  } catch (error: any) {
    ElMessage.error(error.message || '操作失败')
  } finally {
    loading.value = false
  }
}
</script>
