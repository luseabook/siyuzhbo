<template>
  <div class="live-player" ref="playerContainer">
    <!-- 阿里云播放器容器 (用于RTS) -->
    <div v-show="useAliPlayer" id="ali-player-container" ref="aliPlayerContainer" class="ali-player-container"></div>
    
    <!-- 原生video元素 (用于HLS/FLV) -->
    <video
      v-show="!useAliPlayer"
      ref="videoRef"
      class="video-element"
      :muted="muted"
      autoplay
      playsinline
    ></video>
    
    <!-- 加载状态 -->
    <div v-if="loading" class="player-overlay loading">
      <el-icon class="is-loading" :size="48"><Loading /></el-icon>
      <p>正在加载直播流...</p>
    </div>
    
    <!-- 错误状态 -->
    <div v-else-if="error" class="player-overlay error">
      <el-icon :size="48"><VideoCamera /></el-icon>
      <p>{{ errorMessage }}</p>
      <el-button type="primary" size="small" @click="retry">重试</el-button>
    </div>
    
    <!-- 未开播状态 -->
    <div v-else-if="!isLive" class="player-overlay offline">
      <el-icon :size="64"><VideoCamera /></el-icon>
      <p>直播未开始</p>
      <p class="sub-text">等待主播开播...</p>
    </div>
    
    <!-- 控制栏 (非阿里云播放器时显示) -->
    <div v-if="!useAliPlayer && !loading && !error && isLive && isPlaying" class="player-controls">
      <div class="controls-left">
        <el-button circle size="small" @click="toggleMute">
          <el-icon>
            <Mute v-if="muted" />
            <Microphone v-else />
          </el-icon>
        </el-button>
      </div>
      <div class="controls-center">
        <span class="live-badge">● LIVE</span>
      </div>
      <div class="controls-right">
        <el-button circle size="small" @click="toggleFullscreen">
          <el-icon><FullScreen /></el-icon>
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { Loading, VideoCamera, Mute, Microphone, FullScreen } from '@element-plus/icons-vue'

const props = defineProps<{
  playUrl?: string
  rtsUrl?: string  // RTS 播放地址
  isLive?: boolean
}>()

const emit = defineEmits<{
  (e: 'error', error: Error): void
  (e: 'playing'): void
  (e: 'ended'): void
}>()

const videoRef = ref<HTMLVideoElement | null>(null)
const aliPlayerContainer = ref<HTMLDivElement | null>(null)
const playerContainer = ref<HTMLDivElement | null>(null)
const loading = ref(false)
const error = ref(false)
const errorMessage = ref('')
const muted = ref(true)
const isPlaying = ref(false)
const useAliPlayer = ref(false)

let hlsPlayer: any = null
let flvPlayer: any = null
let aliPlayer: any = null
let aliPlayerScriptLoaded = false

// 加载阿里云播放器SDK
async function loadAliPlayerSDK(): Promise<void> {
  if (aliPlayerScriptLoaded && (window as any).Aliplayer) {
    return Promise.resolve()
  }

  return new Promise((resolve, reject) => {
    // 加载CSS
    if (!document.getElementById('aliplayer-css')) {
      const link = document.createElement('link')
      link.id = 'aliplayer-css'
      link.rel = 'stylesheet'
      link.href = 'https://g.alicdn.com/de/prismplayer/2.15.2/skins/default/aliplayer-min.css'
      document.head.appendChild(link)
    }

    // 加载 Aliplayer SDK (内置支持RTS)
    if (document.getElementById('aliplayer-sdk')) {
      if ((window as any).Aliplayer) {
        aliPlayerScriptLoaded = true
        resolve()
      }
      return
    }

    const script = document.createElement('script')
    script.id = 'aliplayer-sdk'
    script.src = 'https://g.alicdn.com/de/prismplayer/2.15.2/aliplayer-min.js'
    script.onload = () => {
      aliPlayerScriptLoaded = true
      resolve()
    }
    script.onerror = () => reject(new Error('加载阿里云播放器SDK失败'))
    document.head.appendChild(script)
  })
}

// 初始化播放器
async function initPlayer() {
  // 优先使用 RTS，其次 FLV，最后 HLS
  const rtsUrl = props.rtsUrl
  const hlsUrl = props.playUrl

  if (!rtsUrl && !hlsUrl) return

  loading.value = true
  error.value = false
  isPlaying.value = false

  try {
    // 销毁旧播放器
    destroyPlayer()

    // 如果有 RTS 地址且以 artc:// 开头，使用阿里云播放器
    if (rtsUrl && rtsUrl.startsWith('artc://')) {
      await initRtsPlayer(rtsUrl, hlsUrl)
    } else if (hlsUrl) {
      // 默认使用 HLS（兼容性好）
      useAliPlayer.value = false
      await initHlsPlayer(hlsUrl)
    }
  } catch (e) {
    handleError(e as Error)
  }
}

// RTS 播放器 (阿里云超低延时) - 按官方文档实现
async function initRtsPlayer(rtsUrl: string, fallbackUrl?: string) {
  try {
    await loadAliPlayerSDK()

    useAliPlayer.value = true

    // 等待DOM更新
    await new Promise((resolve) => setTimeout(resolve, 100))

    if (!aliPlayerContainer.value) {
      throw new Error('播放器容器未就绪')
    }

    const Aliplayer = (window as any).Aliplayer

    aliPlayer = new Aliplayer(
      {
        id: 'ali-player-container',
        source: rtsUrl, // RTS 地址 artc://
        isLive: true,
        autoplay: true,
        width: '100%',
        height: '100%',
        // RTS 降级配置
        rtsFallbackSource: fallbackUrl, // HLS 降级地址
        skinLayout: [
          { name: 'bigPlayButton', align: 'cc' },
          { name: 'H5Loading', align: 'cc' },
          { name: 'errorDisplay', align: 'tlabs', x: 0, y: 0 },
          { name: 'infoDisplay' },
          {
            name: 'controlBar',
            align: 'blabs',
            x: 0,
            y: 0,
            children: [
              { name: 'liveDisplay', align: 'tlabs', x: 15, y: 6 },
              { name: 'fullScreenButton', align: 'tr', x: 10, y: 10 },
              { name: 'volume', align: 'tr', x: 5, y: 10 },
            ],
          },
        ],
      },
      function (player: any) {
        console.log('Aliplayer created')
      }
    )

    // RTS 拉流成功
    aliPlayer.on('rtsTraceId', (event: any) => {
      console.log('RTS TraceId:', event.paramData)
    })

    // RTS 降级事件
    aliPlayer.on('rtsFallback', (event: any) => {
      console.log('RTS Fallback:', event.paramData)
    })

    aliPlayer.on('ready', () => {
      loading.value = false
      isPlaying.value = true
      emit('playing')
    })

    aliPlayer.on('play', () => {
      loading.value = false
      isPlaying.value = true
      emit('playing')
    })

    aliPlayer.on('error', (e: any) => {
      console.error('Aliplayer error:', e)
      handleError(new Error('播放失败'))
    })

    aliPlayer.on('ended', () => {
      emit('ended')
    })
  } catch (e) {
    console.error('RTS init failed:', e)
    // 降级到 HLS
    useAliPlayer.value = false
    if (fallbackUrl) {
      await initHlsPlayer(fallbackUrl)
    } else {
      throw e
    }
  }
}

// HLS 播放器
async function initHlsPlayer(url: string) {
  try {
    const Hls = (await import('hls.js')).default
    
    if (Hls.isSupported()) {
      hlsPlayer = new Hls({
        enableWorker: true,
        lowLatencyMode: true,
        backBufferLength: 90,
      })
      
      hlsPlayer.loadSource(url)
      hlsPlayer.attachMedia(videoRef.value!)
      
      hlsPlayer.on(Hls.Events.MANIFEST_PARSED, async () => {
        try {
          await videoRef.value!.play()
          loading.value = false
          isPlaying.value = true
          emit('playing')
        } catch (e) {
          // 自动播放被阻止，静音后重试
          muted.value = true
          videoRef.value!.muted = true
          await videoRef.value!.play()
          loading.value = false
          isPlaying.value = true
          emit('playing')
        }
      })
      
      hlsPlayer.on(Hls.Events.ERROR, (_event: any, data: any) => {
        if (data.fatal) {
          switch (data.type) {
            case Hls.ErrorTypes.NETWORK_ERROR:
              console.error('HLS network error, trying to recover...')
              hlsPlayer.startLoad()
              break
            case Hls.ErrorTypes.MEDIA_ERROR:
              console.error('HLS media error, trying to recover...')
              hlsPlayer.recoverMediaError()
              break
            default:
              handleError(new Error(`HLS播放错误: ${data.details}`))
              break
          }
        }
      })
    } else if (videoRef.value!.canPlayType('application/vnd.apple.mpegurl')) {
      // Safari 原生支持 HLS
      await initNativePlayer(url)
    } else {
      throw new Error('您的浏览器不支持HLS播放')
    }
  } catch (e) {
    throw e
  }
}

// FLV 播放器
async function initFlvPlayer(url: string) {
  try {
    const flvjs = (await import('flv.js')).default
    
    if (!flvjs.isSupported()) {
      throw new Error('您的浏览器不支持FLV播放')
    }
    
    flvPlayer = flvjs.createPlayer({
      type: 'flv',
      url: url,
      isLive: true,
      hasAudio: true,
      hasVideo: true,
      cors: true,
    }, {
      enableWorker: true,
      enableStashBuffer: false,
      stashInitialSize: 128,
    })
    
    flvPlayer.attachMediaElement(videoRef.value!)
    flvPlayer.load()
    
    flvPlayer.on(flvjs.Events.ERROR, (errorType: string, errorDetail: string) => {
      console.error('FLV Error:', errorType, errorDetail)
      handleError(new Error(`FLV播放错误: ${errorDetail}`))
    })
    
    // 监听视频元素的 canplay 事件
    return new Promise<void>((resolve, reject) => {
      const video = videoRef.value!
      
      const onCanPlay = async () => {
        video.removeEventListener('canplay', onCanPlay)
        video.removeEventListener('error', onError)
        try {
          await video.play()
          loading.value = false
          isPlaying.value = true
          emit('playing')
          resolve()
        } catch (e) {
          // 自动播放被阻止，静音后重试
          muted.value = true
          video.muted = true
          try {
            await video.play()
            loading.value = false
            isPlaying.value = true
            emit('playing')
            resolve()
          } catch (e2) {
            reject(e2)
          }
        }
      }
      
      const onError = () => {
        video.removeEventListener('canplay', onCanPlay)
        video.removeEventListener('error', onError)
        reject(new Error('FLV视频加载失败'))
      }
      
      video.addEventListener('canplay', onCanPlay)
      video.addEventListener('error', onError)
      
      // 超时处理
      setTimeout(() => {
        video.removeEventListener('canplay', onCanPlay)
        video.removeEventListener('error', onError)
        reject(new Error('FLV加载超时'))
      }, 15000)
    })
  } catch (e) {
    throw e
  }
}

// 原生播放器
async function initNativePlayer(url: string) {
  if (!videoRef.value) return
  
  videoRef.value.src = url
  
  try {
    await videoRef.value.play()
    loading.value = false
    isPlaying.value = true
    emit('playing')
  } catch (e) {
    muted.value = true
    videoRef.value.muted = true
    await videoRef.value.play()
    loading.value = false
    isPlaying.value = true
    emit('playing')
  }
}

// 处理错误
function handleError(e: Error) {
  console.error('Player error:', e)
  loading.value = false
  error.value = true
  errorMessage.value = e.message || '播放失败'
  emit('error', e)
}

// 销毁阿里云播放器
function destroyAliPlayer() {
  if (aliPlayer) {
    try {
      aliPlayer.dispose()
    } catch (e) {
      console.error('Error destroying Ali player:', e)
    }
    aliPlayer = null
  }
}

// 销毁播放器
function destroyPlayer() {
  destroyAliPlayer()
  
  if (hlsPlayer) {
    try {
      hlsPlayer.destroy()
    } catch (e) {
      console.error('Error destroying HLS player:', e)
    }
    hlsPlayer = null
  }
  
  if (flvPlayer) {
    try {
      flvPlayer.pause()
      flvPlayer.unload()
      flvPlayer.detachMediaElement()
      flvPlayer.destroy()
    } catch (e) {
      console.error('Error destroying FLV player:', e)
    }
    flvPlayer = null
  }
  
  if (videoRef.value) {
    videoRef.value.src = ''
  }
  
  isPlaying.value = false
  useAliPlayer.value = false
}

// 重试
function retry() {
  initPlayer()
}

// 切换静音
function toggleMute() {
  muted.value = !muted.value
  if (videoRef.value) {
    videoRef.value.muted = muted.value
  }
  if (aliPlayer) {
    if (muted.value) {
      aliPlayer.mute()
    } else {
      aliPlayer.unmute()
    }
  }
}

// 切换全屏
function toggleFullscreen() {
  if (!playerContainer.value) return
  
  if (document.fullscreenElement) {
    document.exitFullscreen()
  } else {
    playerContainer.value.requestFullscreen()
  }
}

// 监听播放地址变化
watch([() => props.playUrl, () => props.rtsUrl], () => {
  if (props.rtsUrl || props.playUrl) {
    initPlayer()
  } else {
    destroyPlayer()
  }
})

// 监听直播状态变化
watch(() => props.isLive, (live) => {
  if (live && (props.rtsUrl || props.playUrl)) {
    initPlayer()
  } else if (!live) {
    destroyPlayer()
  }
})

onMounted(() => {
  if (props.isLive && (props.rtsUrl || props.playUrl)) {
    initPlayer()
  }
})

onUnmounted(() => {
  destroyPlayer()
})

defineExpose({
  retry,
  destroy: destroyPlayer,
})
</script>

<style scoped>
.live-player {
  position: relative;
  width: 100%;
  height: 100%;
  background: #000;
  border-radius: 8px;
  overflow: hidden;
}

.video-element,
.ali-player-container {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.ali-player-container {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
}

.ali-player-container :deep(.prism-player) {
  width: 100% !important;
  height: 100% !important;
}

.player-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.8);
  color: #fff;
  z-index: 10;
}

.player-overlay p {
  margin: 12px 0 0;
  font-size: 14px;
}

.player-overlay .sub-text {
  font-size: 12px;
  color: #8b949e;
  margin-top: 4px;
}

.player-overlay.loading .el-icon {
  color: #58a6ff;
}

.player-overlay.error .el-icon {
  color: #f85149;
}

.player-overlay.offline .el-icon {
  color: #484f58;
}

.player-controls {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: linear-gradient(transparent, rgba(0, 0, 0, 0.7));
  opacity: 0;
  transition: opacity 0.3s;
  z-index: 5;
}

.live-player:hover .player-controls {
  opacity: 1;
}

.controls-left,
.controls-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.controls-center {
  display: flex;
  align-items: center;
}

.live-badge {
  background: #f85149;
  color: #fff;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 600;
}

.player-controls .el-button {
  background: rgba(255, 255, 255, 0.2);
  border: none;
  color: #fff;
}

.player-controls .el-button:hover {
  background: rgba(255, 255, 255, 0.3);
}
</style>
