<template>
  <div class="userinfo-props">
    <el-form label-position="top" size="small">
      <el-divider content-position="left">背景设置</el-divider>

      <el-form-item label="背景类型">
        <el-radio-group v-model="localProps.bgType" @change="emitUpdate">
          <el-radio-button value="color">纯色</el-radio-button>
          <el-radio-button value="gradient">渐变</el-radio-button>
          <el-radio-button value="image">图片</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item v-if="localProps.bgType === 'color'" label="背景色">
        <el-color-picker v-model="localProps.bgColor" @change="emitUpdate" show-alpha />
      </el-form-item>

      <template v-if="localProps.bgType === 'gradient'">
        <el-form-item label="渐变起始色">
          <el-color-picker v-model="localProps.gradientStart" @change="emitUpdate" show-alpha />
        </el-form-item>
        <el-form-item label="渐变结束色">
          <el-color-picker v-model="localProps.gradientEnd" @change="emitUpdate" show-alpha />
        </el-form-item>
      </template>

      <el-form-item v-if="localProps.bgType === 'image'" label="背景图">
        <el-input v-model="localProps.bgImage" placeholder="输入背景图URL" @input="emitUpdate" />
      </el-form-item>

      <el-divider content-position="left">显示内容</el-divider>

      <el-form-item label="显示等级">
        <el-switch v-model="localProps.showLevel" @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="显示积分">
        <el-switch v-model="localProps.showPoints" @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="显示余额">
        <el-switch v-model="localProps.showBalance" @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="显示优惠券">
        <el-switch v-model="localProps.showCoupon" @change="emitUpdate" />
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import type { UserInfoProps } from '../components/types'

const props = defineProps<{ modelValue: UserInfoProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: UserInfoProps): void }>()

const localProps = ref<UserInfoProps>({ ...props.modelValue })

watch(() => props.modelValue, (val) => { localProps.value = { ...val } }, { deep: true })
function emitUpdate() { emit('update:modelValue', { ...localProps.value }) }
</script>
