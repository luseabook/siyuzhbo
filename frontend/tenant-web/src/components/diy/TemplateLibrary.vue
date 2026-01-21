<template>
  <el-dialog
    v-model="visible"
    title="模板库"
    width="900px"
    :close-on-click-modal="false"
    class="template-library-dialog"
    @close="handleClose"
  >
    <!-- 分类筛选 -->
    <div class="template-filter">
      <el-radio-group v-model="selectedCategory" @change="handleCategoryChange">
        <el-radio-button value="">全部</el-radio-button>
        <el-radio-button 
          v-for="cat in categories" 
          :key="cat.value" 
          :value="cat.value"
        >
          {{ cat.label }}
        </el-radio-button>
      </el-radio-group>
    </div>

    <!-- 模板列表 -->
    <div class="template-list" v-loading="loading">
      <div v-if="templates.length === 0 && !loading" class="empty-state">
        <el-empty description="暂无模板" />
      </div>
      
      <div v-else class="template-grid">
        <div 
          v-for="template in templates" 
          :key="template.id"
          class="template-card"
          :class="{ selected: selectedTemplate?.id === template.id }"
          @click="handleSelectTemplate(template)"
        >
          <!-- 模板缩略图 -->
          <div class="template-thumbnail">
            <img 
              v-if="template.thumbnail" 
              :src="template.thumbnail" 
              :alt="template.name"
            />
            <div v-else class="thumbnail-placeholder">
              <el-icon :size="40"><Picture /></el-icon>
            </div>
            
            <!-- 系统模板标签 -->
            <div v-if="template.is_system" class="system-badge">
              官方
            </div>
            
            <!-- 预览按钮 -->
            <div class="preview-overlay" @click.stop="handlePreviewTemplate(template)">
              <el-icon :size="24"><View /></el-icon>
              <span>预览</span>
            </div>
          </div>
          
          <!-- 模板信息 -->
          <div class="template-info">
            <div class="template-name">{{ template.name }}</div>
            <div class="template-category">{{ getCategoryLabel(template.category) }}</div>
          </div>
          
          <!-- 选中标记 -->
          <div v-if="selectedTemplate?.id === template.id" class="selected-mark">
            <el-icon><Check /></el-icon>
          </div>
        </div>
      </div>
    </div>

    <!-- 分页 -->
    <div class="template-pagination" v-if="total > perPage">
      <el-pagination
        v-model:current-page="currentPage"
        :page-size="perPage"
        :total="total"
        layout="prev, pager, next"
        @current-change="handlePageChange"
      />
    </div>

    <!-- 底部操作 -->
    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">取消</el-button>
        <el-button 
          type="primary" 
          :disabled="!selectedTemplate"
          @click="handleApplyTemplate"
        >
          应用模板
        </el-button>
      </div>
    </template>

    <!-- 模板预览弹窗 -->
    <el-dialog
      v-model="previewVisible"
      title="模板预览"
      width="400px"
      append-to-body
      class="template-preview-dialog"
    >
      <div class="preview-container" v-if="previewTemplate">
        <div class="preview-phone">
          <div class="phone-header">
            <div class="status-bar">
              <span class="time">9:41</span>
              <div class="status-icons">
                <span>📶</span>
                <span>🔋</span>
              </div>
            </div>
            <div class="nav-bar">
              {{ previewTemplate.config?.page?.title || previewTemplate.name }}
            </div>
          </div>
          <div class="phone-content">
            <div 
              class="preview-page"
              :style="{
                backgroundColor: previewTemplate.config?.page?.backgroundColor || '#f5f5f5',
                backgroundImage: previewTemplate.config?.page?.backgroundImage 
                  ? `url(${previewTemplate.config.page.backgroundImage})` 
                  : 'none'
              }"
            >
              <div 
                v-for="(comp, index) in previewTemplate.config?.components || []" 
                :key="index"
                class="preview-component"
              >
                <div class="component-placeholder">
                  {{ comp.name || comp.type }}
                </div>
              </div>
              <div v-if="!previewTemplate.config?.components?.length" class="empty-preview">
                空白模板
              </div>
            </div>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button @click="previewVisible = false">关闭</el-button>
        <el-button type="primary" @click="handleApplyPreviewTemplate">
          应用此模板
        </el-button>
      </template>
    </el-dialog>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Picture, View, Check } from '@element-plus/icons-vue'
import type { DiyPageConfig } from './components/types'

// ============ Types ============

export interface DiyTemplate {
  id: string
  name: string
  category: string
  thumbnail: string
  config: DiyPageConfig | null
  is_system: boolean
  created_at: string
  updated_at: string
}

interface TemplateListResponse {
  total: number
  page: number
  per_page: number
  data: DiyTemplate[]
}

// ============ Props & Emits ============

const props = defineProps<{
  modelValue: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'apply', template: DiyTemplate): void
}>()

// ============ State ============

const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

const loading = ref(false)
const templates = ref<DiyTemplate[]>([])
const selectedTemplate = ref<DiyTemplate | null>(null)
const selectedCategory = ref('')
const currentPage = ref(1)
const perPage = ref(12)
const total = ref(0)

const previewVisible = ref(false)
const previewTemplate = ref<DiyTemplate | null>(null)

// 模板分类
const categories = [
  { value: 'retail', label: '零售' },
  { value: 'food', label: '餐饮' },
  { value: 'beauty', label: '美妆' },
  { value: 'fashion', label: '服饰' },
  { value: 'digital', label: '数码' },
  { value: 'home', label: '家居' }
]

// ============ Methods ============

function getCategoryLabel(category: string): string {
  const cat = categories.find(c => c.value === category)
  return cat?.label || category || '未分类'
}

async function loadTemplates() {
  loading.value = true
  try {
    const params: Record<string, string | number> = {
      page: currentPage.value,
      per_page: perPage.value
    }
    if (selectedCategory.value) {
      params.category = selectedCategory.value
    }
    
    // Import request dynamically to avoid circular dependencies
    const { default: request } = await import('@/api/request')
    const response = await request.get<TemplateListResponse>('/operator/diy/templates', { params })
    
    if (response && response.data) {
      templates.value = response.data
      total.value = response.total
    } else {
      templates.value = []
      total.value = 0
    }
  } catch (error) {
    console.error('Failed to load templates:', error)
    templates.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function handleCategoryChange() {
  currentPage.value = 1
  loadTemplates()
}

function handlePageChange(page: number) {
  currentPage.value = page
  loadTemplates()
}

function handleSelectTemplate(template: DiyTemplate) {
  if (selectedTemplate.value?.id === template.id) {
    selectedTemplate.value = null
  } else {
    selectedTemplate.value = template
  }
}

function handlePreviewTemplate(template: DiyTemplate) {
  previewTemplate.value = template
  previewVisible.value = true
}

async function handleApplyTemplate() {
  if (!selectedTemplate.value) return
  
  try {
    await ElMessageBox.confirm(
      '应用模板将替换当前页面的所有内容，确定要继续吗？',
      '应用模板确认',
      {
        confirmButtonText: '确定应用',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    emit('apply', selectedTemplate.value)
    handleClose()
    ElMessage.success('模板应用成功')
  } catch {
    // User cancelled
  }
}

async function handleApplyPreviewTemplate() {
  if (!previewTemplate.value) return
  
  try {
    await ElMessageBox.confirm(
      '应用模板将替换当前页面的所有内容，确定要继续吗？',
      '应用模板确认',
      {
        confirmButtonText: '确定应用',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    emit('apply', previewTemplate.value)
    previewVisible.value = false
    handleClose()
    ElMessage.success('模板应用成功')
  } catch {
    // User cancelled
  }
}

function handleClose() {
  visible.value = false
  selectedTemplate.value = null
}

// ============ Watchers ============

watch(visible, (newVal) => {
  if (newVal) {
    selectedTemplate.value = null
    currentPage.value = 1
    selectedCategory.value = ''
    loadTemplates()
  }
})
</script>

<style scoped lang="scss">
.template-library-dialog {
  :deep(.el-dialog__body) {
    padding: 16px 20px;
  }
}

.template-filter {
  margin-bottom: 16px;
  padding-bottom: 16px;
  border-bottom: 1px solid #eee;
}

.template-list {
  min-height: 400px;
}

.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 300px;
}

.template-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.template-card {
  position: relative;
  border: 2px solid #eee;
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.3s;
  background: #fff;
  
  &:hover {
    border-color: #409eff;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    
    .preview-overlay {
      opacity: 1;
    }
  }
  
  &.selected {
    border-color: #409eff;
    
    .selected-mark {
      display: flex;
    }
  }
}

.template-thumbnail {
  position: relative;
  height: 160px;
  background: #f5f5f5;
  overflow: hidden;
  
  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}

.thumbnail-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #ccc;
}

.system-badge {
  position: absolute;
  top: 8px;
  left: 8px;
  padding: 2px 8px;
  background: linear-gradient(135deg, #ff6b6b, #ee5a5a);
  color: #fff;
  font-size: 12px;
  border-radius: 4px;
}

.preview-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.5);
  color: #fff;
  opacity: 0;
  transition: opacity 0.3s;
  gap: 4px;
  
  span {
    font-size: 12px;
  }
}

.template-info {
  padding: 12px;
}

.template-name {
  font-size: 14px;
  font-weight: 500;
  color: #333;
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.template-category {
  font-size: 12px;
  color: #999;
}

.selected-mark {
  display: none;
  position: absolute;
  top: 8px;
  right: 8px;
  width: 24px;
  height: 24px;
  background: #409eff;
  border-radius: 50%;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.template-pagination {
  display: flex;
  justify-content: center;
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid #eee;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

// Preview Dialog Styles
.template-preview-dialog {
  :deep(.el-dialog__body) {
    padding: 16px;
    display: flex;
    justify-content: center;
  }
}

.preview-container {
  display: flex;
  justify-content: center;
}

.preview-phone {
  width: 320px;
  height: 568px;
  background: #fff;
  border-radius: 32px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.15);
  overflow: hidden;
  border: 8px solid #333;
}

.phone-header {
  background: #fff;
}

.status-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 16px;
  font-size: 12px;
  
  .time {
    font-weight: 600;
  }
  
  .status-icons {
    display: flex;
    gap: 4px;
    font-size: 10px;
  }
}

.nav-bar {
  padding: 12px 16px;
  text-align: center;
  font-size: 16px;
  font-weight: 500;
  border-bottom: 1px solid #eee;
}

.phone-content {
  height: calc(100% - 80px);
  overflow-y: auto;
}

.preview-page {
  min-height: 100%;
  padding: 8px;
}

.preview-component {
  margin-bottom: 8px;
}

.component-placeholder {
  padding: 16px;
  background: rgba(255, 255, 255, 0.8);
  border: 1px dashed #ddd;
  border-radius: 4px;
  text-align: center;
  color: #666;
  font-size: 12px;
}

.empty-preview {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 200px;
  color: #999;
  font-size: 14px;
}
</style>
</template>

Now let me also add the template API functions to the diy.ts API file:

<function_calls>
<invoke name="strReplace">
<parameter name="path">frontend/tenant-web/src/api/diy.ts