<template>
  <div class="diy-editor">
    <div class="editor-header">
      <div class="header-left">
        <el-button @click="goBack"><el-icon><ArrowLeft /></el-icon> 返回</el-button>
        <el-input
          v-model="pageName"
          class="page-name-input"
          placeholder="请输入页面名称"
          maxlength="50"
        />
        <el-tag v-if="isPublished" type="success" size="small">已发布</el-tag>
        <el-tag v-else type="warning" size="small">草稿</el-tag>
        <el-divider direction="vertical" />
        <el-tooltip content="撤销 (Ctrl+Z)" placement="bottom" :show-after="500">
          <el-button :icon="RefreshLeft" :disabled="!canUndo" @click="undo" circle size="small" />
        </el-tooltip>
        <el-tooltip content="重做 (Ctrl+Shift+Z)" placement="bottom" :show-after="500">
          <el-button :icon="RefreshRight" :disabled="!canRedo" @click="redo" circle size="small" />
        </el-tooltip>
      </div>
      <div class="header-right">
        <el-button @click="templatePickerVisible = true" type="success" plain>
          <el-icon><Files /></el-icon> 模版
        </el-button>
        <el-button @click="handleReset" :icon="RefreshLeft">重置</el-button>
        <el-button @click="handlePreview" :icon="View">预览</el-button>
        <el-button @click="handleSave" :loading="saving" :icon="DocumentChecked">保存</el-button>
        <el-button type="primary" @click="handlePublish" :loading="publishing" :icon="Upload">发布</el-button>
      </div>
    </div>
    <div class="editor-body">
      <ComponentPanel @add="handleAddComponent" :components="components" />
      <PhonePreview
        v-model="components"
        v-model:selectedIndex="selectedIndex"
        :page-config="pageConfig"
        :footer-config="footerConfig"
        @add="handleAddComponent"
      />
      <PropertyPanel
        :component="selectedComponent"
        v-model:page-config="pageConfig"
        v-model:footer-config="footerConfig"
        @update:component="handleUpdateComponentFromApi"
      />
    </div>

    <!-- 预览弹窗 -->
    <el-dialog
      v-model="previewVisible"
      title="页面预览"
      width="500px"
      :close-on-click-modal="false"
      class="preview-dialog"
    >
      <div class="preview-content">
        <!-- 预览方式选择 -->
        <el-tabs v-model="previewTab" class="preview-tabs">
          <el-tab-pane label="扫码预览" name="qrcode">
            <div class="qrcode-section">
              <div class="qrcode-container" v-loading="generatingQR">
                <canvas ref="qrcodeCanvas" class="qrcode-canvas"></canvas>
              </div>
              <div class="qrcode-tips">
                <p class="tip-title">使用微信扫描二维码预览</p>
                <p class="tip-desc">预览链接有效期为24小时</p>
              </div>
              <div class="preview-url">
                <el-input
                  v-model="previewUrl"
                  readonly
                  size="small"
                >
                  <template #append>
                    <el-button @click="copyPreviewLink" :icon="CopyDocument">复制</el-button>
                  </template>
                </el-input>
              </div>
            </div>
          </el-tab-pane>
          <el-tab-pane label="电脑预览" name="desktop">
            <div class="preview-container">
              <div class="preview-phone-frame">
                <div class="preview-phone-header">
                  <div class="preview-status-bar">
                    <span class="time">9:41</span>
                    <div class="status-icons">
                      <span>📶</span>
                      <span>🔋</span>
                    </div>
                  </div>
                  <div class="preview-nav-bar">
                    <span class="page-title">{{ pageConfig.title || '首页' }}</span>
                  </div>
                </div>
                <div
                  class="preview-phone-content"
                  :style="{ backgroundColor: pageConfig.backgroundColor || '#f5f5f5' }"
                >
                  <template v-for="comp in components" :key="comp.id">
                    <component :is="getPreviewComponent(comp.type)" :props="comp.props" />
                  </template>
                  <div v-if="components.length === 0" class="preview-empty">
                    <p>暂无组件</p>
                  </div>
                </div>
                <div class="preview-phone-footer">
                  <div class="preview-tab-bar">
                    <div class="tab-item active">
                      <el-icon><HomeFilled /></el-icon>
                      <span>首页</span>
                    </div>
                    <div class="tab-item">
                      <el-icon><Grid /></el-icon>
                      <span>分类</span>
                    </div>
                    <div class="tab-item">
                      <el-icon><ShoppingCart /></el-icon>
                      <span>购物车</span>
                    </div>
                    <div class="tab-item">
                      <el-icon><User /></el-icon>
                      <span>我的</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
      <template #footer>
        <el-button @click="previewVisible = false">关闭</el-button>
        <el-button type="primary" @click="openInNewWindow">在新窗口打开</el-button>
      </template>
    </el-dialog>

    <!-- 模版选择弹窗 -->
    <TemplatePicker
      v-model="templatePickerVisible"
      @apply="handleApplyTemplate"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, defineAsyncComponent, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, View, DocumentChecked, Upload, HomeFilled, Grid, ShoppingCart, User, CopyDocument, RefreshLeft, RefreshRight, Files } from '@element-plus/icons-vue'
import ComponentPanel from '@/components/diy/ComponentPanel.vue'
import PhonePreview from '@/components/diy/PhonePreview.vue'
import PropertyPanel from '@/components/diy/PropertyPanel.vue'
import TemplatePicker from '@/components/diy/TemplatePicker.vue'
import { defaultFooterConfig } from '@/components/diy/components/defaults'
import { getDiyPage, updateDiyPage, publishDiyPage, createDiyPage } from '@/api/diy'
import type { DiyPage, PageConfig, DiyComponent as ApiDiyComponent } from '@/api/diy'
import type { FooterConfig, DIYComponent } from '@/components/diy/components/types'
import QRCode from 'qrcode'

import { createEditorSnapshot, restoreEditorSnapshot, type EditorStateSnapshot } from './editorHistory'

// 预览组件映射
const previewComponents: Record<string, any> = {
  banner: defineAsyncComponent(() => import('@/components/diy/preview/BannerPreview.vue')),
  productList: defineAsyncComponent(() => import('@/components/diy/preview/ProductListPreview.vue')),
  categoryNav: defineAsyncComponent(() => import('@/components/diy/preview/CategoryNavPreview.vue')),
  imageAd: defineAsyncComponent(() => import('@/components/diy/preview/ImageAdPreview.vue')),
  richText: defineAsyncComponent(() => import('@/components/diy/preview/RichTextPreview.vue')),
  title: defineAsyncComponent(() => import('@/components/diy/preview/TitlePreview.vue')),
  search: defineAsyncComponent(() => import('@/components/diy/preview/SearchPreview.vue')),
  notice: defineAsyncComponent(() => import('@/components/diy/preview/NoticePreview.vue')),
  coupon: defineAsyncComponent(() => import('@/components/diy/preview/CouponPreview.vue')),
  seckill: defineAsyncComponent(() => import('@/components/diy/preview/SeckillPreview.vue')),
  groupBuy: defineAsyncComponent(() => import('@/components/diy/preview/GroupBuyPreview.vue')),
  liveEntry: defineAsyncComponent(() => import('@/components/diy/preview/LivePreview.vue')),
  video: defineAsyncComponent(() => import('@/components/diy/preview/VideoPreview.vue')),
  ranking: defineAsyncComponent(() => import('@/components/diy/preview/RankingPreview.vue')),
  magicCube: defineAsyncComponent(() => import('@/components/diy/preview/MagicCubePreview.vue')),
  navMenu: defineAsyncComponent(() => import('@/components/diy/preview/NavMenuPreview.vue')),
  tabNav: defineAsyncComponent(() => import('@/components/diy/preview/TabNavPreview.vue')),
  hotspot: defineAsyncComponent(() => import('@/components/diy/preview/HotspotPreview.vue')),
  divider: defineAsyncComponent(() => import('@/components/diy/preview/DividerPreview.vue')),
  blank: defineAsyncComponent(() => import('@/components/diy/preview/BlankPreview.vue')),
  // 互动组件
  signIn: defineAsyncComponent(() => import('@/components/diy/preview/SignInPreview.vue')),
  newsRoll: defineAsyncComponent(() => import('@/components/diy/preview/NewsRollPreview.vue')),
  userInfo: defineAsyncComponent(() => import('@/components/diy/preview/UserInfoPreview.vue')),
  floatService: defineAsyncComponent(() => import('@/components/diy/preview/FloatServicePreview.vue'))
}

const route = useRoute()
const router = useRouter()

const pageId = computed(() => route.params.id as string || '')
const pageName = ref('新建页面')
const pageType = ref<DiyPage['type']>('home')
const components = ref<DIYComponent[]>([])
const selectedIndex = ref(-1)
const createDefaultPageConfig = (): PageConfig => ({
  title: '首页',
  backgroundColor: '#f5f5f5',
  backgroundImage: ''
})

const createDefaultFooterConfig = (): FooterConfig => JSON.parse(JSON.stringify(defaultFooterConfig)) as FooterConfig

function normalizeEditorComponents(items: ApiDiyComponent[] | DIYComponent[]): DIYComponent[] {
  return (items || []) as unknown as DIYComponent[]
}

const pageConfig = ref<PageConfig>(createDefaultPageConfig())
const footerConfig = ref<FooterConfig>(createDefaultFooterConfig())
const isPublished = ref(false)
const saving = ref(false)
const publishing = ref(false)
const previewVisible = ref(false)
const templatePickerVisible = ref(false)
const previewTab = ref('qrcode')
const previewUrl = ref('')
const generatingQR = ref(false)
const qrcodeCanvas = ref<HTMLCanvasElement | null>(null)

const selectedComponent = computed(() => {
  if (selectedIndex.value >= 0 && selectedIndex.value < components.value.length) {
    return components.value[selectedIndex.value]
  }
  return null
})

function generateId() {
  return 'comp_' + Date.now() + '_' + Math.random().toString(36).substr(2, 9)
}

function getPreviewComponent(type: string) {
  return previewComponents[type] || null
}

function handleAddComponent(comp: any) {
  const newComponent: DIYComponent = {
    id: generateId(),
    type: comp.type,
    name: comp.name,
    props: { ...comp.defaultProps }
  }
  components.value.push(newComponent)
  selectedIndex.value = components.value.length - 1
}

function handleUpdateComponent(updatedComponent: DIYComponent) {
  if (selectedIndex.value >= 0 && selectedIndex.value < components.value.length) {
    components.value[selectedIndex.value] = updatedComponent
  }
}

function handleUpdateComponentFromApi(updatedComponent: ApiDiyComponent) {
  handleUpdateComponent(updatedComponent as unknown as DIYComponent)
}

function goBack() {
  // 检查是否有未保存的更改
  ElMessageBox.confirm('确定要离开吗？未保存的更改将会丢失。', '提示', {
    confirmButtonText: '确定离开',
    cancelButtonText: '继续编辑',
    type: 'warning'
  }).then(() => {
    router.push('/diy/templates')
  }).catch(() => {
    // 取消操作
  })
}

async function loadPage() {
  if (pageId.value && pageId.value !== '0') {
    try {
      const res = await getDiyPage(pageId.value)
      const pageData = res
      pageName.value = pageData.name || pageName.value
      pageType.value = pageData.type || pageType.value
      isPublished.value = pageData.is_published || false
      if (pageData.config) {
        pageConfig.value = pageData.config.page || pageConfig.value
        components.value = normalizeEditorComponents(pageData.config.components || [])
        // 加载底部导航配置
        if (pageData.config.footer) {
          footerConfig.value = { ...footerConfig.value, ...pageData.config.footer }
        }
      }
    } catch (e) {
      console.error('加载页面失败', e)
      ElMessage.error('加载页面失败')
    }
  }
}

async function handleSave(): Promise<boolean> {
  // 验证页面名称
  if (!pageName.value.trim()) {
    ElMessage.warning('请输入页面名称')
    return false
  }

  const data = {
    name: pageName.value.trim(),
    type: pageType.value,
    config: {
      page: pageConfig.value,
      components: components.value,
      footer: footerConfig.value
    },
    // Preserve the current is_published state when saving
    is_published: isPublished.value
  }

  saving.value = true
  try {
    if (pageId.value && pageId.value !== '0') {
      const res = await updateDiyPage(pageId.value, data)
      const pageData = res
      // Save should NOT change is_published status - it stays as is
      // Only update if the response explicitly contains is_published
      if (pageData && typeof pageData.is_published === 'boolean') {
        isPublished.value = pageData.is_published
      }
      ElMessage.success('保存成功')
      return true
    } else {
      const res = await createDiyPage({ ...data, type: 'custom', is_published: false })
      const pageData = res
      router.replace(`/diy/editor/${pageData.id}`)
      ElMessage.success('创建成功')
      return true
    }
  } catch (e: any) {
    console.error('保存失败', e)
    ElMessage.error(e.response?.data?.error || '保存失败')
    return false
  } finally {
    saving.value = false
  }
}

async function handlePublish() {
  // 先保存
  const saved = await handleSave()
  if (!saved) return

  // 确认发布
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

  if (pageId.value && pageId.value !== '0') {
    publishing.value = true
    try {
      await publishDiyPage(pageId.value)
      // Publish should set is_published to true
      isPublished.value = true
      ElMessage.success('发布成功，配置已应用到小程序端')
    } catch (e: any) {
      console.error('发布失败', e)
      ElMessage.error(e.response?.data?.error || '发布失败')
    } finally {
      publishing.value = false
    }
  }
}

function generatePreviewUrlValue(): string {
  const baseUrl = window.location.origin
  if (pageId.value && pageId.value !== '0') {
    return `${baseUrl}/h5/preview?page=${pageId.value}&t=${Date.now()}`
  }
  return `${baseUrl}/h5/preview?t=${Date.now()}`
}

async function generateQRCode() {
  if (!qrcodeCanvas.value) return
  
  generatingQR.value = true
  try {
    previewUrl.value = generatePreviewUrlValue()
    
    await QRCode.toCanvas(qrcodeCanvas.value, previewUrl.value, {
      width: 200,
      margin: 2,
      color: {
        dark: '#333333',
        light: '#ffffff'
      }
    })
  } catch (error) {
    console.error('Failed to generate QR code:', error)
    ElMessage.error('生成二维码失败')
  } finally {
    generatingQR.value = false
  }
}

async function handlePreview() {
  previewVisible.value = true
  previewUrl.value = generatePreviewUrlValue()
  await nextTick()
  if (previewTab.value === 'qrcode') {
    generateQRCode()
  }
}

// Watch for tab change to regenerate QR code
watch(previewTab, async (val) => {
  if (val === 'qrcode' && previewVisible.value) {
    await nextTick()
    generateQRCode()
  }
})

function copyPreviewLink() {
  navigator.clipboard.writeText(previewUrl.value).then(() => {
    ElMessage.success('预览链接已复制到剪贴板')
  }).catch(() => {
    ElMessage.error('复制失败，请手动复制')
  })
}

function openInNewWindow() {
  window.open(previewUrl.value, '_blank', 'width=430,height=750')
}

// ============ 撤销/重做系统 ============

const MAX_HISTORY = 30
const history = ref<string[]>([])
const historyIndex = ref(-1)
const isApplyingHistory = ref(false)

const canUndo = computed(() => historyIndex.value > 0)
const canRedo = computed(() => historyIndex.value < history.value.length - 1)

function buildEditorState(): EditorStateSnapshot {
  return {
    components: components.value,
    pageConfig: pageConfig.value,
    footerConfig: footerConfig.value
  }
}

function applyEditorState(state: EditorStateSnapshot) {
  isApplyingHistory.value = true
  try {
    components.value = state.components
    pageConfig.value = state.pageConfig
    footerConfig.value = state.footerConfig
    if (selectedIndex.value >= state.components.length) {
      selectedIndex.value = state.components.length > 0 ? state.components.length - 1 : -1
    }
  } finally {
    isApplyingHistory.value = false
  }
}

function pushHistory(snapshot = createEditorSnapshot(buildEditorState())) {
  if (isApplyingHistory.value) return
  if (history.value[historyIndex.value] === snapshot) return
  // 如果当前不在历史末尾，截断后续历史
  if (historyIndex.value < history.value.length - 1) {
    history.value = history.value.slice(0, historyIndex.value + 1)
  }
  history.value.push(snapshot)
  if (history.value.length > MAX_HISTORY) {
    history.value.shift()
  }
  historyIndex.value = history.value.length - 1
}

function resetHistory(state = buildEditorState()) {
  const snapshot = createEditorSnapshot(state)
  history.value = [snapshot]
  historyIndex.value = 0
}

function undo() {
  if (!canUndo.value) return
  historyIndex.value--
  applyEditorState(restoreEditorSnapshot(history.value[historyIndex.value]))
}

function redo() {
  if (!canRedo.value) return
  historyIndex.value++
  applyEditorState(restoreEditorSnapshot(history.value[historyIndex.value]))
}

watch([components, pageConfig, footerConfig], () => {
  pushHistory()
}, { deep: true })

// 重置功能
async function handleReset() {
  try {
    await ElMessageBox.confirm(
      '确定要清空所有组件并恢复默认设置吗？此操作不可撤销。',
      '确认重置',
      {
        confirmButtonText: '确定重置',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    applyEditorState({
      components: [],
      pageConfig: createDefaultPageConfig(),
      footerConfig: createDefaultFooterConfig()
    })
    selectedIndex.value = -1
    resetHistory()
    ElMessage.success('已重置为默认设置')
  } catch {
    // 用户取消
  }
}

// 应用模版
async function handleApplyTemplate(data: { pageConfig: PageConfig; components: ApiDiyComponent[] }) {
  if (components.value.length > 0) {
    try {
      await ElMessageBox.confirm(
        '应用模版将覆盖当前页面的所有组件配置，是否继续？',
        '应用模版',
        { confirmButtonText: '确定应用', cancelButtonText: '取消', type: 'warning' }
      )
    } catch {
      return
    }
  }
  applyEditorState({
    components: normalizeEditorComponents(data.components),
    pageConfig: data.pageConfig,
    footerConfig: createDefaultFooterConfig()
  })
  selectedIndex.value = -1
  resetHistory()
  ElMessage.success('模版已应用')
}

// 键盘快捷键
function handleKeyboard(e: KeyboardEvent) {
  if (e.ctrlKey || e.metaKey) {
    if (e.key === 'z' && !e.shiftKey) {
      e.preventDefault()
      undo()
    } else if ((e.key === 'z' && e.shiftKey) || e.key === 'y') {
      e.preventDefault()
      redo()
    } else if (e.key === 's') {
      e.preventDefault()
      handleSave()
    }
  }
}

async function initializeEditor() {
  await loadPage()
  resetHistory()
}

onMounted(() => {
  void initializeEditor()
  // 绑定快捷键
  window.addEventListener('keydown', handleKeyboard)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeyboard)
})
</script>

<style scoped lang="scss">
.diy-editor {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: #f4f6f8; /* 苹果极简风：高级冷灰背景 */
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
}

.editor-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 60px;
  padding: 0 24px;
  background: #ffffff;
  border-bottom: 1px solid rgba(0, 0, 0, 0.04);
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.02);
  z-index: 10;

  .header-left {
    display: flex;
    align-items: center;
    gap: 16px;

    .page-name-input {
      width: 220px;
      :deep(.el-input__wrapper) {
        box-shadow: none;
        background: transparent;
        padding: 0 8px;
        transition: all 0.2s ease;
        &:hover {
          background: #f0f2f5;
          border-radius: 6px;
        }
        &.is-focus {
          background: #fff;
          box-shadow: 0 0 0 1px #e93323 inset;
          border-radius: 6px;
        }
      }
      :deep(input) {
        font-size: 16px;
        font-weight: 500;
        color: #1a1a1a;
      }
    }
  }

  .header-right {
    display: flex;
    gap: 12px;
    align-items: center;
  }
}

.editor-body {
  flex: 1;
  display: flex;
  overflow: hidden;
  position: relative;
}

/* 预览弹窗样式 */
.preview-content {
  .preview-tabs {
    :deep(.el-tabs__header) {
      margin: 0;
      padding: 0 20px;
      background: #fafafa;
      border-bottom: 1px solid #eaeaea;
    }
    
    :deep(.el-tabs__content) {
      padding: 20px;
    }
  }
}

.qrcode-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px 0;
}

.qrcode-container {
  width: 200px;
  height: 200px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #fff;
  border: 1px solid #e8e8e8;
  border-radius: 8px;
  margin-bottom: 16px;
}

.qrcode-canvas {
  display: block;
}

.qrcode-tips {
  text-align: center;
  margin-bottom: 16px;
  
  .tip-title {
    font-size: 14px;
    color: #333;
    margin-bottom: 4px;
  }
  
  .tip-desc {
    font-size: 12px;
    color: #999;
  }
}

.preview-url {
  width: 100%;
  max-width: 400px;
}

.preview-container {
  display: flex;
  justify-content: center;
  padding: 10px 0;
  background: #f0f2f5;
  border-radius: 8px;
}

.preview-phone-frame {
  width: 375px;
  min-height: 500px;
  max-height: 600px;
  background: #fff;
  border-radius: 30px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.15);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.preview-phone-header {
  background: #fff;

  .preview-status-bar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px 20px;
    font-size: 12px;

    .status-icons {
      display: flex;
      gap: 4px;
    }
  }

  .preview-nav-bar {
    padding: 10px 16px;
    text-align: center;
    font-size: 16px;
    font-weight: 500;
    border-bottom: 1px solid #f0f0f0;
  }
}

.preview-phone-content {
  flex: 1;
  min-height: 300px;
  max-height: 400px;
  overflow-y: auto;
}

.preview-empty {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 200px;
  color: #999;
}

.preview-phone-footer {
  background: #fff;
  border-top: 1px solid #f0f0f0;

  .preview-tab-bar {
    display: flex;
    justify-content: space-around;
    padding: 8px 0;
  }

  .tab-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    font-size: 10px;
    color: #999;

    .el-icon {
      font-size: 20px;
      margin-bottom: 2px;
    }

    &.active {
      color: #1890ff;
    }
  }
}
</style>
