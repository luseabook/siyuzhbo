<template>
  <div class="region-rule-editor">
    <div class="rule-header">
      <span class="rule-title">{{ title }}</span>
      <el-button type="primary" link @click="handleAddRule">
        <el-icon><Plus /></el-icon>
        添加规则
      </el-button>
    </div>

    <el-table :data="rules" border class="rule-table" v-if="rules.length > 0">
      <el-table-column label="配送区域" min-width="200">
        <template #default="{ row, $index }">
          <el-cascader
            v-model="row.regions"
            :options="regionOptions"
            :props="cascaderProps"
            placeholder="选择配送区域"
            clearable
            filterable
            collapse-tags
            collapse-tags-tooltip
            style="width: 100%"
            @change="handleRuleChange($index)"
          />
        </template>
      </el-table-column>
      <el-table-column :label="chargeType === 'piece' ? '首件(件)' : '首重(kg)'" width="120">
        <template #default="{ row, $index }">
          <el-input-number
            v-model="row.first_unit"
            :min="0.01"
            :precision="chargeType === 'weight' ? 2 : 0"
            :step="chargeType === 'weight' ? 0.5 : 1"
            size="small"
            controls-position="right"
            @change="handleRuleChange($index)"
          />
        </template>
      </el-table-column>
      <el-table-column label="首费(元)" width="120">
        <template #default="{ row, $index }">
          <el-input-number
            v-model="row.first_price"
            :min="0"
            :precision="2"
            :step="1"
            size="small"
            controls-position="right"
            @change="handleRuleChange($index)"
          />
        </template>
      </el-table-column>
      <el-table-column :label="chargeType === 'piece' ? '续件(件)' : '续重(kg)'" width="120">
        <template #default="{ row, $index }">
          <el-input-number
            v-model="row.continue_unit"
            :min="0.01"
            :precision="chargeType === 'weight' ? 2 : 0"
            :step="chargeType === 'weight' ? 0.5 : 1"
            size="small"
            controls-position="right"
            @change="handleRuleChange($index)"
          />
        </template>
      </el-table-column>
      <el-table-column label="续费(元)" width="120">
        <template #default="{ row, $index }">
          <el-input-number
            v-model="row.continue_price"
            :min="0"
            :precision="2"
            :step="1"
            size="small"
            controls-position="right"
            @change="handleRuleChange($index)"
          />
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

    <el-empty v-else description="暂无配送规则，请添加" :image-size="60" />
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Plus, Delete } from '@element-plus/icons-vue'
import type { CreateFreightRegionItem } from '@/api/freight'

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

interface RuleItem extends CreateFreightRegionItem {
  id?: string
}

const props = withDefaults(defineProps<{
  modelValue: RuleItem[]
  chargeType: 'piece' | 'weight'
  title?: string
}>(), {
  title: '配送区域规则'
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
    first_unit: props.chargeType === 'piece' ? 1 : 1,
    first_price: 0,
    continue_unit: props.chargeType === 'piece' ? 1 : 1,
    continue_price: 0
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
    first_unit: r.first_unit,
    first_price: r.first_price,
    continue_unit: r.continue_unit,
    continue_price: r.continue_price
  })))
}
</script>

<style scoped>
.region-rule-editor {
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

:deep(.el-empty) {
  padding: 20px 0;
}
</style>
