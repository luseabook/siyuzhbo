<template>
  <div class="free-rule-editor">
    <div class="rule-header">
      <span class="rule-title">{{ title }}</span>
      <el-button type="primary" link @click="handleAddRule">
        <el-icon><Plus /></el-icon>
        添加包邮规则
      </el-button>
    </div>

    <el-table :data="rules" border class="rule-table" v-if="rules.length > 0">
      <el-table-column label="包邮区域" min-width="200">
        <template #default="{ row, $index }">
          <el-cascader
            v-model="row.regions"
            :options="regionOptions"
            :props="cascaderProps"
            placeholder="选择包邮区域"
            clearable
            filterable
            collapse-tags
            collapse-tags-tooltip
            style="width: 100%"
            @change="handleRuleChange($index)"
          />
        </template>
      </el-table-column>
      <el-table-column label="包邮条件" width="150">
        <template #default="{ row, $index }">
          <el-select v-model="row.free_type" @change="handleRuleChange($index)">
            <el-option label="满金额包邮" value="amount" />
            <el-option label="满件数包邮" value="quantity" />
          </el-select>
        </template>
      </el-table-column>
      <el-table-column label="条件值" width="180">
        <template #default="{ row, $index }">
          <el-input-number
            v-model="row.free_value"
            :min="0.01"
            :precision="row.free_type === 'amount' ? 2 : 0"
            :step="row.free_type === 'amount' ? 10 : 1"
            size="small"
            controls-position="right"
            @change="handleRuleChange($index)"
          />
          <span class="unit-text">{{ row.free_type === 'amount' ? '元' : '件' }}</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="80" fixed="right">
        <template #default="{ $index }">
          <el-button type="danger" link @click="handleRemoveRule($index)">
            <el-icon><Delete /></el-icon>
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-empty v-else description="暂无包邮规则" :image-size="60">
      <template #description>
        <span class="empty-desc">暂无包邮规则，可添加满额或满件包邮条件</span>
      </template>
    </el-empty>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Plus, Delete } from '@element-plus/icons-vue'
import type { CreateFreightFreeRuleItem } from '@/api/freight'

// China province data for cascader
const regionOptions = [
  { value: '全国', label: '全国' },
  { value: '北京市', label: '北京市' },
  { value: '天津市', label: '天津市' },
  { value: '河北省', label: '河北省' },
  { value: '山西省', label: '山西省' },
  { value: '内蒙古自治区', label: '内蒙古自治区' },
  { value: '辽宁省', label: '辽宁省' },
  { value: '吉林省', label: '吉林省' },
  { value: '黑龙江省', label: '黑龙江省' },
  { value: '上海市', label: '上海市' },
  { value: '江苏省', label: '江苏省' },
  { value: '浙江省', label: '浙江省' },
  { value: '安徽省', label: '安徽省' },
  { value: '福建省', label: '福建省' },
  { value: '江西省', label: '江西省' },
  { value: '山东省', label: '山东省' },
  { value: '河南省', label: '河南省' },
  { value: '湖北省', label: '湖北省' },
  { value: '湖南省', label: '湖南省' },
  { value: '广东省', label: '广东省' },
  { value: '广西壮族自治区', label: '广西壮族自治区' },
  { value: '海南省', label: '海南省' },
  { value: '重庆市', label: '重庆市' },
  { value: '四川省', label: '四川省' },
  { value: '贵州省', label: '贵州省' },
  { value: '云南省', label: '云南省' },
  { value: '西藏自治区', label: '西藏自治区' },
  { value: '陕西省', label: '陕西省' },
  { value: '甘肃省', label: '甘肃省' },
  { value: '青海省', label: '青海省' },
  { value: '宁夏回族自治区', label: '宁夏回族自治区' },
  { value: '新疆维吾尔自治区', label: '新疆维吾尔自治区' },
  { value: '台湾省', label: '台湾省' },
  { value: '香港特别行政区', label: '香港特别行政区' },
  { value: '澳门特别行政区', label: '澳门特别行政区' }
]

const cascaderProps = {
  multiple: true,
  emitPath: false
}

interface RuleItem extends CreateFreightFreeRuleItem {
  id?: string
}

const props = withDefaults(defineProps<{
  modelValue: RuleItem[]
  title?: string
}>(), {
  title: '包邮条件设置'
})

const emit = defineEmits<{
  'update:modelValue': [value: RuleItem[]]
}>()

const rules = ref<RuleItem[]>([])

// Watch for external changes
watch(() => props.modelValue, (newVal) => {
  if (newVal && JSON.stringify(newVal) !== JSON.stringify(rules.value)) {
    rules.value = newVal.map(r => ({ ...r }))
  }
}, { immediate: true, deep: true })

function handleAddRule() {
  const newRule: RuleItem = {
    regions: [],
    free_type: 'amount',
    free_value: 99
  }
  rules.value.push(newRule)
  emitChange()
}

function handleRemoveRule(index: number) {
  rules.value.splice(index, 1)
  emitChange()
}

function handleRuleChange(_index: number) {
  emitChange()
}

function emitChange() {
  emit('update:modelValue', rules.value.map(r => ({
    regions: r.regions,
    free_type: r.free_type,
    free_value: r.free_value
  })))
}
</script>

<style scoped>
.free-rule-editor {
  border: 1px solid #ebeef5;
  border-radius: 4px;
  padding: 16px;
  background: #fafafa;
}

.rule-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.rule-title {
  font-weight: 500;
  color: #303133;
}

.rule-table {
  background: #fff;
}

.unit-text {
  margin-left: 8px;
  color: #606266;
  font-size: 13px;
}

.empty-desc {
  color: #909399;
  font-size: 13px;
}

:deep(.el-empty) {
  padding: 20px 0;
}
</style>
