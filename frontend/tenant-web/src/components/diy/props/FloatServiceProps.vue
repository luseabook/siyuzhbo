<template>
  <div class="float-service-props">
    <el-form label-position="top" size="small">
      <el-divider content-position="left">客服设置</el-divider>

      <el-form-item label="显示位置">
        <el-radio-group v-model="localProps.position" @change="emitUpdate">
          <el-radio-button value="right-bottom">右下角</el-radio-button>
          <el-radio-button value="left-bottom">左下角</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="主题颜色">
        <el-color-picker v-model="localProps.themeColor" @change="emitUpdate" show-alpha />
      </el-form-item>

      <el-form-item label="客服类型">
        <el-radio-group v-model="localProps.serviceType" @change="emitUpdate">
          <el-radio-button value="chat">在线聊天</el-radio-button>
          <el-radio-button value="wechat">微信</el-radio-button>
          <el-radio-button value="phone">电话</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item :label="serviceLabel">
        <el-input v-model="localProps.serviceValue" :placeholder="servicePlaceholder" @input="emitUpdate" />
      </el-form-item>

      <el-divider content-position="left">按钮样式</el-divider>

      <el-form-item label="按钮文字">
        <el-input v-model="localProps.buttonText" placeholder="按钮文字" @input="emitUpdate" maxlength="4" />
      </el-form-item>

      <el-form-item label="显示文字">
        <el-switch v-model="localProps.showText" @change="emitUpdate" />
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import type { FloatServiceProps } from '../components/types'

const props = defineProps<{ modelValue: FloatServiceProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: FloatServiceProps): void }>()

const localProps = ref<FloatServiceProps>({ ...props.modelValue })

watch(() => props.modelValue, (val) => { localProps.value = { ...val } }, { deep: true })
function emitUpdate() { emit('update:modelValue', { ...localProps.value }) }

const serviceLabel = computed(() => {
  const map: Record<string, string> = { wechat: '微信号', phone: '联系电话', chat: '聊天链接' }
  return map[localProps.value.serviceType] || '客服值'
})

const servicePlaceholder = computed(() => {
  const map: Record<string, string> = { wechat: '输入微信号', phone: '输入手机号', chat: '输入客服链接' }
  return map[localProps.value.serviceType] || ''
})
</script>
