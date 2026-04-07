<template>
  <div class="hotspot-preview" :style="wrapperStyle">
    <div class="hotspot-container" :style="containerStyle">
      <!-- 底图 -->
      <div class="hotspot-image" :style="imageStyle">
        <div v-if="!props.image" class="image-placeholder">
          <svg viewBox="0 0 24 24" width="32" height="32">
            <path fill="#ccc" d="M21 3H3a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h18a2 2 0 0 0 2-2V5a2 2 0 0 0-2-2zm0 16H3V5h18v14zM8.5 13.5l2.5 3 3.5-4.5 4.5 6H5l3.5-5z"/>
          </svg>
          <span>请上传底图</span>
        </div>
        <img v-else :src="props.image" alt="热区底图" class="base-image" />
      </div>
      <!-- 热区标注 -->
      <div
        v-for="(area, index) in displayAreas"
        :key="index"
        class="hotspot-area"
        :style="areaStyle(area)"
      >
        <div class="area-index">{{ index + 1 }}</div>
        <div v-if="area.tooltip" class="area-tooltip">{{ area.tooltip }}</div>
      </div>
    </div>
    <!-- 热区数量提示 -->
    <div class="area-count" v-if="displayAreas.length > 0">
      共 {{ displayAreas.length }} 个热区
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { HotspotProps, HotspotArea } from '../components/types'

const { props } = defineProps<{ props: HotspotProps }>()

const displayAreas = computed<HotspotArea[]>(() => {
  return props.areas || []
})

const wrapperStyle = computed(() => ({
  marginTop: `${props.marginTop || 0}px`,
  marginBottom: `${props.marginBottom || 0}px`
}))

const containerStyle = computed(() => ({
  borderRadius: `${props.borderRadius || 0}px`,
  overflow: 'hidden' as const
}))

const imageStyle = computed(() => ({
  height: `${props.imageHeight || 200}px`
}))

function areaStyle(area: HotspotArea) {
  return {
    left: `${area.left}%`,
    top: `${area.top}%`,
    width: `${area.width}%`,
    height: `${area.height}%`
  }
}
</script>

<style scoped lang="scss">
.hotspot-preview {
  padding: 10px;
}
.hotspot-container {
  position: relative;
  background: #f5f5f5;
}
.hotspot-image {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #f0f0f0 0%, #e8e8e8 100%);
  .image-placeholder {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    color: #ccc;
    font-size: 12px;
  }
  .base-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }
}
.hotspot-area {
  position: absolute;
  border: 2px dashed rgba(24, 144, 255, 0.6);
  background: rgba(24, 144, 255, 0.1);
  cursor: pointer;
  transition: all 0.2s;
  &:hover {
    border-color: #1890ff;
    background: rgba(24, 144, 255, 0.2);
    .area-tooltip { opacity: 1; transform: translateX(-50%) translateY(0); }
  }
}
.area-index {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #1890ff;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 10px;
  font-weight: 600;
}
.area-tooltip {
  position: absolute;
  bottom: calc(100% + 4px);
  left: 50%;
  transform: translateX(-50%) translateY(4px);
  background: rgba(0,0,0,0.75);
  color: #fff;
  font-size: 10px;
  padding: 2px 8px;
  border-radius: 4px;
  white-space: nowrap;
  opacity: 0;
  transition: all 0.2s;
  pointer-events: none;
}
.area-count {
  text-align: center;
  color: #999;
  font-size: 11px;
  padding: 6px 0 2px;
}
</style>
