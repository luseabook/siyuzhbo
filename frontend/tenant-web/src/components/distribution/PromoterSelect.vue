<template>
  <el-select
    v-model="selectedValue"
    :placeholder="placeholder"
    :disabled="disabled"
    :clearable="clearable"
    :multiple="multiple"
    filterable
    remote
    :remote-method="handleSearch"
    :loading="loading"
    :style="{ width: width }"
    @change="handleChange"
    @clear="handleClear"
  >
    <el-option
      v-for="item in promoterList"
      :key="item.id"
      :label="getLabel(item)"
      :value="item.id"
      :disabled="isDisabled(item)"
    >
      <div class="promoter-option">
        <el-avatar :src="item.avatar || item.member_avatar" :size="24">
          {{ getInitial(item) }}
        </el-avatar>
        <div class="promoter-info">
          <span class="promoter-name">{{ item.nickname || item.name || item.member_name || '未知' }}</span>
          <span class="promoter-phone">{{ item.phone || item.member_phone || '-' }}</span>
        </div>
        <el-tag v-if="item.level_name" size="small" type="info" class="promoter-level">
          {{ item.level_name }}
        </el-tag>
      </div>
    </el-option>
    <template #empty>
      <div class="empty-tip">
        {{ loading ? '搜索�?..' : searchKeyword ? '未找到匹配的推广�? : '请输入关键词搜索' }}
      </div>
    </template>
  </el-select>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import request from '@/utils/request'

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
  status?: string
}

const props = withDefaults(defineProps<{
  modelValue?: string | string[]
  placeholder?: string
  disabled?: boolean
  clearable?: boolean
  multiple?: boolean
  width?: string
  excludeIds?: string[]
  status?: string
  initialOptions?: PromoterOption[]
}>(), {
  placeholder: '搜索推广员',
  disabled: false,
  clearable: true,
  multiple: false,
  width: '100%',
  excludeIds: () => [],
  status: 'active',
  initialOptions: () => []
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string | string[] | undefined): void
  (e: 'change', value: string | string[] | undefined, option: PromoterOption | PromoterOption[] | undefined): void
}>()

const loading = ref(false)
const promoterList = ref<PromoterOption[]>([])
const searchKeyword = ref('')

// Initialize with initial options if provided
watch(() => props.initialOptions, (options) => {
  if (options && options.length > 0) {
    promoterList.value = options
  }
}, { immediate: true })

const selectedValue = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

function getLabel(item: PromoterOption): string {
  return item.nickname || item.name || item.member_name || '未知'
}

function getInitial(item: PromoterOption): string {
  const name = item.nickname || item.name || item.member_name || '?'
  return name[0]
}

function isDisabled(item: PromoterOption): boolean {
  return props.excludeIds.includes(item.id)
}

async function handleSearch(query: string) {
  searchKeyword.value = query
  if (!query || query.trim().length === 0) {
    // Keep initial options if no search query
    if (props.initialOptions && props.initialOptions.length > 0) {
      promoterList.value = props.initialOptions
    } else {
      promoterList.value = []
    }
    return
  }

  loading.value = true
  try {
    const params: Record<string, any> = {
      keyword: query.trim(),
      page: 1,
      page_size: 20
    }
    if (props.status) {
      params.status = props.status
    }

    const res = await request.get('/distribution/promoters', { params })
    const items = res.items || res.data?.list || []
    promoterList.value = items.map((item: any) => ({
      id: item.id,
      nickname: item.nickname,
      name: item.name,
      member_name: item.member_name,
      phone: item.phone,
      member_phone: item.member_phone,
      avatar: item.avatar,
      member_avatar: item.member_avatar,
      level_name: item.level_name,
      status: item.status
    }))
  } catch (error) {
    console.error('Failed to search promoters:', error)
    promoterList.value = []
  } finally {
    loading.value = false
  }
}

function handleChange(value: string | string[] | undefined) {
  let selectedOption: PromoterOption | PromoterOption[] | undefined

  if (props.multiple && Array.isArray(value)) {
    selectedOption = promoterList.value.filter(item => value.includes(item.id))
  } else if (value) {
    selectedOption = promoterList.value.find(item => item.id === value)
  }

  emit('change', value, selectedOption)
}

function handleClear() {
  emit('update:modelValue', props.multiple ? [] : undefined)
  emit('change', props.multiple ? [] : undefined, undefined)
}

// Expose method to load promoter by ID (useful for initial value display)
async function loadPromoterById(id: string): Promise<PromoterOption | null> {
  try {
    const res = await request.get(`/distribution/promoters/${id}`)
    const promoter = res.promoter || res.data?.promoter
    if (promoter) {
      const option: PromoterOption = {
        id: promoter.id,
        nickname: promoter.nickname,
        name: promoter.name,
        member_name: promoter.member_name,
        phone: promoter.phone,
        member_phone: promoter.member_phone,
        avatar: promoter.avatar,
        member_avatar: promoter.member_avatar,
        level_name: promoter.level_name,
        status: promoter.status
      }
      // Add to list if not exists
      if (!promoterList.value.find(p => p.id === id)) {
        promoterList.value.push(option)
      }
      return option
    }
    return null
  } catch (error) {
    console.error('Failed to load promoter:', error)
    return null
  }
}

defineExpose({
  loadPromoterById
})
</script>

<style scoped>
.promoter-option {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;
}

.promoter-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.promoter-name {
  font-size: 14px;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.promoter-phone {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.promoter-level {
  flex-shrink: 0;
}

.empty-tip {
  padding: 10px 0;
  text-align: center;
  color: var(--el-text-color-secondary);
  font-size: 14px;
}
</style>
