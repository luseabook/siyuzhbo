<template>
  <view class="ali-player-container">
    <!-- #ifdef MP-WEIXIN -->
    <!-- 微信小程序使用 video 组件 + HLS 播放 -->
    <video
      v-if="hlsUrl"
      :id="playerId"
      :src="hlsUrl"
      :autoplay="autoplay"
      :muted="muted"
      :loop="loop"
      :controls="controls"
      :object-fit="objectFit"
      :poster="poster"
      :show-center-play-btn="showCenterPlayBtn"
      :enable-progress-gesture="enableProgressGesture"
      class="player-video"
      @play="onPlay"
      @pause="onPause"
      @ended="onEnded"
      @error="onError"
      @timeupdate="onTimeUpdate"
      @waiting="onWaiting"
      @loadedmetadata="onLoadedMetadata"
    />
    <!-- 无播放地址时的占位 -->
    <view v-else class="player-placeholder">
      <image v-if="poster" :src="poster" class="placeholder-poster" mode="aspectFill" />
      <view class="placeholder-content">
        <text class="placeholder-text">{{ placeholderText }}</text>
      </view>
    </view>
    <!-- #endif -->

    <!-- #ifdef H5 -->
    <!-- H5 使用阿里云 Web 播放器 -->
    <view :id="playerId" class="player-video"></view>
    <!-- #endif -->

    <!-- 加载中遮罩 -->
    <view v-if="loading" class="loading-overlay">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted, computed } from 'vue'

declare global {
  interface Window {
    Aliplayer?: any
  }
}

const props = defineProps<{
  // 播放地址（支持 RTMP、FLV、HLS）
  src?: string
  // 封面图
  poster?: string
  // 是否自动播放
  autoplay?: boolean
  // 是否静音
  muted?: boolean
  // 是否循环
  loop?: boolean
  // 是否显示控制条
  controls?: boolean
  // 小程序视频组件扩展
  showCenterPlayBtn?: boolean
  enableProgressGesture?: boolean
  // 填充模式
  objectFit?: 'contain' | 'fill' | 'cover'
  // 是否直播模式
  isLive?: boolean
  // 占位文字
  placeholderText?: string
}>()

const emit = defineEmits<{
  (e: 'play'): void
  (e: 'pause'): void
  (e: 'ended'): void
  (e: 'error', error: any): void
  (e: 'timeupdate', currentTime: number, duration: number): void
  (e: 'waiting'): void
  (e: 'ready'): void
}>()

const playerId = ref(`ali-player-${Date.now()}`)
const loading = ref(false)
const playerInstance = ref<any>(null)

// 将 RTMP/FLV 地址转换为 HLS 地址（小程序只支持 HLS）
const hlsUrl = computed(() => {
  if (!props.src) return ''
  
  let url = props.src
  
  // 如果已经是 HLS 地址，直接返回
  if (url.includes('.m3u8')) {
    return url
  }
  
  // RTMP 转 HLS
  if (url.startsWith('rtmp://')) {
    // rtmp://live.example.com/app/stream -> https://live.example.com/app/stream.m3u8
    url = url.replace('rtmp://', 'https://').replace(/\/([^/]+)$/, '/$1.m3u8')
  }
  
  // FLV 转 HLS
  if (url.includes('.flv')) {
    url = url.replace('.flv', '.m3u8')
  }
  
  // HTTP-FLV 转 HLS
  if (url.includes('/live/') && !url.includes('.m3u8')) {
    url = url.replace(/\?.*$/, '') + '.m3u8'
  }
  
  return url
})

// #ifdef H5
let Aliplayer: any = null

const initH5Player = async () => {
  if (!props.src) return
  
  loading.value = true
  
  try {
    // 动态加载阿里云播放器 SDK
    if (!window.Aliplayer) {
      await loadAliplayerSDK()
    }
    
    Aliplayer = window.Aliplayer
    
    // 销毁旧实例
    if (playerInstance.value) {
      playerInstance.value.dispose()
    }
    
    // 创建播放器实例
    playerInstance.value = new Aliplayer({
      id: playerId.value,
      source: props.src,
      width: '100%',
      height: '100%',
      autoplay: props.autoplay ?? true,
      isLive: props.isLive ?? true,
      rePlay: false,
      playsinline: true,
      preload: true,
      controlBarVisibility: props.controls ? 'hover' : 'never',
      useH5Prism: true,
      cover: props.poster,
      skinLayout: props.controls ? undefined : [],
    }, (player: any) => {
      loading.value = false
      emit('ready')
      
      player.on('play', () => emit('play'))
      player.on('pause', () => emit('pause'))
      player.on('ended', () => emit('ended'))
      player.on('error', (e: any) => emit('error', e))
      player.on('timeupdate', () => {
        emit('timeupdate', player.getCurrentTime(), player.getDuration())
      })
      player.on('waiting', () => emit('waiting'))
    })
  } catch (e) {
    console.error('Init H5 player error:', e)
    loading.value = false
    emit('error', e)
  }
}

const loadAliplayerSDK = (): Promise<void> => {
  return new Promise((resolve, reject) => {
    // 加载 CSS
    const link = document.createElement('link')
    link.rel = 'stylesheet'
    link.href = 'https://g.alicdn.com/de/prismplayer/2.15.2/skins/default/aliplayer-min.css'
    document.head.appendChild(link)
    
    // 加载 JS
    const script = document.createElement('script')
    script.src = 'https://g.alicdn.com/de/prismplayer/2.15.2/aliplayer-min.js'
    script.onload = () => resolve()
    script.onerror = () => reject(new Error('Failed to load Aliplayer SDK'))
    document.head.appendChild(script)
  })
}
// #endif

// 小程序事件处理
const onPlay = () => {
  loading.value = false
  emit('play')
}

const onPause = () => emit('pause')
const onEnded = () => emit('ended')
const onError = (e: any) => {
  loading.value = false
  console.error('Player error:', e)
  emit('error', e.detail || e)
}
const onTimeUpdate = (e: any) => {
  emit('timeupdate', e.detail.currentTime, e.detail.duration)
}
const onWaiting = () => {
  loading.value = true
  emit('waiting')
}
const onLoadedMetadata = () => {
  loading.value = false
  emit('ready')
}

// 暴露方法
const play = () => {
  // #ifdef H5
  playerInstance.value?.play()
  // #endif
  // #ifdef MP-WEIXIN
  const ctx = uni.createVideoContext(playerId.value)
  ctx?.play()
  // #endif
}

const pause = () => {
  // #ifdef H5
  playerInstance.value?.pause()
  // #endif
  // #ifdef MP-WEIXIN
  const ctx = uni.createVideoContext(playerId.value)
  ctx?.pause()
  // #endif
}

const stop = () => {
  // #ifdef H5
  playerInstance.value?.pause()
  playerInstance.value?.seek(0)
  // #endif
  // #ifdef MP-WEIXIN
  const ctx = uni.createVideoContext(playerId.value)
  ;(ctx as any)?.stop?.()
  // #endif
}

const setMuted = (muted: boolean) => {
  // #ifdef H5
  playerInstance.value?.setVolume(muted ? 0 : 1)
  // #endif
}

defineExpose({
  play,
  pause,
  stop,
  setMuted
})

// 监听 src 变化
watch(() => props.src, (newSrc) => {
  if (newSrc) {
    // #ifdef H5
    initH5Player()
    // #endif
  }
})

onMounted(() => {
  if (props.src) {
    // #ifdef H5
    initH5Player()
    // #endif
  }
})

onUnmounted(() => {
  // #ifdef H5
  if (playerInstance.value) {
    playerInstance.value.dispose()
    playerInstance.value = null
  }
  // #endif
})
</script>

<style scoped>
.ali-player-container {
  width: 100%;
  height: 100%;
  position: relative;
  background: #000;
}

.player-video {
  width: 100%;
  height: 100%;
}

.player-placeholder {
  width: 100%;
  height: 100%;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
}

.placeholder-poster {
  position: absolute;
  width: 100%;
  height: 100%;
  filter: blur(10rpx);
  opacity: 0.5;
}

.placeholder-content {
  position: relative;
  z-index: 1;
  text-align: center;
}

.placeholder-text {
  color: #fff;
  font-size: 28rpx;
}

.loading-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.5);
  z-index: 10;
}

.loading-spinner {
  width: 60rpx;
  height: 60rpx;
  border: 4rpx solid rgba(255, 255, 255, 0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.loading-text {
  color: #fff;
  font-size: 24rpx;
  margin-top: 16rpx;
}
</style>
