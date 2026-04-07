<template>
  <div class="newsroll-props">
    <el-form label-position="top" size="small">
      <el-divider content-position="left">滚动播报</el-divider>

      <el-form-item label="播报类型">
        <el-radio-group v-model="localProps.rollType" @change="emitUpdate">
          <el-radio-button value="buying">购买播报</el-radio-button>
          <el-radio-button value="custom">自定义</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="滚动速度 (ms)">
        <el-slider v-model="localProps.speed" :min="1000" :max="8000" :step="500" show-input @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="背景色">
        <el-color-picker v-model="localProps.bgColor" @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="文字色">
        <el-color-picker v-model="localProps.textColor" @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="显示图标">
        <el-switch v-model="localProps.showIcon" @change="emitUpdate" />
      </el-form-item>

      <el-divider v-if="localProps.rollType === 'custom'" content-position="left">自定义消息</el-divider>

      <template v-if="localProps.rollType === 'custom'">
        <div class="msg-list">
          <div v-for="(item, index) in localProps.items" :key="index" class="msg-item">
            <el-input v-model="item.text" placeholder="消息文字" @input="emitUpdate" />
            <el-button :icon="Delete" circle size="small" @click="removeMsg(index)" :disabled="localProps.items.length <= 1" />
          </div>
        </div>
        <el-button type="primary" plain size="small" @click="addMsg" :disabled="localProps.items.length >= 10">
          + 添加消息
        </el-button>
      </template>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Delete } from '@element-plus/icons-vue'
import type { NewsRollProps } from '../components/types'

const props = defineProps<{ modelValue: NewsRollProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: NewsRollProps): void }>()

const localProps = ref<NewsRollProps>({ ...props.modelValue })

watch(() => props.modelValue, (val) => { localProps.value = { ...val } }, { deep: true })

function emitUpdate() { emit('update:modelValue', { ...localProps.value }) }
function addMsg() {
  localProps.value.items.push({ text: '新消息', link: { type: 'none', value: '' } })
  emitUpdate()
}
function removeMsg(index: number) { localProps.value.items.splice(index, 1); emitUpdate() }
</script>

<style scoped lang="scss">
.msg-list { display: flex; flex-direction: column; gap: 8px; margin-bottom: 12px; }
.msg-item { display: flex; align-items: center; gap: 6px; }
</style>
