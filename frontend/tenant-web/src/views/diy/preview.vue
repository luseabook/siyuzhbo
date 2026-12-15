<template>
  <div class="diy-preview" v-loading="loading">
    <div class="preview-toolbar">
      <span class="preview-name">{{ pageName || '页面预览' }}</span>
      <el-tag v-if="isPublished" type="success" size="small">已发布</el-tag>
      <el-tag v-else type="warning" size="small">草稿</el-tag>
      <span class="preview-hint">只读预览，不影响线上配置</span>
    </div>

    <div class="preview-stage">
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
            <span>{{ pageConfig.title || pageName || '首页' }}</span>
          </div>
        </div>

        <div class="phone-content" :style="contentStyle">
          <template v-for="comp in visibleComponents" :key="comp.id">
            <component
              v-if="getPreviewComponent(comp.type)"
              :is="getPreviewComponent(comp.type)"
              :props="comp.props"
            />
            <div v-else class="preview-unsupported">
              {{ comp.name || comp.type }}（暂不支持预览）
            </div>
          </template>
          <div v-if="visibleComponents.length === 0" class="preview-empty">
            <el-empty description="该页面还没有组件" :image-size="80" />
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
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getDiyPage } from '@/api/diy'
import type { PageConfig } from '@/api/diy'
import { defaultFooterConfig } from '@/components/diy/components/defaults'
import { getFooterIcon, getPreviewComponent } from '@/components/diy/previewRegistry'
import { fromWireComponents } from '@/components/diy/wireFormat'
import type { DIYComponent, FooterConfig } from '@/components/diy/components/types'

/**
 * 装修页面的独立预览页。
 *
 * 替换掉此前不存在的 `/h5/preview`：编辑器的「扫码预览 / 在新窗口打开」现在指向这里。
 * 走 operator 接口读取配置，因此草稿页也能预览，且与编辑器共用同一套预览组件。
 */
const route = useRoute()

const loading = ref(true)
const pageName = ref('')
const isPublished = ref(false)
const pageConfig = ref<PageConfig>({ title: '首页', backgroundColor: '#f5f5f5', backgroundImage: '' })
const footerConfig = ref<FooterConfig>({ ...defaultFooterConfig })
const components = ref<DIYComponent[]>([])

const visibleComponents = computed(() => components.value.filter(comp => !comp.isHidden))

const contentStyle = computed(() => {
  const style: Record<string, string> = {
    backgroundColor: pageConfig.value.backgroundColor || '#f5f5f5'
  }
  if (pageConfig.value.backgroundImage) {
    style.backgroundImage = `url(${pageConfig.value.backgroundImage})`
    style.backgroundSize = 'cover'
  }
  return style
})

onMounted(async () => {
  const id = String(route.params.id || '')
  if (!id) {
    loading.value = false
    ElMessage.error('缺少页面参数')
    return
  }

  try {
    const res = await getDiyPage(id)
    pageName.value = res.name || ''
    isPublished.value = Boolean(res.is_published)

    const config = res.config
    if (config?.page) {
      pageConfig.value = { ...pageConfig.value, ...config.page }
    }
    if (config?.footer) {
      footerConfig.value = { ...footerConfig.value, ...(config.footer as Partial<FooterConfig>) }
    }
    // 接口里是 kebab-case（product-list），编辑器预览组件按 camelCase 索引
    components.value = fromWireComponents(
      (config?.components ?? []) as { type: string }[]
    ) as unknown as DIYComponent[]
  } catch (error) {
    console.error('加载装修页面失败', error)
    ElMessage.error('加载装修页面失败')
  } finally {
    loading.value = false
  }
})
</script>

<style scoped lang="scss">
.diy-preview {
  min-height: 100vh;
  background-color: #f0f2f5;
  padding: 20px;
  box-sizing: border-box;

  .preview-toolbar {
    display: flex;
    align-items: center;
    gap: 8px;
    max-width: 420px;
    margin: 0 auto 12px;

    .preview-name {
      font-size: 15px;
      font-weight: 600;
      color: #303133;
    }

    .preview-hint {
      margin-left: auto;
      font-size: 12px;
      color: #909399;
    }
  }

  .preview-stage {
    display: flex;
    justify-content: center;
  }

  .phone-frame {
    width: 375px;
    min-height: 600px;
    max-height: calc(100vh - 120px);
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
  }

  .preview-empty {
    display: flex;
    justify-content: center;
    align-items: center;
    height: 200px;
  }

  .preview-unsupported {
    margin: 6px 10px;
    padding: 10px;
    border: 1px dashed #dcdfe6;
    border-radius: 6px;
    font-size: 12px;
    color: #909399;
    text-align: center;
    background: #fafafa;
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

  // 手机上扫码打开时铺满屏幕，不再是桌面尺寸的手机框
  @media (max-width: 480px) {
    padding: 0;

    .preview-toolbar {
      max-width: none;
      padding: 10px 12px;
      margin-bottom: 0;
      background: #fff;
      border-bottom: 1px solid #ebeef5;
    }

    .phone-frame {
      width: 100%;
      min-height: calc(100vh - 44px);
      max-height: none;
      border-radius: 0;
      box-shadow: none;
    }
  }
}
</style>
