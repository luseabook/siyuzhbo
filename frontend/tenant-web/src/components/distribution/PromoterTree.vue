<template>
  <div class="promoter-tree">
    <!-- 上级推广员 -->
    <div class="tree-section parent-section" v-if="parentPromoter">
      <div class="section-label">
        <el-icon><Top /></el-icon>
        <span>上级推广员</span>
      </div>
      <div class="tree-node parent-node" @click="handleNodeClick(parentPromoter)">
        <el-avatar :src="parentPromoter.avatar" :size="avatarSize">
          {{ getInitial(parentPromoter) }}
        </el-avatar>
        <div class="node-info">
          <div class="node-name">{{ parentPromoter.name || '未知' }}</div>
          <div class="node-meta">
            <el-tag size="small" type="warning">上级</el-tag>
            <span class="node-phone">{{ parentPromoter.phone || '-' }}</span>
          </div>
        </div>
        <el-icon class="node-arrow" v-if="clickable"><ArrowRight /></el-icon>
      </div>
      <div class="tree-connector vertical"></div>
    </div>

    <!-- 当前推广员 -->
    <div class="tree-section current-section">
      <div class="section-label" v-if="showLabels">
        <el-icon><User /></el-icon>
        <span>当前推广员</span>
      </div>
      <div class="tree-node current-node" :class="{ clickable: clickable && currentPromoter }" @click="handleCurrentClick">
        <el-avatar :src="currentPromoter?.avatar" :size="currentAvatarSize">
          {{ getInitial(currentPromoter) }}
        </el-avatar>
        <div class="node-info">
          <div class="node-name">{{ currentPromoter?.name || '未知' }}</div>
          <div class="node-meta">
            <el-tag size="small" type="primary">当前</el-tag>
            <span class="node-phone">{{ currentPromoter?.phone || '-' }}</span>
            <el-tag v-if="currentPromoter?.level_name" size="small" type="info" class="level-tag">
              {{ currentPromoter.level_name }}
            </el-tag>
          </div>
        </div>
      </div>
    </div>

    <!-- 下级推广员 -->
    <div class="tree-section subordinate-section" v-if="subordinates.length > 0 || showEmptySubordinates">
      <div class="tree-connector vertical up" v-if="subordinates.length > 0"></div>
      <div class="section-label">
        <el-icon><Bottom /></el-icon>
        <span>下级推广员 ({{ subordinates.length }})</span>
      </div>
      
      <div class="subordinate-list" v-if="subordinates.length > 0">
        <div 
          class="tree-node subordinate-node" 
          v-for="sub in displayedSubordinates" 
          :key="sub.id"
          @click="handleNodeClick(sub)"
        >
          <el-avatar :src="sub.avatar" :size="subordinateAvatarSize">
            {{ getInitial(sub) }}
          </el-avatar>
          <div class="node-info">
            <div class="node-name">{{ sub.name || '未知' }}</div>
            <div class="node-meta">
              <el-tag size="small" type="success">下级</el-tag>
              <span class="node-phone">{{ sub.phone || '-' }}</span>
            </div>
          </div>
          <el-icon class="node-arrow" v-if="clickable"><ArrowRight /></el-icon>
        </div>
        
        <!-- 展开更多 -->
        <div class="show-more" v-if="subordinates.length > maxDisplayCount && !showAllSubordinates">
          <el-button link type="primary" @click="showAllSubordinates = true">
            展开更多 ({{ subordinates.length - maxDisplayCount }})
            <el-icon><ArrowDown /></el-icon>
          </el-button>
        </div>
        <div class="show-more" v-else-if="showAllSubordinates && subordinates.length > maxDisplayCount">
          <el-button link type="primary" @click="showAllSubordinates = false">
            收起
            <el-icon><ArrowUp /></el-icon>
          </el-button>
        </div>
      </div>
      
      <div class="empty-subordinates" v-else>
        <el-empty description="暂无下级推广员" :image-size="60" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { Top, Bottom, User, ArrowRight, ArrowDown, ArrowUp } from '@element-plus/icons-vue'

export interface PromoterNode {
  id: string
  name: string
  phone?: string
  avatar?: string
  level_name?: string
  status?: string
}

const props = withDefaults(defineProps<{
  currentPromoter?: PromoterNode | null
  parentPromoter?: PromoterNode | null
  subordinates?: PromoterNode[]
  clickable?: boolean
  showLabels?: boolean
  showEmptySubordinates?: boolean
  maxDisplayCount?: number
  avatarSize?: number
  currentAvatarSize?: number
  subordinateAvatarSize?: number
}>(), {
  subordinates: () => [],
  clickable: true,
  showLabels: true,
  showEmptySubordinates: true,
  maxDisplayCount: 5,
  avatarSize: 36,
  currentAvatarSize: 48,
  subordinateAvatarSize: 32
})

const emit = defineEmits<{
  (e: 'node-click', node: PromoterNode): void
  (e: 'current-click'): void
}>()

const showAllSubordinates = ref(false)

const displayedSubordinates = computed(() => {
  if (showAllSubordinates.value || props.subordinates.length <= props.maxDisplayCount) {
    return props.subordinates
  }
  return props.subordinates.slice(0, props.maxDisplayCount)
})

function getInitial(promoter?: PromoterNode | null): string {
  if (!promoter) return '?'
  return (promoter.name || '?')[0]
}

function handleNodeClick(node: PromoterNode) {
  if (props.clickable) {
    emit('node-click', node)
  }
}

function handleCurrentClick() {
  if (props.clickable && props.currentPromoter) {
    emit('current-click')
  }
}
</script>

<style scoped>
.promoter-tree {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px;
}

.tree-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
  max-width: 400px;
}

.section-label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
  margin-bottom: 12px;
}

.tree-node {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  background: var(--el-fill-color-light);
  border-radius: 8px;
  border: 2px solid transparent;
  width: 100%;
  transition: all 0.2s;
}

.tree-node.clickable:hover,
.tree-node:not(.current-node):hover {
  cursor: pointer;
  border-color: var(--el-color-primary-light-5);
  background: var(--el-color-primary-light-9);
}

.tree-node.current-node {
  background: var(--el-color-primary-light-9);
  border-color: var(--el-color-primary);
}

.tree-node.parent-node {
  background: var(--el-color-warning-light-9);
  border-color: var(--el-color-warning-light-5);
}

.tree-node.parent-node:hover {
  border-color: var(--el-color-warning);
}

.tree-node.subordinate-node {
  background: var(--el-color-success-light-9);
  border-color: var(--el-color-success-light-5);
  margin-bottom: 8px;
}

.tree-node.subordinate-node:hover {
  border-color: var(--el-color-success);
}

.node-info {
  flex: 1;
  min-width: 0;
}

.node-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.node-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
  flex-wrap: wrap;
}

.node-phone {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.level-tag {
  margin-left: auto;
}

.node-arrow {
  color: var(--el-text-color-placeholder);
  font-size: 14px;
}

.tree-connector {
  width: 2px;
  height: 24px;
  background: var(--el-border-color);
}

.tree-connector.up {
  margin-bottom: 12px;
}

.subordinate-section {
  margin-top: 16px;
}

.subordinate-list {
  width: 100%;
}

.show-more {
  text-align: center;
  margin-top: 8px;
}

.empty-subordinates {
  padding: 20px;
  width: 100%;
}

.parent-section {
  margin-bottom: 8px;
}

.current-section {
  margin-bottom: 8px;
}
</style>
