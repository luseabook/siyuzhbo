<template>
  <div class="title-preview" :style="titleContainerStyle">
    <span
      class="title-text"
      :style="{
        fontSize: props.fontSize + 'px',
        fontWeight: props.fontWeight,
        color: props.color
      }"
    >
      {{ props.text || '标题文字' }}
    </span>
    <span v-if="props.showMore" class="more-link">{{ props.moreText || '查看更多' }} &gt;</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { CSSProperties } from 'vue'

const { props } = defineProps<{
  props: {
    text: string
    fontSize: number
    fontWeight: string
    color: string
    align: string
    showMore: boolean
    moreText: string
    moreLink: string
  }
}>()

const titleContainerStyle = computed<CSSProperties>(() => ({
  textAlign: props.align as CSSProperties['textAlign'],
}))
</script>

<style scoped lang="scss">
.title-preview {
  padding: 12px 15px;
  background: #fff;
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.more-link {
  font-size: 12px;
  color: #999;
}
</style>
