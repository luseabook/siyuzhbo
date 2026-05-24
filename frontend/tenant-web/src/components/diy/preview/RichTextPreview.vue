<template>
  <div class="rich-text-preview" :style="{ padding: props.padding + 'px' }">
    <div class="content" v-html="props.content || '<p>请输入内容</p>'"></div>
  </div>
</template>

<script setup lang="ts">
const { props } = defineProps<{ props: { content: string; padding: number } }>()
</script>

<style scoped lang="scss">
.rich-text-preview {
  background: #fff;
}
.content {
  font-size: 14px;
  line-height: 1.6;
  color: #333;
  :deep(img) {
    max-width: 100%;
  }
}
</style>
