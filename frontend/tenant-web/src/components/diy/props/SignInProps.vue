<template>
  <div class="signin-props">
    <el-form label-position="top" size="small">
      <el-divider content-position="left">签到设置</el-divider>

      <el-form-item label="标题">
        <el-input v-model="localProps.title" placeholder="签到标题" @input="emitUpdate" />
      </el-form-item>

      <el-form-item label="主题色">
        <el-color-picker v-model="localProps.themeColor" @change="emitUpdate" show-alpha />
      </el-form-item>

      <el-form-item label="预览已签到天数">
        <el-input-number v-model="localProps.signedDays" :min="0" :max="7" @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="显示积分">
        <el-switch v-model="localProps.showPoints" @change="emitUpdate" />
      </el-form-item>

      <el-divider content-position="left">连签奖励</el-divider>

      <div class="reward-list">
        <div v-for="(day, index) in localProps.rewardDays" :key="index" class="reward-item">
          <el-input-number v-model="localProps.rewardDays[index]" :min="1" :max="365" size="small" @change="emitUpdate" />
          <span class="reward-label">天</span>
          <el-button :icon="Delete" circle size="small" @click="removeReward(index)" />
        </div>
      </div>
      <el-button type="primary" plain size="small" @click="addReward" :disabled="localProps.rewardDays.length >= 6">
        + 添加奖励节点
      </el-button>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Delete } from '@element-plus/icons-vue'
import type { SignInProps } from '../components/types'

const props = defineProps<{ modelValue: SignInProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: SignInProps): void }>()

const localProps = ref<SignInProps>({ ...props.modelValue })

watch(() => props.modelValue, (val) => { localProps.value = { ...val } }, { deep: true })

function emitUpdate() { emit('update:modelValue', { ...localProps.value }) }
function addReward() { localProps.value.rewardDays.push(7); emitUpdate() }
function removeReward(index: number) { localProps.value.rewardDays.splice(index, 1); emitUpdate() }
</script>

<style scoped lang="scss">
.reward-list { display: flex; flex-direction: column; gap: 8px; margin-bottom: 12px; }
.reward-item { display: flex; align-items: center; gap: 6px; }
.reward-label { font-size: 12px; color: #999; }
</style>
