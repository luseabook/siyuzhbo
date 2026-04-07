<template>
  <div class="ranking-props">
    <el-form label-position="top" size="small">
      <el-divider content-position="left">排行榜配置</el-divider>

      <el-form-item label="标题">
        <el-input v-model="localProps.title" placeholder="排行榜标题" @input="emitUpdate" />
      </el-form-item>

      <el-form-item label="排行类型">
        <el-radio-group v-model="localProps.rankType" @change="emitUpdate">
          <el-radio-button value="hot">热销</el-radio-button>
          <el-radio-button value="new">新品</el-radio-button>
          <el-radio-button value="price">高价</el-radio-button>
          <el-radio-button value="rating">好评</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="显示数量">
        <el-input-number v-model="localProps.limit" :min="3" :max="10" @change="emitUpdate" />
      </el-form-item>

      <el-divider content-position="left">样式设置</el-divider>

      <el-form-item label="主题颜色">
        <el-color-picker v-model="localProps.themeColor" @change="emitUpdate" show-alpha />
      </el-form-item>

      <el-form-item label="卡片风格">
        <el-radio-group v-model="localProps.cardStyle" @change="emitUpdate">
          <el-radio-button value="shadow">阴影</el-radio-button>
          <el-radio-button value="border">边框</el-radio-button>
          <el-radio-button value="none">无</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="显示排名序号">
        <el-switch v-model="localProps.showIndex" @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="显示TOP标签">
        <el-switch v-model="localProps.showBadge" @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="显示价格">
        <el-switch v-model="localProps.showPrice" @change="emitUpdate" />
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import type { RankingProps } from '../components/types'

const props = defineProps<{ modelValue: RankingProps }>()
const emit = defineEmits<{
  (e: 'update:modelValue', value: RankingProps): void
}>()

const localProps = ref<RankingProps>({ ...props.modelValue })

watch(() => props.modelValue, (val) => {
  localProps.value = { ...val }
}, { deep: true })

function emitUpdate() {
  emit('update:modelValue', { ...localProps.value })
}
</script>
