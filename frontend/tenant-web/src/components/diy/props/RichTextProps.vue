<template>
  <el-form label-position="top" size="small">
    <el-form-item label="内边距">
      <el-slider v-model="localProps.padding" :min="0" :max="30" show-input />
    </el-form-item>
    <el-form-item label="内容">
      <el-input
        v-model="localProps.content"
        type="textarea"
        :rows="8"
        placeholder="请输入HTML内容"
      />
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ modelValue: { content: string; padding: number } }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: any): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})
</script>
