<template>
  <el-dialog
    :model-value="visible"
    :title="isEdit ? '编辑会员' : '创建会员'"
    width="600px"
    @close="handleClose"
    destroy-on-close
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
      v-loading="loading"
    >
      <!-- 基本信息 -->
      <el-divider content-position="left">基本信息</el-divider>
      
      <el-form-item label="昵称" prop="nickname">
        <el-input v-model="form.nickname" placeholder="请输入昵称" maxlength="50" />
      </el-form-item>
      
      <el-form-item label="手机号" prop="phone">
        <el-input v-model="form.phone" placeholder="请输入手机号" maxlength="11" />
      </el-form-item>
      
      <el-form-item label="真实姓名" prop="real_name">
        <el-input v-model="form.real_name" placeholder="请输入真实姓名" maxlength="20" />
      </el-form-item>
      
      <el-form-item label="性别" prop="gender">
        <el-radio-group v-model="form.gender">
          <el-radio :label="0">未知</el-radio>
          <el-radio :label="1">男</el-radio>
          <el-radio :label="2">女</el-radio>
        </el-radio-group>
      </el-form-item>
      
      <el-form-item label="生日" prop="birthday">
        <el-date-picker
          v-model="form.birthday"
          type="date"
          placeholder="选择生日"
          value-format="YYYY-MM-DD"
          style="width: 100%"
        />
      </el-form-item>
      
      <el-form-item label="备注" prop="remark">
        <el-input
          v-model="form.remark"
          type="textarea"
          :rows="3"
          placeholder="请输入备注信息"
          maxlength="500"
          show-word-limit
        />
      </el-form-item>

      <!-- 会员等级调整（仅编辑模式） -->
      <template v-if="isEdit">
        <el-divider content-position="left">会员等级</el-divider>
        
        <el-form-item label="当前等级">
          <el-tag :color="getLevelColor(currentLevel)" effect="dark">
            {{ getLevelLabel(currentLevel) }}
          </el-tag>
        </el-form-item>
        
        <el-form-item label="调整等级" prop="level">
          <el-select v-model="form.level" placeholder="选择会员等级" style="width: 200px">
            <el-option
              v-for="level in memberLevels"
              :key="level.value"
              :label="level.label"
              :value="level.value"
            >
              <span :style="{ color: level.color }">{{ level.label }}</span>
            </el-option>
          </el-select>
          <span class="form-tip">手动调整会员等级</span>
        </el-form-item>

        <!-- 积分调整 -->
        <el-divider content-position="left">积分调整</el-divider>
        
        <el-form-item label="当前积分">
          <span class="points-value">{{ currentPoints }}</span>
        </el-form-item>
        
        <el-form-item label="调整类型" prop="points_action">
          <el-radio-group v-model="form.points_action">
            <el-radio label="add">增加积分</el-radio>
            <el-radio label="deduct">扣减积分</el-radio>
          </el-radio-group>
        </el-form-item>
        
        <el-form-item label="调整数量" prop="points_amount">
          <el-input-number
            v-model="form.points_amount"
            :min="0"
            :max="form.points_action === 'deduct' ? currentPoints : 999999"
            :precision="0"
            style="width: 200px"
          />
          <span class="form-tip">
            调整后积分：{{ calculateNewPoints }}
          </span>
        </el-form-item>
        
        <el-form-item label="调整原因" prop="points_remark">
          <el-input
            v-model="form.points_remark"
            placeholder="请输入积分调整原因"
            maxlength="200"
          />
        </el-form-item>
      </template>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" @click="handleSubmit" :loading="submitting">
        {{ isEdit ? '保存' : '创建' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import {
  createMember,
  updateMember,
  getMember,
  adjustMemberLevel,
  adjustMemberPoints,
  getLevelLabel,
  getLevelColor,
  type Member,
  type MemberLevel,
  type CreateMemberRequest,
  type UpdateMemberRequest
} from '@/api/member'

// Props
const props = defineProps<{
  visible: boolean
  memberId?: string
}>()

// Emits
const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

// Computed
const isEdit = computed(() => !!props.memberId)

// Member levels
const memberLevels = [
  { value: 'normal', label: '普通会员', color: '#909399' },
  { value: 'silver', label: '白银会员', color: '#C0C0C0' },
  { value: 'gold', label: '黄金会员', color: '#FFD700' },
  { value: 'platinum', label: '铂金会员', color: '#E5E4E2' },
  { value: 'diamond', label: '钻石会员', color: '#B9F2FF' }
]

// Form ref
const formRef = ref<FormInstance>()

// State
const loading = ref(false)
const submitting = ref(false)
const currentLevel = ref<MemberLevel>('normal')
const currentPoints = ref(0)

// Form data
const form = reactive({
  nickname: '',
  phone: '',
  real_name: '',
  gender: 0,
  birthday: '',
  remark: '',
  level: '' as MemberLevel | '',
  points_action: 'add' as 'add' | 'deduct',
  points_amount: 0,
  points_remark: ''
})

// Validation rules
const rules: FormRules = {
  nickname: [
    { required: true, message: '请输入昵称', trigger: 'blur' },
    { min: 1, max: 50, message: '昵称长度在1-50个字符', trigger: 'blur' }
  ],
  phone: [
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' }
  ],
  points_amount: [
    { 
      validator: (_rule, value, callback) => {
        if (form.points_action === 'deduct' && value > currentPoints.value) {
          callback(new Error('扣减积分不能超过当前积分'))
        } else {
          callback()
        }
      },
      trigger: 'change'
    }
  ]
}

// Computed new points
const calculateNewPoints = computed(() => {
  if (form.points_action === 'add') {
    return currentPoints.value + form.points_amount
  } else {
    return Math.max(0, currentPoints.value - form.points_amount)
  }
})

// Watch visible to load data
watch(() => props.visible, async (newVal) => {
  if (newVal && props.memberId) {
    await loadMember()
  } else if (newVal) {
    resetForm()
  }
})

// Load member data
async function loadMember() {
  if (!props.memberId) return
  
  loading.value = true
  try {
    const member = await getMember(props.memberId)
    
    // Fill form with member data
    form.nickname = member.nickname
    form.phone = member.phone || ''
    form.real_name = member.real_name || ''
    form.gender = member.gender || 0
    form.birthday = member.birthday ? member.birthday.split('T')[0] : ''
    form.remark = member.remark || ''
    form.level = member.level
    
    // Store current values
    currentLevel.value = member.level
    currentPoints.value = member.points_balance || 0
    
    // Reset points adjustment
    form.points_action = 'add'
    form.points_amount = 0
    form.points_remark = ''
  } catch (error) {
    console.error('Failed to load member:', error)
    ElMessage.error('加载会员信息失败')
  } finally {
    loading.value = false
  }
}

// Reset form
function resetForm() {
  form.nickname = ''
  form.phone = ''
  form.real_name = ''
  form.gender = 0
  form.birthday = ''
  form.remark = ''
  form.level = ''
  form.points_action = 'add'
  form.points_amount = 0
  form.points_remark = ''
  currentLevel.value = 'normal'
  currentPoints.value = 0
  formRef.value?.resetFields()
}

// Handle close
function handleClose() {
  resetForm()
  emit('update:visible', false)
}

// Handle submit
async function handleSubmit() {
  if (!formRef.value) return
  
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  
  submitting.value = true
  try {
    if (isEdit.value && props.memberId) {
      // Update member basic info
      const updateData: UpdateMemberRequest = {
        nickname: form.nickname,
        phone: form.phone || undefined,
        real_name: form.real_name || undefined,
        gender: form.gender,
        birthday: form.birthday || undefined,
        remark: form.remark || undefined
      }
      await updateMember(props.memberId, updateData)
      
      // Adjust level if changed
      if (form.level && form.level !== currentLevel.value) {
        await adjustMemberLevel(props.memberId, {
          level: form.level,
          remark: '管理员手动调整'
        })
      }
      
      // Adjust points if amount > 0
      if (form.points_amount > 0) {
        await adjustMemberPoints(props.memberId, {
          action: form.points_action,
          amount: form.points_amount,
          remark: form.points_remark || '管理员手动调整'
        })
      }
      
      ElMessage.success('会员信息更新成功')
    } else {
      // Create new member
      const createData: CreateMemberRequest = {
        nickname: form.nickname,
        phone: form.phone || undefined,
        real_name: form.real_name || undefined,
        gender: form.gender,
        birthday: form.birthday || undefined,
        remark: form.remark || undefined
      }
      await createMember(createData)
      ElMessage.success('会员创建成功')
    }
    
    emit('success')
    handleClose()
  } catch (error) {
    console.error('Failed to save member:', error)
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.form-tip {
  margin-left: 12px;
  color: #909399;
  font-size: 12px;
}

.points-value {
  font-size: 18px;
  font-weight: 600;
  color: #409eff;
}
</style>
