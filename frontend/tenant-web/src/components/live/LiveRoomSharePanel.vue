<template>
  <el-drawer
    v-model="visible"
    title="直播间分享"
    direction="rtl"
    size="500px"
    :before-close="handleClose"
  >
    <div class="share-panel" v-loading="loading">
      <!-- Room Info -->
      <div class="room-info" v-if="room">
        <el-image
          v-if="room.cover"
          :src="room.cover"
          fit="cover"
          class="room-cover"
        />
        <div class="room-details">
          <h3>{{ room.name }}</h3>
          <p class="room-status">
            <el-tag :type="getStatusType(room.status)" size="small">
              {{ getStatusLabel(room.status) }}
            </el-tag>
          </p>
        </div>
      </div>

      <el-divider />

      <!-- URL Scheme Section -->
      <div class="section">
        <h4>
          <el-icon><Link /></el-icon>
          小程序链接
        </h4>
        
        <div class="scheme-content" v-if="schemeInfo">
          <div class="scheme-item">
            <label>URL Scheme:</label>
            <div class="scheme-value">
              <el-input v-model="schemeInfo.scheme" readonly>
                <template #append>
                  <el-button @click="copyToClipboard(schemeInfo.scheme, 'URL Scheme')">
                    <el-icon><CopyDocument /></el-icon>
                  </el-button>
                </template>
              </el-input>
            </div>
          </div>
          
          <div class="scheme-item">
            <label>短链接:</label>
            <div class="scheme-value">
              <el-input v-model="schemeInfo.short_link" readonly>
                <template #append>
                  <el-button @click="copyToClipboard(schemeInfo.short_link, '短链接')">
                    <el-icon><CopyDocument /></el-icon>
                  </el-button>
                </template>
              </el-input>
            </div>
          </div>

          <div class="scheme-item" v-if="schemeInfo.short_code">
            <label>短码:</label>
            <div class="scheme-value">
              <el-input v-model="schemeInfo.short_code" readonly>
                <template #append>
                  <el-button @click="copyToClipboard(schemeInfo.short_code, '短码')">
                    <el-icon><CopyDocument /></el-icon>
                  </el-button>
                </template>
              </el-input>
            </div>
          </div>
        </div>

        <div class="scheme-actions">
          <el-button type="primary" @click="generateScheme" :loading="generatingScheme">
            {{ schemeInfo ? '重新生成' : '生成小程序码' }}
          </el-button>
        </div>
      </div>

      <el-divider />

      <!-- QR Code Section -->
      <div class="section">
        <h4>
          <el-icon><Grid /></el-icon>
          二维码
        </h4>
        
        <div class="qrcode-container">
          <div class="qrcode-wrapper" ref="qrcodeRef">
            <canvas ref="qrcodeCanvas"></canvas>
          </div>
          <div class="qrcode-actions">
            <el-button @click="downloadQRCode" :disabled="!schemeInfo">
              <el-icon><Download /></el-icon>
              下载二维码
            </el-button>
          </div>
        </div>
      </div>

      <el-divider />

      <!-- Share Poster Section -->
      <div class="section">
        <h4>
          <el-icon><Picture /></el-icon>
          分享海报
        </h4>
        
        <div class="poster-config">
          <el-form :model="posterConfig" label-width="80px" size="small">
            <el-form-item label="店铺名称">
              <el-input v-model="posterConfig.shopName" placeholder="请输入店铺名称" />
            </el-form-item>
            <el-form-item label="海报标题">
              <el-input v-model="posterConfig.title" placeholder="请输入海报标题" />
            </el-form-item>
            <el-form-item label="海报描述">
              <el-input v-model="posterConfig.description" placeholder="请输入海报描述" type="textarea" :rows="2" />
            </el-form-item>
          </el-form>
        </div>

        <div class="poster-preview">
          <div class="poster-canvas-wrapper" ref="posterRef">
            <canvas ref="posterCanvas" width="375" height="667"></canvas>
          </div>
        </div>

        <div class="poster-actions">
          <el-button type="primary" @click="generatePoster" :loading="generatingPoster">
            生成海报
          </el-button>
          <el-button @click="downloadPoster" :disabled="!posterGenerated">
            <el-icon><Download /></el-icon>
            下载海报
          </el-button>
        </div>
      </div>
    </div>
  </el-drawer>
</template>

<script setup lang="ts">
import { ref, reactive, watch, nextTick, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Link, CopyDocument, Grid, Download, Picture } from '@element-plus/icons-vue'
import {
  type LiveRoom,
  type LiveRoomStatus,
  type URLSchemeInfo,
  getLiveRoom,
  generateURLScheme,
  getURLScheme
} from '@/api/live'

const props = defineProps<{
  modelValue: boolean
  roomId: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

async function getQRCode() {
  return import('qrcode')
}

// Refs
const qrcodeRef = ref<HTMLDivElement>()
const qrcodeCanvas = ref<HTMLCanvasElement>()
const posterRef = ref<HTMLDivElement>()
const posterCanvas = ref<HTMLCanvasElement>()

// State
const visible = ref(props.modelValue)
const loading = ref(false)
const room = ref<LiveRoom | null>(null)
const schemeInfo = ref<URLSchemeInfo | null>(null)
const generatingScheme = ref(false)
const generatingPoster = ref(false)
const posterGenerated = ref(false)

// Poster config
const posterConfig = reactive({
  shopName: '',
  title: '',
  description: ''
})

// Watch props
watch(() => props.modelValue, (val) => {
  visible.value = val
  if (val && props.roomId) {
    loadRoomData()
  }
})

watch(visible, (val) => {
  emit('update:modelValue', val)
})

// Status helpers
function getStatusType(status: LiveRoomStatus): string {
  const map: Record<string, string> = {
    pending: 'info',
    live: 'success',
    pushing: 'warning',
    ended: 'danger'
  }
  return map[status] || 'info'
}

function getStatusLabel(status: LiveRoomStatus): string {
  const map: Record<string, string> = {
    pending: '未开始',
    live: '直播中',
    pushing: '推流中',
    ended: '已结束'
  }
  return map[status] || status
}

// Load room data
async function loadRoomData() {
  if (!props.roomId) return
  
  loading.value = true
  try {
    // Load room info
    room.value = await getLiveRoom(props.roomId)
    
    // Set default poster config
    posterConfig.title = room.value.name
    posterConfig.description = room.value.description || '精彩直播，不容错过！'
    
    // Try to get existing scheme
    try {
      const scheme = await getURLScheme(props.roomId)
      schemeInfo.value = scheme
      await nextTick()
      generateQRCode()
    } catch {
      // No existing scheme, that's ok
      schemeInfo.value = null
    }
  } catch (error) {
    ElMessage.error('加载直播间信息失败')
    console.error('Failed to load room:', error)
  } finally {
    loading.value = false
  }
}

// Generate URL scheme
async function generateScheme() {
  if (!props.roomId) return
  
  generatingScheme.value = true
  try {
    const scheme = await generateURLScheme(props.roomId, posterConfig.shopName || undefined)
    schemeInfo.value = scheme
    ElMessage.success('小程序码生成成功')
    await nextTick()
    generateQRCode()
  } catch (error) {
    ElMessage.error('生成小程序码失败')
    console.error('Failed to generate scheme:', error)
  } finally {
    generatingScheme.value = false
  }
}

// Generate QR code
async function generateQRCode() {
  if (!schemeInfo.value || !qrcodeCanvas.value) return
  
  try {
    const QRCode = await getQRCode()
    await QRCode.toCanvas(qrcodeCanvas.value, schemeInfo.value.scheme, {
      width: 200,
      margin: 2,
      color: {
        dark: '#000000',
        light: '#ffffff'
      }
    })
  } catch (error) {
    console.error('Failed to generate QR code:', error)
  }
}

// Download QR code
function downloadQRCode() {
  if (!qrcodeCanvas.value) return
  
  const link = document.createElement('a')
  link.download = `live-room-${props.roomId}-qrcode.png`
  link.href = qrcodeCanvas.value.toDataURL('image/png')
  link.click()
  ElMessage.success('二维码已下载')
}

// Generate poster
async function generatePoster() {
  if (!posterCanvas.value || !room.value) return
  
  generatingPoster.value = true
  try {
    const canvas = posterCanvas.value
    const ctx = canvas.getContext('2d')
    if (!ctx) return

    // Clear canvas
    ctx.fillStyle = '#ffffff'
    ctx.fillRect(0, 0, canvas.width, canvas.height)

    // Draw gradient background
    const gradient = ctx.createLinearGradient(0, 0, 0, canvas.height)
    gradient.addColorStop(0, '#667eea')
    gradient.addColorStop(1, '#764ba2')
    ctx.fillStyle = gradient
    ctx.fillRect(0, 0, canvas.width, 200)

    // Draw shop name
    ctx.fillStyle = '#ffffff'
    ctx.font = 'bold 18px Arial'
    ctx.textAlign = 'center'
    ctx.fillText(posterConfig.shopName || '直播间', canvas.width / 2, 40)

    // Draw room cover if available
    if (room.value.cover) {
      try {
        const img = new Image()
        img.crossOrigin = 'anonymous'
        await new Promise<void>((resolve, reject) => {
          img.onload = () => resolve()
          img.onerror = reject
          img.src = room.value!.cover!
        })
        
        // Draw cover image
        const coverWidth = 280
        const coverHeight = 160
        const coverX = (canvas.width - coverWidth) / 2
        const coverY = 60
        
        // Draw rounded rectangle clip
        ctx.save()
        roundRect(ctx, coverX, coverY, coverWidth, coverHeight, 8)
        ctx.clip()
        ctx.drawImage(img, coverX, coverY, coverWidth, coverHeight)
        ctx.restore()
      } catch {
        // Draw placeholder if image fails
        ctx.fillStyle = '#e0e0e0'
        roundRect(ctx, (canvas.width - 280) / 2, 60, 280, 160, 8)
        ctx.fill()
      }
    } else {
      // Draw placeholder
      ctx.fillStyle = 'rgba(255,255,255,0.2)'
      roundRect(ctx, (canvas.width - 280) / 2, 60, 280, 160, 8)
      ctx.fill()
    }

    // Draw title
    ctx.fillStyle = '#333333'
    ctx.font = 'bold 22px Arial'
    ctx.textAlign = 'center'
    const title = posterConfig.title || room.value.name
    ctx.fillText(truncateText(ctx, title, 320), canvas.width / 2, 260)

    // Draw description
    ctx.fillStyle = '#666666'
    ctx.font = '14px Arial'
    const desc = posterConfig.description || '精彩直播，不容错过！'
    const lines = wrapText(ctx, desc, 320)
    lines.slice(0, 3).forEach((line, index) => {
      ctx.fillText(line, canvas.width / 2, 290 + index * 22)
    })

    // Draw status tag
    const statusY = 360
    ctx.fillStyle = getStatusColor(room.value.status)
    roundRect(ctx, canvas.width / 2 - 40, statusY - 15, 80, 26, 13)
    ctx.fill()
    ctx.fillStyle = '#ffffff'
    ctx.font = '12px Arial'
    ctx.fillText(getStatusLabel(room.value.status), canvas.width / 2, statusY + 4)

    // Draw QR code area
    const qrY = 420
    ctx.fillStyle = '#f5f5f5'
    roundRect(ctx, (canvas.width - 160) / 2, qrY, 160, 160, 8)
    ctx.fill()

    // Draw QR code if scheme exists
    if (schemeInfo.value) {
      try {
        const qrDataUrl = await QRCode.toDataURL(schemeInfo.value.scheme, {
          width: 140,
          margin: 1
        })
        const qrImg = new Image()
        await new Promise<void>((resolve) => {
          qrImg.onload = () => resolve()
          qrImg.src = qrDataUrl
        })
        ctx.drawImage(qrImg, (canvas.width - 140) / 2, qrY + 10, 140, 140)
      } catch {
        ctx.fillStyle = '#999999'
        ctx.font = '12px Arial'
        ctx.fillText('请先生成小程序码', canvas.width / 2, qrY + 85)
      }
    } else {
      ctx.fillStyle = '#999999'
      ctx.font = '12px Arial'
      ctx.fillText('请先生成小程序码', canvas.width / 2, qrY + 85)
    }

    // Draw scan hint
    ctx.fillStyle = '#999999'
    ctx.font = '12px Arial'
    ctx.fillText('长按识别二维码进入直播间', canvas.width / 2, 610)

    // Draw footer
    ctx.fillStyle = '#e0e0e0'
    ctx.fillRect(0, canvas.height - 30, canvas.width, 30)
    ctx.fillStyle = '#999999'
    ctx.font = '10px Arial'
    ctx.fillText('扫码观看精彩直播', canvas.width / 2, canvas.height - 10)

    posterGenerated.value = true
    ElMessage.success('海报生成成功')
  } catch (error) {
    ElMessage.error('生成海报失败')
    console.error('Failed to generate poster:', error)
  } finally {
    generatingPoster.value = false
  }
}

// Download poster
function downloadPoster() {
  if (!posterCanvas.value) return
  
  const link = document.createElement('a')
  link.download = `live-room-${props.roomId}-poster.png`
  link.href = posterCanvas.value.toDataURL('image/png')
  link.click()
  ElMessage.success('海报已下载')
}

// Copy to clipboard
async function copyToClipboard(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success(`${label}已复制到剪贴板`)
  } catch {
    // Fallback for older browsers
    const textarea = document.createElement('textarea')
    textarea.value = text
    document.body.appendChild(textarea)
    textarea.select()
    document.execCommand('copy')
    document.body.removeChild(textarea)
    ElMessage.success(`${label}已复制到剪贴板`)
  }
}

// Helper functions
function roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.lineTo(x + w - r, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + r)
  ctx.lineTo(x + w, y + h - r)
  ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h)
  ctx.lineTo(x + r, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - r)
  ctx.lineTo(x, y + r)
  ctx.quadraticCurveTo(x, y, x + r, y)
  ctx.closePath()
}

function truncateText(ctx: CanvasRenderingContext2D, text: string, maxWidth: number): string {
  if (ctx.measureText(text).width <= maxWidth) return text
  let truncated = text
  while (ctx.measureText(truncated + '...').width > maxWidth && truncated.length > 0) {
    truncated = truncated.slice(0, -1)
  }
  return truncated + '...'
}

function wrapText(ctx: CanvasRenderingContext2D, text: string, maxWidth: number): string[] {
  const lines: string[] = []
  let currentLine = ''
  
  for (const char of text) {
    const testLine = currentLine + char
    if (ctx.measureText(testLine).width > maxWidth) {
      lines.push(currentLine)
      currentLine = char
    } else {
      currentLine = testLine
    }
  }
  if (currentLine) lines.push(currentLine)
  
  return lines
}

function getStatusColor(status: LiveRoomStatus): string {
  const map: Record<string, string> = {
    pending: '#909399',
    live: '#67c23a',
    pushing: '#e6a23c',
    ended: '#f56c6c'
  }
  return map[status] || '#909399'
}

function handleClose() {
  visible.value = false
}

// Initialize
onMounted(() => {
  if (props.modelValue && props.roomId) {
    loadRoomData()
  }
})
</script>

<style scoped>
.share-panel {
  padding: 0 20px 20px;
}

.room-info {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px;
  background: #f5f7fa;
  border-radius: 8px;
}

.room-cover {
  width: 80px;
  height: 45px;
  border-radius: 4px;
  object-fit: cover;
}

.room-details h3 {
  margin: 0 0 8px;
  font-size: 16px;
  color: #303133;
}

.room-status {
  margin: 0;
}

.section {
  margin-bottom: 20px;
}

.section h4 {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 16px;
  font-size: 15px;
  color: #303133;
}

.scheme-content {
  margin-bottom: 16px;
}

.scheme-item {
  margin-bottom: 12px;
}

.scheme-item label {
  display: block;
  margin-bottom: 4px;
  font-size: 13px;
  color: #606266;
}

.scheme-value {
  display: flex;
  gap: 8px;
}

.scheme-actions {
  display: flex;
  gap: 12px;
}

.qrcode-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}

.qrcode-wrapper {
  padding: 16px;
  background: #ffffff;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
}

.qrcode-wrapper canvas {
  display: block;
}

.qrcode-actions {
  display: flex;
  gap: 12px;
}

.poster-config {
  margin-bottom: 16px;
  padding: 16px;
  background: #f5f7fa;
  border-radius: 8px;
}

.poster-preview {
  display: flex;
  justify-content: center;
  margin-bottom: 16px;
}

.poster-canvas-wrapper {
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.poster-canvas-wrapper canvas {
  display: block;
}

.poster-actions {
  display: flex;
  justify-content: center;
  gap: 12px;
}
</style>
