<template>
  <div class="diy-editor" @keydown="handleKeydown" tabindex="0" ref="editorRef">
    <!-- 顶部工具栏 -->
    <div class="editor-toolbar">
      <div class="toolbar-left">
        <el-button @click="handleBack" :icon="ArrowLeft">返回</el-button>
        <el-divider direction="vertical" />
        <span class="page-name">{{ pageConfig.title || '页面装修' }}</span>
        <el-tag v-if="isPublished" type="success" size="small" class="publish-tag">已发布</el-tag>
        <el-tag v-else type="warning" size="small" class="publish-tag">草稿</el-tag>
      </div>
      <div class="toolbar-center">
        <el-button-group>
          <el-tooltip content="撤销 (Ctrl+Z)" placement="bottom">
            <el-button 
              :icon="RefreshLeft" 
              :disabled="!canUndo"
              @click="handleUndo"
            />
          </el-tooltip>
          <el-tooltip content="重做 (Ctrl+Y)" placement="bottom">
            <el-button 
              :icon="RefreshRight" 
              :disabled="!canRedo"
              @click="handleRedo"
            />
          </el-tooltip>
        </el-button-group>
      </div>
      <div class="toolbar-right">
        <el-dropdown @command="handleTemplateCommand" trigger="click">
          <el-button :icon="Files">
            模板 <el-icon class="el-icon--right"><ArrowDown /></el-icon>
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="library">
                <el-icon><Collection /></el-icon>
                模板库
              </el-dropdown-item>
              <el-dropdown-item command="save" divided>
                <el-icon><DocumentAdd /></el-icon>
                另存为模板
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <el-button @click="handlePreview" :icon="View">预览</el-button>
        <el-button @click="handleSave" :loading="saving" :icon="DocumentChecked">保存</el-button>
        <el-button type="primary" @click="handlePublish" :loading="publishing" :icon="Upload">发布</el-button>
      </div>
    </div>

    <!-- 主编辑区域 -->
    <div class="editor-main">
      <!-- 左侧组件库 -->
      <ComponentPanel 
        :components="components"
        @add="handleAddComponent"
      />

      <!-- 中间预览区 -->
      <PhonePreview
        v-model="components"
        v-model:selectedIndex="selectedIndex"
        :pageConfig="pageConfig"
        :footerConfig="footerConfig"
        @add="handleAddComponent"
        @change="handleChange"
      />

      <!-- 右侧属性面板 -->
      <PropertyPanel
        :component="selectedComponent"
        :pageConfig="pageConfig"
        :footerConfig="footerConfig"
        @update:pageConfig="handlePageConfigUpdate"
        @update:footerConfig="handleFooterConfigUpdate"
        @update:component="handleComponentUpdate"
      />
    </div>

    <!-- 模板库弹窗 -->
    <TemplateLibrary
      v-model="templateLibraryVisible"
      @apply="handleApplyTemplate"
    />

    <!-- 另存为模板弹窗 -->
    <SaveAsTemplateDialog
      v-model="saveAsTemplateVisible"
      :pageId="pageId"
      @save="handleSaveAsTemplate"
    />

    <!-- 预览弹窗 -->
    <PreviewDialog
      v-model="previewDialogVisible"
      :pageId="pageId"
      :pageTitle="pageConfig.title"
      :pageConfig="pageConfig"
      :footerConfig="footerConfig"
      :components="components"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, RefreshLeft, RefreshRight, ArrowDown, Files, Collection, DocumentAdd, View, DocumentChecked, Upload } from '@element-plus/icons-vue'
import ComponentPanel from './ComponentPanel.vue'
import PhonePreview from './PhonePreview.vue'
import PropertyPanel from './PropertyPanel.vue'
import TemplateLibrary from './TemplateLibrary.vue'
import SaveAsTemplateDialog from './SaveAsTemplateDialog.vue'
import PreviewDialog from './PreviewDialog.vue'
import { HistoryManager, type HistoryState } from './HistoryManager'
import type { DIYComponent, PageSettings, FooterConfig, ComponentConfig, DiyPageConfig } from './components/types'
import { defaultPageSettings, defaultFooterConfig, createComponent } from './components/defaults'
import { serializeConfig, deserializeConfig } from './serialization'
import type { PageConfig as ApiPageConfig, DiyComponent as ApiDiyComponent } from '@/api/diy'

// Template type from TemplateLibrary
interface DiyTemplate {
  id: string
  name: string
  category: string
  thumbnail: string
  config: DiyPageConfig | null
  is_system: boolean
  created_at: string
  updated_at: string
}

// Props
const props = defineProps<{
  /** 初始配置 */
  initialConfig?: DiyPageConfig
  /** 页面ID */
  pageId?: string
  /** 是否已发布 */
  isPublished?: boolean
}>()

// Emits
const emit = defineEmits<{
  (e: 'save', config: DiyPageConfig): Promise<boolean> | void
  (e: 'publish', config: DiyPageConfig): Promise<boolean> | void
  (e: 'preview', config: DiyPageConfig): void
  (e: 'back'): void
  (e: 'update:isPublished', value: boolean): void
}>()

// Refs
const editorRef = ref<HTMLElement | null>(null)

// State
const components = ref<DIYComponent[]>([])
const pageConfig = ref<PageSettings>({ ...defaultPageSettings })
const footerConfig = ref<FooterConfig>({ ...defaultFooterConfig })
const selectedIndex = ref(-1)
const saving = ref(false)
const publishing = ref(false)

// Template dialogs state
const templateLibraryVisible = ref(false)
const saveAsTemplateVisible = ref(false)
const previewDialogVisible = ref(false)

// Published state (internal tracking)
const internalIsPublished = ref(false)

// Computed for isPublished
const isPublished = computed({
  get: () => props.isPublished ?? internalIsPublished.value,
  set: (val) => {
    internalIsPublished.value = val
    emit('update:isPublished', val)
  }
})

// History Manager
const historyManager = new HistoryManager(50)

// Computed
const selectedComponent = computed(() => {
  if (selectedIndex.value >= 0 && selectedIndex.value < components.value.length) {
    return components.value[selectedIndex.value]
  }
  return null
})

const canUndo = computed(() => historyManager.canUndo())
const canRedo = computed(() => historyManager.canRedo())

// 获取当前状态
function getCurrentState(): HistoryState {
  return {
    components: JSON.parse(JSON.stringify(components.value)),
    pageSettings: JSON.parse(JSON.stringify(pageConfig.value)),
    timestamp: Date.now()
  }
}

// 记录历史
function recordHistory() {
  historyManager.push(getCurrentState())
}

// 应用状态
function applyState(state: HistoryState) {
  components.value = JSON.parse(JSON.stringify(state.components))
  pageConfig.value = JSON.parse(JSON.stringify(state.pageSettings))
}

// 撤销
function handleUndo() {
  const state = historyManager.undo()
  if (state) {
    applyState(state)
    ElMessage.info('已撤销')
  }
}

// 重做
function handleRedo() {
  const state = historyManager.redo()
  if (state) {
    applyState(state)
    ElMessage.info('已重做')
  }
}

// 键盘快捷键处理
function handleKeydown(event: KeyboardEvent) {
  // Ctrl+Z 撤销
  if (event.ctrlKey && event.key === 'z' && !event.shiftKey) {
    event.preventDefault()
    handleUndo()
  }
  // Ctrl+Y 或 Ctrl+Shift+Z 重做
  if ((event.ctrlKey && event.key === 'y') || (event.ctrlKey && event.shiftKey && event.key === 'z')) {
    event.preventDefault()
    handleRedo()
  }
  // Delete 删除选中组件
  if (event.key === 'Delete' && selectedIndex.value >= 0) {
    event.preventDefault()
    handleDeleteComponent(selectedIndex.value)
  }
}

// 添加组件
function handleAddComponent(config: ComponentConfig) {
  const newComponent = createComponent(config.type)
  components.value.push(newComponent)
  selectedIndex.value = components.value.length - 1
  recordHistory()
}

// 组件变更（拖拽排序等）
function handleChange() {
  recordHistory()
}

// 更新页面配置
function handlePageConfigUpdate(config: PageSettings | ApiPageConfig) {
  pageConfig.value = { ...pageConfig.value, ...config }
  recordHistory()
}

// 更新底部导航配置
function handleFooterConfigUpdate(config: FooterConfig) {
  footerConfig.value = config
  recordHistory()
}

// 更新组件
function handleComponentUpdate(component: DIYComponent | ApiDiyComponent) {
  if (selectedIndex.value >= 0 && selectedIndex.value < components.value.length) {
    components.value[selectedIndex.value] = component as DIYComponent
    recordHistory()
  }
}

// 删除组件
async function handleDeleteComponent(index: number) {
  try {
    await ElMessageBox.confirm('确定要删除该组件吗？', '删除确认', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    components.value.splice(index, 1)
    if (selectedIndex.value >= components.value.length) {
      selectedIndex.value = Math.max(0, components.value.length - 1)
    }
    recordHistory()
  } catch {
    // 用户取消
  }
}

// 获取当前配置
function getConfig(): DiyPageConfig {
  return {
    page: { ...pageConfig.value },
    components: JSON.parse(JSON.stringify(components.value)),
    footer: { ...footerConfig.value }
  }
}

// 返回
function handleBack() {
  emit('back')
}

// 预览
function handlePreview() {
  previewDialogVisible.value = true
  emit('preview', getConfig())
}

// 保存 - 仅保存不发布
async function handleSave(): Promise<boolean> {
  saving.value = true
  try {
    const config = getConfig()
    const result = emit('save', config)
    
    // If the emit returns a promise, wait for it
    if (result instanceof Promise) {
      const success = await result
      if (success) {
        ElMessage.success('保存成功')
        return true
      } else {
        ElMessage.error('保存失败')
        return false
      }
    }
    
    ElMessage.success('保存成功')
    return true
  } catch (error) {
    console.error('Save failed:', error)
    ElMessage.error('保存失败')
    return false
  } finally {
    saving.value = false
  }
}

// 发布 - 保存并发布
async function handlePublish() {
  // 先确认发布
  try {
    await ElMessageBox.confirm(
      '发布后，此页面配置将应用到小程序端。确定要发布吗？',
      '确认发布',
      {
        confirmButtonText: '确定发布',
        cancelButtonText: '取消',
        type: 'info'
      }
    )
  } catch {
    return // 用户取消
  }

  publishing.value = true
  try {
    const config = getConfig()
    const result = emit('publish', config)
    
    // If the emit returns a promise, wait for it
    if (result instanceof Promise) {
      const success = await result
      if (success) {
        isPublished.value = true
        ElMessage.success('发布成功，配置已应用到小程序端')
        return
      } else {
        ElMessage.error('发布失败')
        return
      }
    }
    
    isPublished.value = true
    ElMessage.success('发布成功，配置已应用到小程序端')
  } catch (error) {
    console.error('Publish failed:', error)
    ElMessage.error('发布失败')
  } finally {
    publishing.value = false
  }
}

// 模板下拉菜单命令处理
function handleTemplateCommand(command: string) {
  if (command === 'library') {
    templateLibraryVisible.value = true
  } else if (command === 'save') {
    saveAsTemplateVisible.value = true
  }
}

// 应用模板
function handleApplyTemplate(template: DiyTemplate) {
  if (template.config) {
    const config = deserializeConfig(JSON.stringify(template.config))
    if (config) {
      components.value = config.components || []
      pageConfig.value = config.page || { ...defaultPageSettings }
      footerConfig.value = config.footer || { ...defaultFooterConfig }
      selectedIndex.value = -1
      historyManager.clear()
      recordHistory()
    }
  }
}

// 另存为模板
async function handleSaveAsTemplate(data: { name: string; category: string; thumbnail: string }) {
  try {
    // Import API dynamically to avoid circular dependencies
    const { savePageAsTemplate } = await import('@/api/diy')
    
    if (props.pageId) {
      // If we have a page ID, save via API
      await savePageAsTemplate(props.pageId, {
        name: data.name,
        category: data.category,
        thumbnail: data.thumbnail
      })
    } else {
      // If no page ID, create template directly with current config
      const { createTemplate } = await import('@/api/diy')
      await createTemplate({
        name: data.name,
        category: data.category,
        thumbnail: data.thumbnail,
        config: getConfig() as any
      })
    }
    
    ElMessage.success('模板保存成功')
  } catch (error) {
    console.error('Failed to save template:', error)
    ElMessage.error('模板保存失败')
  }
}

// 初始化
function initialize() {
  if (props.initialConfig) {
    const config = deserializeConfig(JSON.stringify(props.initialConfig))
    if (config) {
      components.value = config.components || []
      pageConfig.value = config.page || { ...defaultPageSettings }
      footerConfig.value = config.footer || { ...defaultFooterConfig }
    }
  }
  // 记录初始状态
  recordHistory()
}

// 聚焦编辑器以接收键盘事件
onMounted(() => {
  initialize()
  nextTick(() => {
    editorRef.value?.focus()
  })
})

// 暴露方法供外部调用
defineExpose({
  getConfig,
  serializeConfig: () => serializeConfig(getConfig()),
  loadConfig: (config: DiyPageConfig) => {
    const parsed = deserializeConfig(JSON.stringify(config))
    if (parsed) {
      components.value = parsed.components || []
      pageConfig.value = parsed.page || { ...defaultPageSettings }
      footerConfig.value = parsed.footer || { ...defaultFooterConfig }
      historyManager.clear()
      recordHistory()
    }
  }
})
</script>

<style scoped lang="scss">
.diy-editor {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: #f0f2f5;
  outline: none;
}

.editor-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  background: #fff;
  border-bottom: 1px solid #e8e8e8;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  z-index: 100;
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 12px;

  .page-name {
    font-size: 16px;
    font-weight: 600;
    color: #333;
  }

  .publish-tag {
    margin-left: 4px;
  }
}

.toolbar-center {
  display: flex;
  align-items: center;
  gap: 8px;
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.editor-main {
  flex: 1;
  display: flex;
  overflow: hidden;
}
</style>
