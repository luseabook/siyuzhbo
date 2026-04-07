<template>
  <div class="tab-nav-props">
    <!-- 选项卡管理 -->
    <el-divider content-position="left">选项卡配置</el-divider>
    
    <el-form label-position="top" size="small">
      <el-form-item label="选项卡样式">
        <el-radio-group v-model="localProps.tabStyle" @change="emitUpdate">
          <el-radio-button value="line">下划线</el-radio-button>
          <el-radio-button value="card">卡片</el-radio-button>
          <el-radio-button value="pill">胶囊</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="选中颜色">
        <el-color-picker v-model="localProps.activeColor" @change="emitUpdate" show-alpha />
      </el-form-item>

      <el-form-item label="未选中颜色">
        <el-color-picker v-model="localProps.inactiveColor" @change="emitUpdate" />
      </el-form-item>

      <el-divider content-position="left">标签列表</el-divider>
      
      <div class="tab-list">
        <div v-for="(tab, index) in localProps.tabs" :key="index" class="tab-item-edit">
          <el-input v-model="tab.title" placeholder="标签名称" @input="emitUpdate" style="width: 80px" />
          <el-select v-model="tab.source" placeholder="数据源" @change="emitUpdate" style="width: 90px">
            <el-option label="热销" value="hot" />
            <el-option label="新品" value="new" />
            <el-option label="推荐" value="recommend" />
            <el-option label="分类" value="category" />
            <el-option label="手动" value="manual" />
          </el-select>
          <el-input-number v-model="tab.limit" :min="1" :max="20" @change="emitUpdate" style="width: 70px" />
          <el-button :icon="Delete" circle size="small" @click="removeTab(index)" :disabled="localProps.tabs.length <= 1" />
        </div>
      </div>
      <el-button type="primary" plain size="small" @click="addTab" :disabled="localProps.tabs.length >= 8">
        + 添加标签
      </el-button>

      <el-divider content-position="left">商品展示</el-divider>

      <el-form-item label="商品布局">
        <el-radio-group v-model="localProps.productLayout" @change="emitUpdate">
          <el-radio-button value="two">两列</el-radio-button>
          <el-radio-button value="three">三列</el-radio-button>
          <el-radio-button value="list">列表</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="显示价格">
        <el-switch v-model="localProps.showPrice" @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="显示购物车">
        <el-switch v-model="localProps.showCart" @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="价格颜色">
        <el-color-picker v-model="localProps.priceColor" @change="emitUpdate" />
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Delete } from '@element-plus/icons-vue'
import type { TabNavProps } from '../components/types'

const props = defineProps<{ modelValue: TabNavProps }>()
const emit = defineEmits<{
  (e: 'update:modelValue', value: TabNavProps): void
}>()

const localProps = ref<TabNavProps>({ ...props.modelValue })

watch(() => props.modelValue, (val) => {
  localProps.value = { ...val }
}, { deep: true })

function emitUpdate() {
  emit('update:modelValue', { ...localProps.value })
}

function addTab() {
  localProps.value.tabs.push({ title: '新标签', source: 'hot', limit: 6 })
  emitUpdate()
}

function removeTab(index: number) {
  localProps.value.tabs.splice(index, 1)
  emitUpdate()
}
</script>

<style scoped lang="scss">
.tab-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 12px;
}
.tab-item-edit {
  display: flex;
  align-items: center;
  gap: 6px;
}
</style>
