<template>
  <el-dialog
    :model-value="visible"
    :title="isEdit ? '编辑角色' : '新增角色'"
    width="700px"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="formData"
      :rules="rules"
      label-width="100px"
      v-loading="loading"
    >
      <el-form-item label="角色名称" prop="name">
        <el-input
          v-model="formData.name"
          placeholder="请输入角色名称"
          maxlength="50"
        />
      </el-form-item>

      <el-form-item label="角色描述" prop="description">
        <el-input
          v-model="formData.description"
          type="textarea"
          :rows="2"
          placeholder="请输入角色描述"
          maxlength="200"
        />
      </el-form-item>

      <el-form-item label="权限配置" prop="permissions">
        <div class="permission-tree-wrapper">
          <div class="permission-actions">
            <el-button size="small" @click="handleSelectAll">全选</el-button>
            <el-button size="small" @click="handleDeselectAll">取消全选</el-button>
            <el-button size="small" @click="handleExpandAll">展开全部</el-button>
            <el-button size="small" @click="handleCollapseAll">收起全部</el-button>
          </div>
          <el-tree
            ref="treeRef"
            :data="permissionTree"
            :props="treeProps"
            show-checkbox
            node-key="id"
            :default-expand-all="false"
            :default-checked-keys="formData.permissions"
            @check="handleTreeCheck"
            class="permission-tree"
          >
            <template #default="{ data }">
              <span class="tree-node">
                <span>{{ data.label }}</span>
                <span v-if="data.description" class="node-desc">{{ data.description }}</span>
              </span>
            </template>
          </el-tree>
        </div>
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
import { ref, reactive, watch, computed, nextTick } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import type { ElTree } from 'element-plus'
import { roleApi, type Role, type Permission } from '@/api/admin'

interface TreeNode {
  id: string
  label: string
  description?: string
  children?: TreeNode[]
}

const props = defineProps<{
  visible: boolean
  role?: Role | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

const formRef = ref<FormInstance>()
const treeRef = ref<InstanceType<typeof ElTree>>()
const loading = ref(false)
const submitting = ref(false)
const allPermissions = ref<Permission[]>([])

const isEdit = computed(() => !!props.role)

const formData = reactive({
  name: '',
  description: '',
  permissions: [] as string[]
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入角色名称', trigger: 'blur' },
    { min: 2, max: 50, message: '角色名称长度为2-50个字符', trigger: 'blur' }
  ]
}

const treeProps = {
  children: 'children',
  label: 'label'
}

// Module name mapping
const moduleNames: Record<string, string> = {
  system: '系统管理',
  tenant: '租户管理',
  traffic: '流量管理',
  key: '密钥管理'
}

// Build permission tree from flat permissions
const permissionTree = computed<TreeNode[]>(() => {
  const groups: Record<string, TreeNode> = {}
  
  allPermissions.value.forEach(perm => {
    if (!groups[perm.module]) {
      groups[perm.module] = {
        id: `module_${perm.module}`,
        label: moduleNames[perm.module] || perm.module,
        children: []
      }
    }
    groups[perm.module].children!.push({
      id: perm.code,
      label: perm.name,
      description: perm.description
    })
  })
  
  return Object.values(groups)
})

// Load permissions
async function loadPermissions() {
  try {
    const res = await roleApi.getPermissions()
    allPermissions.value = res || []
  } catch (error) {
    console.error('Failed to load permissions:', error)
  }
}

// Reset form
function resetForm() {
  formData.name = ''
  formData.description = ''
  formData.permissions = []
  formRef.value?.clearValidate()
  nextTick(() => {
    treeRef.value?.setCheckedKeys([])
  })
}

// Load role data for editing
async function loadRoleData() {
  if (!props.role) return
  
  loading.value = true
  try {
    const roleData = await roleApi.getById(props.role.id)
    formData.name = roleData.name
    formData.description = roleData.description || ''
    formData.permissions = roleData.permissions || []
    
    // Set tree checked keys after tree is rendered
    nextTick(() => {
      treeRef.value?.setCheckedKeys(formData.permissions)
    })
  } catch (error) {
    ElMessage.error('加载角色信息失败')
  } finally {
    loading.value = false
  }
}

// Handle tree check change
function handleTreeCheck() {
  // Get only leaf nodes (actual permissions, not module groups)
  const checkedKeys = treeRef.value?.getCheckedKeys(true) as string[]
  formData.permissions = checkedKeys.filter(key => !key.startsWith('module_'))
}

// Select all permissions
function handleSelectAll() {
  const allKeys = allPermissions.value.map(p => p.code)
  treeRef.value?.setCheckedKeys(allKeys)
  formData.permissions = allKeys
}

// Deselect all permissions
function handleDeselectAll() {
  treeRef.value?.setCheckedKeys([])
  formData.permissions = []
}

// Expand all nodes
function handleExpandAll() {
  const nodes = treeRef.value?.store?.nodesMap
  if (nodes) {
    Object.values(nodes).forEach((node: any) => {
      node.expanded = true
    })
  }
}

// Collapse all nodes
function handleCollapseAll() {
  const nodes = treeRef.value?.store?.nodesMap
  if (nodes) {
    Object.values(nodes).forEach((node: any) => {
      node.expanded = false
    })
  }
}

// Watch visible change
watch(() => props.visible, async (val) => {
  if (val) {
    await loadPermissions()
    if (props.role) {
      loadRoleData()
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
      if (isEdit.value && props.role) {
        await roleApi.update(props.role.id, {
          name: formData.name,
          description: formData.description,
          permissions: formData.permissions
        })
        ElMessage.success('更新成功')
      } else {
        await roleApi.create({
          name: formData.name,
          description: formData.description,
          permissions: formData.permissions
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

<style scoped>
.permission-tree-wrapper {
  width: 100%;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 12px;
}

.permission-actions {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid #ebeef5;
}

.permission-tree {
  max-height: 350px;
  overflow-y: auto;
}

.tree-node {
  display: flex;
  align-items: center;
  gap: 8px;
}

.node-desc {
  font-size: 12px;
  color: #909399;
}
</style>
