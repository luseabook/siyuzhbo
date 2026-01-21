<template>
  <el-dialog
    v-model="dialogVisible"
    :title="dialogTitle"
    width="500px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form ref="formRef" :model="formData" :rules="formRules" label-width="100px">
      <el-form-item label="选择新推广员" prop="new_promoter_id">
        <PromoterSelect
          v-model="formData.new_promoter_id"
          placeholder="搜索推广员"
          :exclude-ids="excludePromoterIds"
          width="100%"
          @change="handlePromoterChange"
        />
      </el-form-item>
      
      <el-form-item label="备注" prop="remark">
        <el-input
          v-model="formData.remark"
          type="textarea"
          :rows="3"
          placeholder="请输入换绑原因（选填）"
          maxlength="200"
          show-word-limit
        />
      </el-form-item>
    </el-form>

    <!-- 影响信息 -->
    <div class="affected-info" v-if="affectedCount > 0">
      <el-icon class="info-icon"><InfoFilled /></el-icon>
      <span>将影响 <span class="count">{{ affectedCount }}</span> {{ affectedLabel }}</span>
    </div>

    <!-- 选中的推广员信息 -->
    <div class="selected-promoter" v-if="selectedPromoter">
      <div class="promoter-card">
        <el-avatar :src="selectedPromoter.avatar || selectedPromoter.member_avatar" :size="40">
          {{ getInitial(selectedPromoter) }}
        </el-avatar>
        <div class="promoter-detail">
          <div class="promoter-name">{{ selectedPromoter.nickname || selectedPromoter.name || selectedPromoter.member_name }}</div>
          <div class="promoter-phone">{{ selectedPromoter.phone || selectedPromoter.member_phone || '-' }}</div>
        </div>
        <el-tag v-if="selectedPromoter.level_name" size="small" type="primary">
          {{ selectedPromoter.level_name }}
        </el-tag>
      </div>
    </div>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" :loading="loading" @click="handleConfirm">
        确认换绑
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { InfoFilled } from '@element-plus/icons-vue'
import PromoterSelect from './PromoterSelect.vue'

interface PromoterOption {
  id: string
  nickname?: string
  name?: string
  member_name?: string
  phone?: string
  member_phone?: string
  avatar?: string
  member_avatar?: string
  level_name?: string
}

const props = withDefaults(defineProps<{
  visible: boolean
  type?: 'customer' | 'promoter'
  affectedCount?: number
  excludePromoterIds?: string[]
  title?: string
}>(), {
  type: 'customer',
  affectedCount: 1,
  excludePromoterIds: () => [],
  title: ''
})

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'confirm', data: { new_promoter_id: string; remark: string }): void
}>()

const formRef = ref<FormInstance>()
const loading = ref(false)
const selectedPromoter = ref<PromoterOption | null>(null)

const formData = ref({
  new_promoter_id: '',
  remark: ''
})

const formRules: FormRules = {
  new_promoter_id: [
    { required: true, message: '请选择新推广员', trigger: 'change' }
  ]
}

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const dialogTitle = computed(() => {
  if (props.title) return props.title
  if (props.type === 'promoter') {
    return props.affectedCount > 1 ? '批量换绑上级' : '换绑上级'
  }
  return props.affectedCount > 1 ? '批量换绑推广员' : '换绑推广员'
})

const affectedLabel = computed(() => {
  return props.type === 'promoter' ? '个推广员' : '个客户'
})

// Reset form when dialog opens
watch(() => props.visible, (visible) => {
  if (visible) {
    formData.value = {
      new_promoter_id: '',
      remark: ''
    }
    selectedPromoter.value = null
    formRef.value?.clearValidate()
  }
})

function getInitial(promoter: PromoterOption): string {
  const name = promoter.nickname || promoter.name || promoter.member_name || '?'
  return name[0]
}

function handlePromoterChange(_value: string | string[] | undefined, option: PromoterOption | PromoterOption[] | undefined) {
  if (option && !Array.isArray(option)) {
    selectedPromoter.value = option
  } else {
    selectedPromoter.value = null
  }
}

async function handleConfirm() {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
    
    loading.value = true
    emit('confirm', {
      new_promoter_id: formData.value.new_promoter_id,
      remark: formData.value.remark
    })
  } catch (error) {
    // Validation failed
  }
}

function handleClose() {
  dialogVisible.value = false
}

// Expose method to set loading state from parent
function setLoading(value: boolean) {
  loading.value = value
}

defineExpose({
  setLoading
})
</script>

<style scoped>
.affected-info {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: var(--el-color-info-light-9);
  border-radius: 4px;
  margin-bottom: 16px;
  color: var(--el-text-color-regular);
}

.affected-info .info-icon {
  color: var(--el-color-info);
  font-size: 16px;
}

.affected-info .count {
  color: var(--el-color-primary);
  font-weight: bold;
  font-size: 18px;
}

.selected-promoter {
  margin-top: 16px;
}

.promoter-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  background: var(--el-fill-color-light);
  border-radius: 8px;
  border: 1px solid var(--el-border-color-lighter);
}

.promoter-detail {
  flex: 1;
  min-width: 0;
}

.promoter-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.promoter-phone {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-top: 2px;
}
</style>
