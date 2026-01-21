<template>
  <el-dialog
    :model-value="visible"
    :title="isEdit ? '编辑管理员' : '新增管理员'"
    width="500px"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="formData"
      :rules="rules"
      label-width="100px"
      v-loading="loading"
    >
      <el-form-item label="用户名" prop="username">
        <el-input
          v-model="formData.username"
          placeholder="请输入用户名"
          :disabled="isEdit"
        />
      </el-form-item>

      <el-form-item v-if="!isEdit" label="密码" prop="password">
        <el-input
          v-model="formData.password"
          type="password"
          placeholder="请输入密码"
          show-password
        />
      </el-form-item>

      <el-form-item label="真实姓名" prop="real_name">
        <el-input v-model="formData.real_name" placeholder="请输入真实姓名" />
      </el-form-item>

      <el-form-item label="邮箱" prop="email">
        <el-input v-model="formData.email" placeholder="请输入邮箱" />
      </el-form-item>

      <el-form-item label="手机号" prop="phone">
        <el-input v-model="formData.phone" placeholder="请输入手机号" />
      </el-form-item>

      <el-form-item label="角色" prop="role_ids">
        <el-select
          v-model="formData.role_ids"
          multiple
          placeholder="请选择角色"
          style="width: 100%"
        >
          <el-option
            v-for="role in roles"
            :key="role.id"
            :label="role.name"
            :value="role.id"
          />
        </el-select>
      </el-form-item>

      <el-form-item v-if="isEdit" label="状态" prop="status">
        <el-select v-model="formData.status" placeholder="请选择状态">
          <el-option label="启用" value="active" />
          <el-option label="禁用" value="disabled" />
        </el-select>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="handleSubmit">
        确定
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, watch, computed } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { adminUserApi, roleApi, type AdminUser, type Role } from '@/api/admin'

const props = defineProps<{
  visible: boolean
  user?: AdminUser | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

const formRef = ref<FormInstance>()
const loading = ref(false)
const submitting = ref(false)
const roles = ref<Role[]>([])

const isEdit = computed(() => !!props.user)

const formData = reactive({
  username: '',
  password: '',
  real_name: '',
  email: '',
  phone: '',
  role_ids: [] as string[],
  status: 'active'
})

const rules: FormRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 50, message: '用户名长度为3-50个字符', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码至少6个字符', trigger: 'blur' }
  ],
  email: [
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ]
}

// Load roles
async function loadRoles() {
  try {
    const res = await roleApi.getAll()
    roles.value = res.data || []
  } catch (error) {
    console.error('Failed to load roles:', error)
  }
}

// Reset form
function resetForm() {
  formData.username = ''
  formData.password = ''
  formData.real_name = ''
  formData.email = ''
  formData.phone = ''
  formData.role_ids = []
  formData.status = 'active'
  formRef.value?.clearValidate()
}

// Load user data for editing
async function loadUserData() {
  if (!props.user) return
  
  loading.value = true
  try {
    const userData = await adminUserApi.getById(props.user.id)
    formData.username = userData.username
    formData.real_name = userData.real_name || ''
    formData.email = userData.email || ''
    formData.phone = userData.phone || ''
    formData.status = userData.status
    formData.role_ids = userData.roles?.map(r => r.id) || []
  } catch (error) {
    ElMessage.error('加载用户信息失败')
  } finally {
    loading.value = false
  }
}

// Watch visible change
watch(() => props.visible, (val) => {
  if (val) {
    loadRoles()
    if (props.user) {
      loadUserData()
    } else {
      resetForm()
    }
  }
})

function handleClose() {
  emit('update:visible', false)
  resetForm()
}

async function handleSubmit() {
  if (!formRef.value) return
  
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    
    submitting.value = true
    try {
      if (isEdit.value && props.user) {
        await adminUserApi.update(props.user.id, {
          real_name: formData.real_name,
          email: formData.email,
          phone: formData.phone,
          status: formData.status,
          role_ids: formData.role_ids
        })
        ElMessage.success('更新成功')
      } else {
        await adminUserApi.create({
          username: formData.username,
          password: formData.password,
          real_name: formData.real_name,
          email: formData.email,
          phone: formData.phone,
          role_ids: formData.role_ids
        })
        ElMessage.success('创建成功')
      }
      emit('success')
      handleClose()
    } catch (error: any) {
      const msg = error.response?.data?.message || '操作失败'
      ElMessage.error(msg)
    } finally {
      submitting.value = false
    }
  })
}
</script>
