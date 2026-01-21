<template>
  <div class="image-viewer">
    <div v-if="mediaList.length === 0" class="no-images">
      暂无图片
    </div>
    <div v-else class="image-grid">
      <div
        v-for="(media, index) in mediaList"
        :key="media.id || index"
        class="image-item"
        @click="handlePreview(index)"
      >
        <el-image
          :src="getImageSrc(media)"
          fit="cover"
          class="thumbnail"
          :preview-teleported="true"
          lazy
        >
          <template #error>
            <div class="image-error">
              <el-icon><Picture /></el-icon>
              <span>加载失败</span>
            </div>
          </template>
          <template #placeholder>
            <div class="image-loading">
              <el-icon class="is-loading"><Loading /></el-icon>
            </div>
          </template>
        </el-image>
        <div class="image-overlay">
          <el-icon><ZoomIn /></el-icon>
        </div>
      </div>
    </div>

    <!-- 灯箱预览 -->
    <el-image-viewer
      v-if="showViewer"
      :url-list="previewList"
      :initial-index="currentIndex"
      :teleported="true"
      @close="closeViewer"
    />
  </div>
</template>

<script setup lang="ts">
/**
 * 投诉图片查看器组件
 * 
 * 功能：
 * - 展示投诉图片缩略图
 * - 点击缩略图打开灯箱预览
 * - 支持图片懒加载
 * - 支持图片加载失败处理
 * 
 * Requirements: 2.2, 2.3, 15.3
 */

import { ref, computed } from 'vue'
import { Picture, Loading, ZoomIn } from '@element-plus/icons-vue'
import type { ComplaintMedia } from '@/api/complaint'

interface Props {
  mediaList: ComplaintMedia[]
  thumbnailSize?: number
}

const props = withDefaults(defineProps<Props>(), {
  thumbnailSize: 80
})

const showViewer = ref(false)
const currentIndex = ref(0)

// 获取图片源地址
function getImageSrc(media: ComplaintMedia): string {
  // 优先使用本地路径，如果没有则使用原始URL
  return media.local_path || media.media_url
}

// 预览图片列表
const previewList = computed(() => {
  return props.mediaList.map(media => getImageSrc(media))
})

// 打开预览
function handlePreview(index: number) {
  currentIndex.value = index
  showViewer.value = true
}

// 关闭预览
function closeViewer() {
  showViewer.value = false
}
</script>

<style scoped lang="scss">
.image-viewer {
  .no-images {
    color: #909399;
    font-size: 13px;
    padding: 12px;
    text-align: center;
    background: #f5f7fa;
    border-radius: 4px;
  }

  .image-grid {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .image-item {
    position: relative;
    width: v-bind('thumbnailSize + "px"');
    height: v-bind('thumbnailSize + "px"');
    border-radius: 4px;
    overflow: hidden;
    cursor: pointer;
    border: 1px solid #e4e7ed;
    transition: all 0.3s;

    &:hover {
      border-color: #409eff;
      box-shadow: 0 2px 8px rgba(64, 158, 255, 0.2);

      .image-overlay {
        opacity: 1;
      }
    }

    .thumbnail {
      width: 100%;
      height: 100%;
    }

    .image-overlay {
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      bottom: 0;
      background: rgba(0, 0, 0, 0.4);
      display: flex;
      align-items: center;
      justify-content: center;
      opacity: 0;
      transition: opacity 0.3s;

      .el-icon {
        font-size: 24px;
        color: #fff;
      }
    }

    .image-error {
      width: 100%;
      height: 100%;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      background: #f5f7fa;
      color: #909399;

      .el-icon {
        font-size: 24px;
        margin-bottom: 4px;
      }

      span {
        font-size: 12px;
      }
    }

    .image-loading {
      width: 100%;
      height: 100%;
      display: flex;
      align-items: center;
      justify-content: center;
      background: #f5f7fa;

      .el-icon {
        font-size: 24px;
        color: #909399;
      }
    }
  }
}
</style>
