<template>
  <el-dialog
    v-model="visible"
    title="选择页面模版"
    width="860px"
    :close-on-click-modal="false"
    class="template-dialog"
    append-to-body
  >
    <div class="template-picker">
      <!-- 行业分类筛选 -->
      <div class="industry-filter">
        <div
          v-for="cat in industryCategories"
          :key="cat.name"
          class="filter-item"
          :class="{ active: selectedIndustry === cat.name }"
          @click="selectedIndustry = cat.name"
        >
          <span class="filter-emoji">{{ cat.icon }}</span>
          <span class="filter-label">{{ cat.label }}</span>
        </div>
      </div>

      <!-- 模版网格 -->
      <div class="template-grid">
        <div
          v-for="tpl in filteredTemplates"
          :key="tpl.id"
          class="template-card"
          :class="{ selected: selectedId === tpl.id }"
          @click="selectedId = tpl.id"
        >
          <!-- 封面 -->
          <div class="card-cover" :style="{ background: `linear-gradient(135deg, ${tpl.coverGradient[0]}, ${tpl.coverGradient[1]})` }">
            <span class="cover-emoji">{{ tpl.coverEmoji }}</span>
            <div class="cover-badges">
              <span v-for="tag in tpl.tags" :key="tag" class="cover-badge">{{ tag }}</span>
            </div>
            <div v-if="selectedId === tpl.id" class="cover-check">
              <svg viewBox="0 0 24 24" width="28" height="28"><circle cx="12" cy="12" r="11" fill="#fff"/><path fill="#4caf50" d="M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z"/></svg>
            </div>
          </div>
          <!-- 信息 -->
          <div class="card-info">
            <div class="card-name">{{ tpl.name }}</div>
            <div class="card-desc">{{ tpl.description }}</div>
            <div class="card-meta">
              <span class="meta-item">{{ tpl.components.length }} 个组件</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 空状态 -->
      <el-empty v-if="filteredTemplates.length === 0" description="暂无此分类的模版" />
    </div>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleCancel">取消</el-button>
        <el-button type="primary" :disabled="!selectedId" @click="handleApply">
          应用模版
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { presetTemplates, industryCategories, applyTemplate } from './components/templates'
import type { DiyTemplate } from './components/templates'
import type { DiyComponent, PageConfig } from '@/api/diy'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'apply', data: { pageConfig: PageConfig; components: DiyComponent[] }): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v)
})

const selectedIndustry = ref('all')
const selectedId = ref('')

const filteredTemplates = computed<DiyTemplate[]>(() => {
  if (selectedIndustry.value === 'all') return presetTemplates
  return presetTemplates.filter((t: DiyTemplate) => t.industry === selectedIndustry.value)
})

watch(() => props.modelValue, (val) => {
  if (val) {
    selectedId.value = ''
    selectedIndustry.value = 'all'
  }
})

function handleCancel() {
  visible.value = false
}

function handleApply() {
  const tpl = presetTemplates.find((t: DiyTemplate) => t.id === selectedId.value)
  if (!tpl) return
  const data = applyTemplate(tpl)
  emit('apply', data)
  visible.value = false
}
</script>

<style scoped lang="scss">
.template-picker {
  max-height: 520px;
  overflow-y: auto;
}

.industry-filter {
  display: flex;
  gap: 6px;
  padding: 0 0 16px;
  flex-wrap: wrap;
  border-bottom: 1px solid #f0f0f0;
  margin-bottom: 16px;
}
.filter-item {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 6px 14px;
  border-radius: 20px;
  cursor: pointer;
  font-size: 13px;
  color: #666;
  background: #f5f5f5;
  transition: all 0.2s;
  &:hover { background: #e8e8e8; }
  &.active { background: #1890ff; color: #fff; font-weight: 500; }
  .filter-emoji { font-size: 15px; }
}

.template-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}

.template-card {
  border: 2px solid transparent;
  border-radius: 12px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.2s;
  background: #fff;
  box-shadow: 0 2px 8px rgba(0,0,0,0.06);
  &:hover { box-shadow: 0 4px 16px rgba(0,0,0,0.12); transform: translateY(-2px); }
  &.selected { border-color: #1890ff; box-shadow: 0 4px 16px rgba(24,144,255,0.25); }
}

.card-cover {
  height: 100px;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  .cover-emoji { font-size: 36px; filter: drop-shadow(0 2px 4px rgba(0,0,0,0.2)); }
  .cover-badges {
    position: absolute;
    top: 8px;
    right: 8px;
    display: flex;
    gap: 4px;
  }
  .cover-badge {
    font-size: 10px;
    padding: 2px 8px;
    border-radius: 10px;
    background: rgba(255,255,255,0.3);
    color: #fff;
    backdrop-filter: blur(4px);
  }
  .cover-check {
    position: absolute;
    bottom: 8px;
    right: 8px;
  }
}

.card-info {
  padding: 10px 12px;
  .card-name { font-size: 14px; font-weight: 600; color: #333; margin-bottom: 4px; }
  .card-desc {
    font-size: 11px; color: #999; line-height: 1.5;
    display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical;
    overflow: hidden; min-height: 34px;
  }
  .card-meta {
    display: flex; gap: 8px; margin-top: 6px;
    .meta-item { font-size: 11px; color: #bbb; }
  }
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
