<template>
  <div class="property-panel">
    <!-- 面板标签页 -->
    <el-tabs v-model="activeTab" class="panel-tabs">
      <el-tab-pane label="组件属性" name="component">
        <div class="panel-content">
          <template v-if="component">
            <!-- 组件特有属性 -->
            <div class="section-title">{{ component.name }}设置</div>
            <component :is="getPropertyEditor(component.type)" v-model="componentProps" />
            
            <!-- 通用属性：边距和背景 -->
            <el-divider />
            <div class="section-title">通用设置</div>
            <CommonPropsEditor v-model="componentProps" />
          </template>
          <template v-else>
            <el-empty description="请选择一个组件" :image-size="80" />
          </template>
        </div>
      </el-tab-pane>
      
      <el-tab-pane label="页面设置" name="page">
        <div class="panel-content">
          <PageSettingsEditor v-model="localPageConfig" />
        </div>
      </el-tab-pane>
      
      <el-tab-pane label="底部导航" name="footer">
        <div class="panel-content">
          <FooterConfigEditor v-model="localFooterConfig" />
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, defineAsyncComponent, watch } from 'vue'
import type { DiyComponent, PageConfig } from '@/api/diy'
import type { FooterConfig } from './components/types'
import { defaultFooterConfig } from './components/defaults'
import CommonPropsEditor from './props/CommonPropsEditor.vue'
import PageSettingsEditor from './props/PageSettingsEditor.vue'
import FooterConfigEditor from './props/FooterConfigEditor.vue'

// 属性编辑器映射
const propertyEditors: Record<string, any> = {
  banner: defineAsyncComponent(() => import('./props/BannerProps.vue')),
  productList: defineAsyncComponent(() => import('./props/ProductListProps.vue')),
  categoryNav: defineAsyncComponent(() => import('./props/CategoryNavProps.vue')),
  imageAd: defineAsyncComponent(() => import('./props/ImageAdProps.vue')),
  richText: defineAsyncComponent(() => import('./props/RichTextProps.vue')),
  title: defineAsyncComponent(() => import('./props/TitleProps.vue')),
  search: defineAsyncComponent(() => import('./props/SearchProps.vue')),
  notice: defineAsyncComponent(() => import('./props/NoticeProps.vue')),
  // 营销组件
  coupon: defineAsyncComponent(() => import('./props/CouponProps.vue')),
  seckill: defineAsyncComponent(() => import('./props/SeckillProps.vue')),
  groupBuy: defineAsyncComponent(() => import('./props/GroupBuyProps.vue')),
  // 直播组件
  liveEntry: defineAsyncComponent(() => import('./props/LiveProps.vue')),
  // 媒体组件
  video: defineAsyncComponent(() => import('./props/VideoProps.vue')),
  // 商品组件
  ranking: defineAsyncComponent(() => import('./props/RankingProps.vue')),
  // 布局组件
  magicCube: defineAsyncComponent(() => import('./props/MagicCubeProps.vue')),
  navMenu: defineAsyncComponent(() => import('./props/NavMenuProps.vue')),
  tabNav: defineAsyncComponent(() => import('./props/TabNavProps.vue')),
  hotspot: defineAsyncComponent(() => import('./props/HotspotProps.vue')),
  divider: defineAsyncComponent(() => import('./props/DividerProps.vue')),
  blank: defineAsyncComponent(() => import('./props/BlankProps.vue')),
  // 互动组件
  signIn: defineAsyncComponent(() => import('./props/SignInProps.vue')),
  newsRoll: defineAsyncComponent(() => import('./props/NewsRollProps.vue')),
  userInfo: defineAsyncComponent(() => import('./props/UserInfoProps.vue')),
  floatService: defineAsyncComponent(() => import('./props/FloatServiceProps.vue'))
}

const props = defineProps<{
  component: DiyComponent | null
  pageConfig: PageConfig
  footerConfig?: FooterConfig
}>()

const emit = defineEmits<{
  (e: 'update:pageConfig', value: PageConfig): void
  (e: 'update:footerConfig', value: FooterConfig): void
  (e: 'update:component', value: DiyComponent): void
}>()

const activeTab = ref('component')

// 当选中组件时，自动切换到组件属性标签页
watch(() => props.component, (newVal) => {
  if (newVal) {
    activeTab.value = 'component'
  }
})

const localPageConfig = computed({
  get: () => props.pageConfig,
  set: (val) => emit('update:pageConfig', val)
})

const localFooterConfig = computed({
  get: () => props.footerConfig || defaultFooterConfig,
  set: (val) => emit('update:footerConfig', val)
})

const componentProps = computed({
  get: () => props.component?.props || {},
  set: (val) => {
    if (props.component) {
      emit('update:component', { ...props.component, props: val })
    }
  }
})

function getPropertyEditor(type: string) {
  return propertyEditors[type] || null
}
</script>

<style scoped lang="scss">
.property-panel {
  width: 360px; /* 拓宽提升高级参数面板的舒展空间 */
  height: 100%;
  background: #ffffff;
  border-left: 1px solid rgba(0, 0, 0, 0.04);
  box-shadow: -1px 0 3px rgba(0, 0, 0, 0.02);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  z-index: 10;
}

.panel-tabs {
  height: 100%;
  display: flex;
  flex-direction: column;
  
  :deep(.el-tabs__header) {
    margin: 0;
    padding: 6px 20px 0;
    background: #ffffff;
    border-bottom: 1px solid rgba(0, 0, 0, 0.04);
  }

  :deep(.el-tabs__nav-wrap::after) {
    height: 1px;
    background-color: transparent;
  }

  :deep(.el-tabs__item) {
    font-weight: 500;
    font-size: 14px;
    height: 48px;
    line-height: 48px;
    transition: color 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    
    &.is-active {
      color: #e93323;
    }
  }

  :deep(.el-tabs__active-bar) {
    background-color: #e93323;
    height: 3px;
    border-radius: 3px 3px 0 0;
  }
  
  :deep(.el-tabs__content) {
    flex: 1;
    overflow: hidden;
    background: #f7f8fa; /* 内部工作区采用极浅灰色，凸显白色表单卡片 */
  }
  
  :deep(.el-tab-pane) {
    height: 100%;
    overflow-y: auto;
    
    /* Custom scrollbar for premium feel */
    &::-webkit-scrollbar {
      width: 6px;
    }
    &::-webkit-scrollbar-thumb {
      background: rgba(0, 0, 0, 0.15);
      border-radius: 3px;
    }
  }
}

.panel-content {
  padding: 20px;
}

.section-title {
  font-size: 15px;
  font-weight: 600;
  color: #1a1a1a;
  margin-bottom: 16px;
  padding-bottom: 10px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.04);
  display: flex;
  align-items: center;

  &::before {
    content: '';
    display: inline-block;
    width: 3px;
    height: 14px;
    background: #e93323;
    border-radius: 2px;
    margin-right: 8px;
  }
}

:deep(.el-divider) {
  margin: 24px 0;
  border-color: rgba(0, 0, 0, 0.04);
}
</style>
