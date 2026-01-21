<template>
  <el-dialog
    v-model="visible"
    title="导出会员数据"
    width="600px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div class="member-export">
      <el-alert
        title="导出说明"
        type="info"
        :closable="false"
        show-icon
        style="margin-bottom: 20px"
      >
        <template #default>
          <p style="margin: 5px 0 0 0;">
            将根据当前筛选条件导出会员数据，包含会员ID、昵称、手机号、等级、余额、积分、注册时间、上级推荐人等字段。
          </p>
        </template>
      </el-alert>

      <el-form label-width="100px">
        <el-form-item label="筛选条件">
          <div class="filter-tags">
            <el-tag v-if="filter?.member_id" type="info" size="small">
              会员ID: {{ filter.member_id }}
            </el-tag>
            <el-tag v-if="filter?.keyword" type="info" size="small">
              关键词: {{ filter.keyword }}
            </el-tag>
            <el-tag v-if="filter?.level" type="info" size="small">
              等级: {{ getLevelLabel(filter.level) }}
            </el-tag>
            <el-tag v-if="!filter?.member_id && !filter?.keyword && !filter?.level" type="info" size="small">
              全部会员
            </el-tag>
          </div>
        </el-form-item>

        <el-form-item label="导出字段">
          <el-checkbox-group v-model="selectedFields">
            <el-checkbox v-for="field in exportFields" :key="field.value" :label="field.value">
              {{ field.label }}
            </el-checkbox>
          </el-checkbox-group>
        </el-form-item>
      </el-form>
    </div>

    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" @click="handleExport" :loading="exporting">
        <el-icon><Download /></el-icon>
        导出Excel
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Download } from '@element-plus/icons-vue'
import * as XLSX from 'xlsx'
import { exportMembers, getLevelLabel, type MemberFilter, type MemberExportItem } from '@/api/member'

// Props
const props = defineProps<{
  modelValue: boolean
  filter?: MemberFilter
}>()

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

// Computed
const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

// Export fields configuration
const exportFields = [
  { value: 'member_id', label: '会员ID' },
  { value: 'nickname', label: '昵称' },
  { value: 'phone', label: '手机号' },
  { value: 'level', label: '等级' },
  { value: 'balance', label: '累计消费' },
  { value: 'points', label: '积分' },
  { value: 'register_time', label: '注册时间' },
  { value: 'promoter_name', label: '上级推荐人' }
]

// State
const selectedFields = ref<string[]>(['member_id', 'nickname', 'phone', 'level', 'balance', 'points', 'register_time', 'promoter_name'])
const exporting = ref(false)

// Export handler
async function handleExport() {
  if (selectedFields.value.length === 0) {
    ElMessage.warning('请至少选择一个导出字段')
    return
  }

  exporting.value = true
  try {
    const result = await exportMembers(props.filter || {})
    
    if (!result.data || result.data.length === 0) {
      ElMessage.warning('没有符合条件的会员数据')
      return
    }

    // Build export data based on selected fields
    const exportData = result.data.map((item: MemberExportItem) => {
      const row: Record<string, any> = {}
      selectedFields.value.forEach(field => {
        const fieldConfig = exportFields.find(f => f.value === field)
        if (fieldConfig) {
          let value = item[field as keyof MemberExportItem]
          // Format level
          if (field === 'level' && value) {
            value = getLevelLabel(value as any)
          }
          row[fieldConfig.label] = value ?? ''
        }
      })
      return row
    })

    // Create workbook and worksheet
    const wb = XLSX.utils.book_new()
    const ws = XLSX.utils.json_to_sheet(exportData)

    // Set column widths
    const colWidths = selectedFields.value.map(field => {
      if (field === 'member_id') return { wch: 36 }
      if (field === 'phone') return { wch: 15 }
      if (field === 'register_time') return { wch: 20 }
      return { wch: 12 }
    })
    ws['!cols'] = colWidths

    XLSX.utils.book_append_sheet(wb, ws, '会员数据')

    // Generate filename with date
    const fileName = `会员数据_${new Date().toISOString().slice(0, 10)}.xlsx`
    XLSX.writeFile(wb, fileName)

    ElMessage.success(`成功导出 ${result.data.length} 条会员数据`)
    handleClose()
  } catch (error: any) {
    console.error('Failed to export members:', error)
    ElMessage.error(error?.response?.data?.message || '导出失败')
  } finally {
    exporting.value = false
  }
}

// Close handler
function handleClose() {
  visible.value = false
}

// Reset on open
watch(() => props.modelValue, (val) => {
  if (val) {
    selectedFields.value = ['member_id', 'nickname', 'phone', 'level', 'balance', 'points', 'register_time', 'promoter_name']
  }
})
</script>

<style scoped>
.member-export {
  padding: 10px 0;
}

.filter-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
