<template>
  <div class="component-panel">
    <div class="panel-header">
      <span class="panel-title">组件库</span>
    </div>
    <div class="component-groups">
      <div 
        v-for="group in groupedComponents" 
        :key="group.name" 
        class="component-group"
      >
        <div 
          class="group-header"
          @click="toggleGroup(group.name)"
        >
          <div class="group-title-wrapper">
            <component :is="getGroupIcon(group.icon)" class="group-icon" />
            <span class="group-title">{{ group.label }}</span>
            <span class="group-count">{{ group.components.length }}</span>
          </div>
          <el-icon class="collapse-icon" :class="{ 'is-collapsed': collapsedGroups.has(group.name) }">
            <ArrowDown />
          </el-icon>
        </div>
        <el-collapse-transition>
          <div v-show="!collapsedGroups.has(group.name)" class="component-list">
            <div
              v-for="comp in group.components"
              :key="comp.type"
              class="component-item"
              :class="{ 'is-disabled': isComponentDisabled(comp) }"
              :draggable="!isComponentDisabled(comp)"
              @dragstart="handleDragStart($event, comp)"
              @click="handleClick(comp)"
            >
              <div class="component-icon-wrapper">
                <component :is="getComponentIcon(comp.icon)" class="component-icon" />
              </div>
              <span class="component-name">{{ comp.name }}</span>
              <span v-if="comp.maxCount" class="component-limit">
                {{ getComponentCount(comp.type) }}/{{ comp.maxCount }}
              </span>
            </div>
          </div>
        </el-collapse-transition>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
import {
  ArrowDown,
  Picture,
  Search,
  Bell,
  Document,
  EditPen,
  PictureFilled,
  Goods,
  Grid,
  Ticket,
  Timer,
  UserFilled,
  Scissor,
  VideoCamera,
  Film,
  Menu,
  Minus,
  FullScreen,
  Present
} from '@element-plus/icons-vue'
import type { ComponentType, ComponentConfig, DIYComponent } from './components/types'
import { componentConfigs, componentGroups } from './components/defaults'

// Props
const props = defineProps<{
  /** Current components in the editor */
  components?: DIYComponent[]
}>()

// Emits
const emit = defineEmits<{
  (e: 'add', component: ComponentConfig): void
}>()

// Icon mapping
const iconMap: Record<string, any> = {
  Picture,
  Search,
  Bell,
  Document,
  EditPen,
  PictureFilled,
  Goods,
  Grid,
  Ticket,
  Timer,
  UserFilled,
  Scissor,
  VideoCamera,
  Film,
  Menu,
  Minus,
  FullScreen,
  Present,
  ArrowDown
}

// Collapsed groups state
const collapsedGroups = ref<Set<string>>(new Set())

// Toggle group collapse
function toggleGroup(groupName: string) {
  if (collapsedGroups.value.has(groupName)) {
    collapsedGroups.value.delete(groupName)
  } else {
    collapsedGroups.value.add(groupName)
  }
  // Force reactivity
  collapsedGroups.value = new Set(collapsedGroups.value)
}

// Get icon component by name
function getComponentIcon(iconName: string) {
  return iconMap[iconName] || Document
}

function getGroupIcon(iconName: string) {
  return iconMap[iconName] || Grid
}

// Grouped components computed
const groupedComponents = computed(() => {
  return componentGroups.map(group => ({
    ...group,
    components: componentConfigs.filter(c => c.group === group.name)
  }))
})

// Get count of a specific component type in current editor
function getComponentCount(type: ComponentType): number {
  if (!props.components) return 0
  return props.components.filter(c => c.type === type).length
}

// Check if component is disabled (reached max count)
function isComponentDisabled(comp: ComponentConfig): boolean {
  if (!comp.maxCount) return false
  return getComponentCount(comp.type) >= comp.maxCount
}

// Handle drag start
function handleDragStart(event: DragEvent, comp: ComponentConfig) {
  if (isComponentDisabled(comp)) {
    event.preventDefault()
    return
  }
  event.dataTransfer?.setData('component', JSON.stringify(comp))
  event.dataTransfer!.effectAllowed = 'copy'
}

// Handle click to add component
function handleClick(comp: ComponentConfig) {
  if (isComponentDisabled(comp)) {
    ElMessage.warning(`${comp.name}组件最多添加${comp.maxCount}个`)
    return
  }
  emit('add', comp)
}
</script>

<style scoped lang="scss">
.component-panel {
  width: 260px;
  height: 100%;
  background: #fff;
  border-right: 1px solid #e8e8e8;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.panel-header {
  padding: 16px 20px;
  border-bottom: 1px solid #e8e8e8;
  background: #fafafa;
}

.panel-title {
  font-size: 16px;
  font-weight: 600;
  color: #333;
}

.component-groups {
  flex: 1;
  overflow-y: auto;
  padding: 8px 0;

  &::-webkit-scrollbar {
    width: 6px;
  }

  &::-webkit-scrollbar-thumb {
    background: #ddd;
    border-radius: 3px;
  }

  &::-webkit-scrollbar-track {
    background: transparent;
  }
}

.component-group {
  margin-bottom: 4px;
}

.group-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  cursor: pointer;
  user-select: none;
  transition: background-color 0.2s;

  &:hover {
    background: #f5f7fa;
  }
}

.group-title-wrapper {
  display: flex;
  align-items: center;
  gap: 8px;
}

.group-icon {
  width: 18px;
  height: 18px;
  color: #666;
}

.group-title {
  font-size: 14px;
  font-weight: 500;
  color: #333;
}

.group-count {
  font-size: 12px;
  color: #999;
  background: #f0f0f0;
  padding: 2px 6px;
  border-radius: 10px;
}

.collapse-icon {
  transition: transform 0.3s;
  color: #999;

  &.is-collapsed {
    transform: rotate(-90deg);
  }
}

.component-list {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
  padding: 8px 12px 16px;
}

.component-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 12px 4px 8px;
  background: #f7f8fa;
  border-radius: 8px;
  cursor: grab;
  transition: all 0.2s;
  position: relative;

  &:hover:not(.is-disabled) {
    background: #e6f7ff;
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);

    .component-icon-wrapper {
      background: #1890ff;
    }

    .component-icon {
      color: #fff;
    }
  }

  &:active:not(.is-disabled) {
    cursor: grabbing;
    transform: translateY(0);
  }

  &.is-disabled {
    opacity: 0.5;
    cursor: not-allowed;

    .component-icon-wrapper {
      background: #e0e0e0;
    }
  }
}

.component-icon-wrapper {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #fff;
  border-radius: 8px;
  margin-bottom: 6px;
  transition: all 0.2s;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
}

.component-icon {
  width: 20px;
  height: 20px;
  color: #666;
  transition: color 0.2s;
}

.component-name {
  font-size: 12px;
  color: #333;
  text-align: center;
  line-height: 1.3;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.component-limit {
  font-size: 10px;
  color: #999;
  margin-top: 2px;
}
</style>
