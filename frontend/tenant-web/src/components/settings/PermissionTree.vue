<template>
  <div class="permission-tree">
    <div v-for="group in permissionData" :key="group.key" class="permission-group">
      <div class="group-header">
        <el-checkbox
          v-model="groupChecked[group.key]"
          :indeterminate="groupIndeterminate[group.key]"
          :disabled="disabled"
          @change="handleGroupChange(group)"
        >
          {{ group.label }}
        </el-checkbox>
      </div>
      <div class="group-children">
        <el-checkbox
          v-for="child in group.children"
          :key="child.key"
          v-model="checkedMap[child.key]"
          :disabled="disabled"
          @change="handleChildChange(group)"
        >
          {{ child.label }}
        </el-checkbox>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'

interface PermissionChild {
  key: string
  label: string
}

interface PermissionGroup {
  key: string
  label: string
  children?: PermissionChild[]
}

const props = defineProps<{
  modelValue: string[]
  permissionData: PermissionGroup[]
  disabled?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: string[]): void
}>()

// Track checked state for each permission
const checkedMap = ref<Record<string, boolean>>({})

// Computed properties for group checkbox states
const groupChecked = computed(() => {
  const result: Record<string, boolean> = {}
  for (const group of props.permissionData) {
    if (group.children && group.children.length > 0) {
      result[group.key] = group.children.every(child => checkedMap.value[child.key])
    } else {
      result[group.key] = false
    }
  }
  return result
})

const groupIndeterminate = computed(() => {
  const result: Record<string, boolean> = {}
  for (const group of props.permissionData) {
    if (group.children && group.children.length > 0) {
      const checkedCount = group.children.filter(child => checkedMap.value[child.key]).length
      result[group.key] = checkedCount > 0 && checkedCount < group.children.length
    } else {
      result[group.key] = false
    }
  }
  return result
})

// Initialize checked state from modelValue
watch(
  () => props.modelValue,
  (newValue) => {
    const newCheckedMap: Record<string, boolean> = {}
    for (const group of props.permissionData) {
      if (group.children) {
        for (const child of group.children) {
          newCheckedMap[child.key] = newValue.includes(child.key)
        }
      }
    }
    checkedMap.value = newCheckedMap
  },
  { immediate: true }
)

// Watch permissionData changes to reinitialize
watch(
  () => props.permissionData,
  () => {
    const newCheckedMap: Record<string, boolean> = {}
    for (const group of props.permissionData) {
      if (group.children) {
        for (const child of group.children) {
          newCheckedMap[child.key] = props.modelValue.includes(child.key)
        }
      }
    }
    checkedMap.value = newCheckedMap
  },
  { immediate: true }
)

function handleGroupChange(group: PermissionGroup) {
  if (!group.children) return
  
  const isChecked = groupChecked.value[group.key]
  for (const child of group.children) {
    checkedMap.value[child.key] = isChecked
  }
  emitChange()
}

function handleChildChange(_group: PermissionGroup) {
  emitChange()
}

function emitChange() {
  const selectedPermissions: string[] = []
  for (const [key, checked] of Object.entries(checkedMap.value)) {
    if (checked) {
      selectedPermissions.push(key)
    }
  }
  emit('update:modelValue', selectedPermissions)
}
</script>

<style lang="scss" scoped>
.permission-tree {
  .permission-group {
    margin-bottom: 16px;

    &:last-child {
      margin-bottom: 0;
    }

    .group-header {
      font-weight: 500;
      margin-bottom: 8px;
      padding-bottom: 8px;
      border-bottom: 1px solid #ebeef5;

      :deep(.el-checkbox__label) {
        font-weight: 500;
        color: #303133;
      }
    }

    .group-children {
      display: flex;
      flex-wrap: wrap;
      gap: 12px;
      padding-left: 24px;

      .el-checkbox {
        margin-right: 0;
      }
    }
  }
}
</style>
