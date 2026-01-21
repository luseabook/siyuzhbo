<template>
  <div class="video-preview" :style="containerStyle">
    <div 
      class="video-container" 
      :style="videoContainerStyle"
      @click="togglePlay"
    >
      <!-- 视频元素 -->
      <video
        v-if="props.videoUrl"
        ref="videoRef"
        :src="props.videoUrl"
        :poster="props.coverImage"
        :autoplay="props.autoplay"
        :loop="props.loop"
        :muted="props.muted"
        :controls="props.showControls"
        playsinline
        webkit-playsinline
        class="video-player"
        @play="isPlaying = true"
        @pause="isPlaying = false"
        @ended="isPlaying = false"
      />
      
      <!-- 封面图（无视频URL时显示） -->
      <div v-else class="video-placeholder">
        <img v-if="props.coverImage" :src="props.coverImage" alt="视频封面" />
        <div v-else class="placeholder-content">
          <el-icon :size="48"><VideoPlay /></el-icon>
          <span>请配置视频地址</span>
        </div>
      </div>
      
      <!-- 播放按钮覆盖层 -->
      <div 
        v-if="props.showPlayButton && props.videoUrl && !isPlaying && !props.showControls" 
        class="play-overlay"
      >
        <div class="play-btn">
          <el-icon :size="48"><VideoPlay /></el-icon>
        </div>
      </div>
      
      <!-- 静音指示器 -->
      <div v-if="props.muted && props.videoUrl && isPlaying" class="muted-indicator">
        <el-icon><Mute /></el-icon>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { VideoPlay, Mute } from '@element-plus/icons-vue'
import type { VideoProps } from '../components/types'

const props = defineProps<{ props: VideoProps }>()

const videoRef = ref<HTMLVideoElement | null>(null)
const isPlaying = ref(false)

// 容器样式
const containerStyle = computed(() => ({
  marginTop: `${props.props.marginTop || 0}px`,
  marginBottom: `${props.props.marginBottom || 0}px`,
  marginLeft: `${props.props.marginLeft || 0}px`,
  marginRight: `${props.props.marginRight || 0}px`,
  backgroundColor: props.props.backgroundColor || 'transparent',
  backgroundImage: props.props.backgroundImage ? `url(${props.props.backgroundImage})` : 'none'
}))

// 视频容器样式
const videoContainerStyle = computed(() => {
  const aspectRatioMap: Record<string, string> = {
    '16:9': '56.25%',
    '4:3': '75%',
    '1:1': '100%',
    '9:16': '177.78%'
  }
  
  return {
    paddingBottom: aspectRatioMap[props.props.aspectRatio] || '56.25%',
    borderRadius: `${props.props.borderRadius || 0}px`
  }
})

function togglePlay() {
  if (!videoRef.value || props.props.showControls) return
  
  if (isPlaying.value) {
    videoRef.value.pause()
  } else {
    videoRef.value.play()
  }
}
</script>

<style scoped lang="scss">
.video-preview {
  padding: 0;
}

.video-container {
  position: relative;
  width: 100%;
  height: 0;
  overflow: hidden;
  background: #000;
  cursor: pointer;
}

.video-player {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.video-placeholder {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f5f5;
  
  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  
  .placeholder-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12px;
    color: #999;
    
    span {
      font-size: 14px;
    }
  }
}

.play-overlay {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.3);
  
  .play-btn {
    width: 64px;
    height: 64px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(255, 255, 255, 0.9);
    border-radius: 50%;
    color: #e93323;
    transition: transform 0.2s;
    
    &:hover {
      transform: scale(1.1);
    }
  }
}

.muted-indicator {
  position: absolute;
  top: 12px;
  right: 12px;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.5);
  border-radius: 50%;
  color: #fff;
  font-size: 16px;
}
</style>
