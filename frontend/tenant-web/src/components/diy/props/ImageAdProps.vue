<template>
  <el-form label-position="top" size="small">
    <el-form-item label="布局方式">
      <el-select v-model="localProps.layout" style="width: 100%">
        <el-option label="单图" value="single" />
        <el-option label="一行两个" value="row2" />
        <el-option label="一行三个" value="row3" />
        <el-option label="一行四个" value="row4" />
        <el-option label="左一右二" value="left1right2" />
      </el-select>
    </el-form-item>
    <el-form-item label="图片间距">
      <el-slider v-model="localProps.gap" :min="0" :max="20" show-input />
    </el-form-item>
    <el-form-item label="圆角大小">
      <el-slider v-model="localProps.borderRadius" :min="0" :max="20" show-input />
    </el-form-item>
    <el-form-item label="图片列表">
      <div class="image-list">
        <div v-for="(img, index) in localProps.images" :key="index" class="image-item">
          <el-input v-model="img.url" placeholder="图片URL" />
          <el-select v-model="img.linkType" placeholder="链接类型" style="margin-top: 8px">
            <el-option label="无链接" value="none" />
            <el-option label="商品" value="product" />
            <el-option label="分类" value="category" />
            <el-option label="外部链接" value="url" />
          </el-select>
          <el-button type="danger" text size="small" @click="removeImage(index)">删除</el-button>
        </div>
        <el-button type="primary" plain @click="addImage">
          <el-icon><Plus /></el-icon> 添加图片
        </el-button>
      </div>
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import type { ImageAdProps } from '@/api/diy'

const props = defineProps<{ modelValue: ImageAdProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: ImageAdProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

function addImage() {
  localProps.value.images.push({ url: '', link: '', linkType: 'none', linkValue: '' })
}

function removeImage(index: number) {
  localProps.value.images.splice(index, 1)
}
</script>

<style scoped lang="scss">
.image-list { width: 100%; }
.image-item {
  padding: 12px;
  background: #f5f5f5;
  border-radius: 6px;
  margin-bottom: 10px;
}
</style>
