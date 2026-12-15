<template>
  <el-dialog
    v-model="visible"
    title="页面预览"
    width="500px"
    :close-on-click-modal="false"
    class="preview-dialog"
    @close="handleClose"
  >
    <div class="preview-content">
      <!-- 预览方式选择 -->
      <el-tabs v-model="activeTab" class="preview-tabs">
        <el-tab-pane label="扫码预览" name="qrcode">
          <div class="qrcode-section">
            <div class="qrcode-container" v-loading="generating">
              <canvas v-if="previewUrl" ref="qrcodeCanvas" class="qrcode-canvas"></canvas>
              <el-empty v-else description="请先保存页面" :image-size="70" />
            </div>
            <div class="qrcode-tips">
              <p class="tip-title">手机扫码查看（需在手机上登录后台）</p>
              <p class="tip-desc">预览的是当前已保存的配置，草稿状态也能查看</p>
            </div>
            <div class="preview-url" v-if="previewUrl">
              <el-input
                v-model="previewUrl"
                readonly
                size="small"
              >
                <template #append>
                  <el-button @click="copyUrl" :icon="CopyDocument">复制</el-button>
                </template>
              </el-input>
            </div>
          </div>
        </el-tab-pane>
        <el-tab-pane label="电脑预览" name="desktop">
          <div class="desktop-section">
            <div class="phone-frame">
              <div class="phone-header">
                <div class="status-bar">
                  <span class="time">9:41</span>
                  <div class="status-icons">
                    <span>📶</span>
                    <span>🔋</span>
                  </div>
                </div>
                <div class="nav-bar">
                  <span class="page-title">{{ pageTitle }}</span>
                </div>
              </div>
              <div
                class="phone-content"
                :style="phoneContentStyle"
              >
                <template v-for="comp in visibleComponents" :key="comp.id">
                  <component
                    v-if="getPreviewComponent(comp.type)"
                    :is="getPreviewComponent(comp.type)"
                    :props="comp.props"
                  />
                </template>
                <div v-if="visibleComponents.length === 0" class="preview-empty">
                  <el-empty description="暂无组件" :image-size="80" />
                </div>
              </div>
              <div class="phone-footer" v-if="footerConfig?.enabled">
                <div class="tab-bar">
                  <div
                    v-for="(item, index) in footerConfig.items"
                    :key="index"
                    class="tab-item"
                    :class="{ active: index === 0 }"
                    :style="{ color: index === 0 ? footerConfig.activeColor : footerConfig.inactiveColor }"
                  >
                    <el-icon><component :is="getFooterIcon(item.icon)" /></el-icon>
                    <span>{{ item.text }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </div>
    <template #footer>
      <el-button @click="handleClose">关闭</el-button>
      <el-button type="primary" :disabled="!previewUrl" @click="openInNewWindow">在新窗口打开</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { CopyDocument } from '@element-plus/icons-vue'
import QRCode from 'qrcode'
import { getFooterIcon, getPreviewComponent } from './previewRegistry'
import { buildDiyPreviewUrl } from '@/utils/diyPreviewUrl'
import type { DIYComponent, PageSettings, FooterConfig } from './components/types'

// Props
const props = defineProps<{
  modelValue: boolean
  pageId?: string
  pageTitle?: string
  pageConfig?: PageSettings
  footerConfig?: FooterConfig
  components?: DIYComponent[]
}>()

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

// Refs
const router = useRouter()
const qrcodeCanvas = ref<HTMLCanvasElement | null>(null)
const activeTab = ref('qrcode')
const generating = ref(false)
const previewUrl = ref('')

// Computed
const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const visibleComponents = computed(() => {
  return (props.components || []).filter(c => !c.isHidden)
})

const phoneContentStyle = computed(() => {
  const style: Record<string, string> = {}
  if (props.pageConfig?.backgroundColor) {
    style.backgroundColor = props.pageConfig.backgroundColor
  }
  if (props.pageConfig?.backgroundImage) {
    style.backgroundImage = `url(${props.pageConfig.backgroundImage})`
    style.backgroundSize = props.pageConfig.backgroundMode === 'cover' ? 'cover' : 'repeat'
  }
  return style
})

// Methods
function generatePreviewUrl(): string {
  return buildDiyPreviewUrl(router, props.pageId)
}

async function generateQRCode() {
  previewUrl.value = generatePreviewUrl()
  // 页面还没保存过（没有 id）时没有可分享的预览地址
  if (!qrcodeCanvas.value || !previewUrl.value) return

  generating.value = true
  try {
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
    generating.value = false
  }
}

async function copyUrl() {
  try {
    await navigator.clipboard.writeText(previewUrl.value)
    ElMessage.success('预览链接已复制到剪贴板')
  } catch {
    ElMessage.error('复制失败，请手动复制')
  }
}

function openInNewWindow() {
  if (!previewUrl.value) return
  window.open(previewUrl.value, '_blank', 'width=430,height=750')
}

function handleClose() {
  visible.value = false
}

// Watch for dialog open
watch(visible, async (val) => {
  if (val) {
    previewUrl.value = generatePreviewUrl()
    await nextTick()
    if (activeTab.value === 'qrcode') {
      generateQRCode()
    }
  }
})

// Watch for tab change
watch(activeTab, async (val) => {
  if (val === 'qrcode' && visible.value) {
    await nextTick()
    generateQRCode()
  }
})
</script>

<style scoped lang="scss">
.preview-dialog {
  :deep(.el-dialog__body) {
    padding: 0;
  }
}

.preview-content {
  .preview-tabs {
    :deep(.el-tabs__header) {
      margin: 0;
      padding: 0 20px;
      background: #fafafa;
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

.desktop-section {
  display: flex;
  justify-content: center;
  padding: 10px 0;
}

.phone-frame {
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

.phone-header {
  background: #fff;
  flex-shrink: 0;

  .status-bar {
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

  .nav-bar {
    padding: 10px 16px;
    text-align: center;
    font-size: 16px;
    font-weight: 500;
    border-bottom: 1px solid #f0f0f0;
  }
}

.phone-content {
  flex: 1;
  overflow-y: auto;
  background: #f5f5f5;
}

.preview-empty {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 200px;
}

.phone-footer {
  background: #fff;
  border-top: 1px solid #f0f0f0;
  flex-shrink: 0;

  .tab-bar {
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
    cursor: pointer;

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
