<template>
  <div class="hotspot-props">
    <el-form label-position="top" size="small">
      <el-divider content-position="left">底图设置</el-divider>

      <el-form-item label="底图">
        <div class="image-upload-area">
          <div v-if="localProps.image" class="image-preview">
            <img :src="localProps.image" alt="底图" />
            <el-button class="remove-btn" type="danger" circle size="small" :icon="Delete" @click="removeImage" />
          </div>
          <div v-else class="upload-placeholder" @click="triggerUpload">
            <el-icon :size="24"><Plus /></el-icon>
            <span>上传底图</span>
          </div>
          <input ref="fileInput" type="file" accept="image/*" style="display:none" @change="handleFileChange" />
        </div>
      </el-form-item>

      <el-form-item label="底图高度">
        <el-slider v-model="localProps.imageHeight" :min="100" :max="600" :step="10" show-input @change="emitUpdate" />
      </el-form-item>

      <el-form-item label="圆角">
        <el-slider v-model="localProps.borderRadius" :min="0" :max="24" @change="emitUpdate" />
      </el-form-item>

      <el-divider content-position="left">热区管理</el-divider>

      <div class="area-list">
        <div v-for="(area, index) in localProps.areas" :key="index" class="area-item">
          <div class="area-header">
            <span class="area-index">热区 {{ index + 1 }}</span>
            <el-button :icon="Delete" circle size="small" type="danger" plain @click="removeArea(index)" />
          </div>
          <div class="area-position">
            <div class="pos-row">
              <el-input-number v-model="area.left" :min="0" :max="100" size="small" @change="emitUpdate" />
              <span class="pos-label">左%</span>
              <el-input-number v-model="area.top" :min="0" :max="100" size="small" @change="emitUpdate" />
              <span class="pos-label">上%</span>
            </div>
            <div class="pos-row">
              <el-input-number v-model="area.width" :min="5" :max="100" size="small" @change="emitUpdate" />
              <span class="pos-label">宽%</span>
              <el-input-number v-model="area.height" :min="5" :max="100" size="small" @change="emitUpdate" />
              <span class="pos-label">高%</span>
            </div>
          </div>
          <el-input v-model="area.tooltip" placeholder="提示文字（可选）" size="small" @input="emitUpdate" style="margin-top: 6px" />
          <div class="area-link">
            <span class="link-label">跳转类型</span>
            <el-select v-model="area.link.type" size="small" @change="emitUpdate" style="width: 100%">
              <el-option label="无跳转" value="none" />
              <el-option label="商品" value="product" />
              <el-option label="分类" value="category" />
              <el-option label="页面" value="page" />
              <el-option label="直播间" value="live" />
              <el-option label="外部链接" value="url" />
            </el-select>
            <el-input
              v-if="area.link.type !== 'none'"
              v-model="area.link.value"
              :placeholder="getLinkPlaceholder(area.link.type)"
              size="small"
              @input="emitUpdate"
              style="margin-top: 4px"
            />
          </div>
        </div>
      </div>

      <el-button type="primary" plain size="small" @click="addArea" style="width: 100%; margin-top: 8px">
        <el-icon><Plus /></el-icon> 添加热区
      </el-button>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Delete, Plus } from '@element-plus/icons-vue'
import type { HotspotProps } from '../components/types'

const props = defineProps<{ modelValue: HotspotProps }>()
const emit = defineEmits<{
  (e: 'update:modelValue', value: HotspotProps): void
}>()

const fileInput = ref<HTMLInputElement | null>(null)
const localProps = ref<HotspotProps>({ ...props.modelValue, areas: [...(props.modelValue.areas || [])] })

watch(() => props.modelValue, (val) => {
  localProps.value = { ...val, areas: [...(val.areas || [])] }
}, { deep: true })

function emitUpdate() {
  emit('update:modelValue', { ...localProps.value })
}

function addArea() {
  localProps.value.areas.push({
    left: 10,
    top: 10,
    width: 30,
    height: 30,
    link: { type: 'none', value: '' }
  })
  emitUpdate()
}

function removeArea(index: number) {
  localProps.value.areas.splice(index, 1)
  emitUpdate()
}

function triggerUpload() {
  fileInput.value?.click()
}

function handleFileChange(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (file) {
    // In a real implementation, we'd upload to server. For now use local URL.
    const reader = new FileReader()
    reader.onload = (e) => {
      localProps.value.image = e.target?.result as string
      emitUpdate()
    }
    reader.readAsDataURL(file)
  }
}

function removeImage() {
  localProps.value.image = ''
  emitUpdate()
}

function getLinkPlaceholder(type: string): string {
  const placeholders: Record<string, string> = {
    product: '输入商品ID',
    category: '输入分类ID',
    page: '输入页面路径',
    live: '输入直播间ID',
    url: '输入完整链接'
  }
  return placeholders[type] || ''
}
</script>

<style scoped lang="scss">
.image-upload-area {
  width: 100%;
}
.image-preview {
  position: relative;
  border-radius: 8px;
  overflow: hidden;
  img { width: 100%; display: block; }
  .remove-btn { position: absolute; top: 4px; right: 4px; }
}
.upload-placeholder {
  width: 100%;
  height: 120px;
  border: 2px dashed #ddd;
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  color: #999;
  cursor: pointer;
  transition: border-color 0.2s;
  &:hover { border-color: #1890ff; color: #1890ff; }
}
.area-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 8px;
}
.area-item {
  border: 1px solid #eee;
  border-radius: 8px;
  padding: 10px;
  background: #fafafa;
}
.area-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
  .area-index { font-size: 13px; font-weight: 500; color: #333; }
}
.area-position {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.pos-row {
  display: flex;
  align-items: center;
  gap: 4px;
  :deep(.el-input-number) { width: 80px; }
}
.pos-label {
  font-size: 11px;
  color: #999;
  width: 24px;
}
.area-link {
  margin-top: 8px;
  .link-label { font-size: 12px; color: #666; margin-bottom: 4px; display: block; }
}
</style>
