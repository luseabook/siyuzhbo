<template>
  <el-drawer
    v-model="visible"
    title="直播间功能配置"
    size="600px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div v-loading="loading" class="config-panel">
      <el-tabs v-model="activeTab">
        <!-- 功能开关 -->
        <el-tab-pane label="功能开关" name="features">
          <div class="feature-section">
            <h4 class="section-title">互动功能</h4>
            <div class="feature-grid">
              <div class="feature-item">
                <span class="feature-label">弹幕表情</span>
                <el-switch v-model="features.enable_emoji" />
              </div>
              <div class="feature-item">
                <span class="feature-label">进入消息</span>
                <el-switch v-model="features.enable_enter_message" />
              </div>
              <div class="feature-item">
                <span class="feature-label">订单消息</span>
                <el-switch v-model="features.enable_order_message" />
              </div>
              <div class="feature-item">
                <span class="feature-label">分享功能</span>
                <el-switch v-model="features.enable_share" />
              </div>
              <div class="feature-item">
                <span class="feature-label">点赞功能</span>
                <el-switch v-model="features.enable_like" />
              </div>
              <div class="feature-item">
                <span class="feature-label">连麦功能</span>
                <el-switch v-model="features.enable_co_host" />
              </div>
            </div>
          </div>

          <el-divider />

          <div class="feature-section">
            <h4 class="section-title">订单消息样式</h4>
            <div class="feature-grid">
              <div class="feature-item">
                <span class="feature-label">显示头像</span>
                <el-switch v-model="features.show_order_avatar" />
              </div>
              <div class="feature-item">
                <span class="feature-label">显示昵称</span>
                <el-switch v-model="features.show_order_nickname" />
              </div>
              <div class="feature-item">
                <span class="feature-label">显示数量</span>
                <el-switch v-model="features.show_order_quantity" />
              </div>
            </div>
          </div>

          <el-divider />

          <div class="feature-section">
            <h4 class="section-title">其他功能</h4>
            <div class="feature-grid">
              <div class="feature-item">
                <span class="feature-label">跑马灯</span>
                <el-switch v-model="features.enable_marquee" />
              </div>
              <div class="feature-item">
                <span class="feature-label">签到功能</span>
                <el-switch v-model="features.enable_sign_in" />
              </div>
              <div class="feature-item">
                <span class="feature-label">防挂机</span>
                <el-switch v-model="features.enable_anti_idle" />
              </div>
            </div>
          </div>

          <div class="action-buttons">
            <el-button type="primary" @click="saveFeatures" :loading="savingFeatures">
              保存功能配置
            </el-button>
          </div>
        </el-tab-pane>

        <!-- 跑马灯配置 -->
        <el-tab-pane label="跑马灯" name="marquee">
          <el-form :model="marquee" label-width="100px" class="config-form">
            <el-form-item label="跑马灯内容">
              <el-input
                v-model="marquee.content"
                type="textarea"
                :rows="3"
                placeholder="请输入跑马灯显示内容"
                maxlength="200"
                show-word-limit
              />
            </el-form-item>

            <el-form-item label="滚动速度">
              <el-slider
                v-model="marquee.speed"
                :min="1"
                :max="10"
                :step="1"
                show-stops
                :marks="speedMarks"
              />
              <div class="slider-tip">数值越大，滚动越快</div>
            </el-form-item>

            <el-form-item label="显示位置">
              <el-radio-group v-model="marquee.position">
                <el-radio value="top">顶部</el-radio>
                <el-radio value="middle">中部</el-radio>
                <el-radio value="bottom">底部</el-radio>
              </el-radio-group>
            </el-form-item>

            <el-form-item label="文字颜色">
              <el-color-picker v-model="marquee.color" show-alpha />
              <span class="color-preview" :style="{ color: marquee.color }">预览文字</span>
            </el-form-item>

            <el-form-item label="预览效果">
              <div class="marquee-preview" :style="{ backgroundColor: '#1a1a1a' }">
                <div
                  class="marquee-text"
                  :style="{
                    color: marquee.color,
                    animationDuration: `${11 - marquee.speed}s`
                  }"
                >
                  {{ marquee.content || '跑马灯预览内容' }}
                </div>
              </div>
            </el-form-item>
          </el-form>

          <div class="action-buttons">
            <el-button type="primary" @click="saveMarquee" :loading="savingMarquee">
              保存跑马灯配置
            </el-button>
          </div>
        </el-tab-pane>

        <!-- 签到配置 -->
        <el-tab-pane label="签到设置" name="signIn">
          <el-form :model="signIn" label-width="100px" class="config-form">
            <el-form-item label="签到时间">
              <el-time-picker
                v-model="signIn.start_time"
                placeholder="开始时间"
                format="HH:mm"
                value-format="HH:mm:ss"
                style="width: 45%"
              />
              <span class="time-separator">至</span>
              <el-time-picker
                v-model="signIn.end_time"
                placeholder="结束时间"
                format="HH:mm"
                value-format="HH:mm:ss"
                style="width: 45%"
              />
            </el-form-item>

            <el-form-item label="奖励类型">
              <el-radio-group v-model="signIn.reward_type">
                <el-radio value="points">积分</el-radio>
                <el-radio value="coupon">优惠券</el-radio>
                <el-radio value="balance">余额</el-radio>
              </el-radio-group>
            </el-form-item>

            <el-form-item label="奖励数值">
              <el-input-number
                v-model="signIn.reward_value"
                :min="0"
                :max="10000"
                :precision="signIn.reward_type === 'balance' ? 2 : 0"
              />
              <span class="unit-text">
                {{ signIn.reward_type === 'points' ? '积分' : signIn.reward_type === 'coupon' ? '张' : '元' }}
              </span>
            </el-form-item>

            <el-alert
              type="info"
              :closable="false"
              show-icon
              style="margin-top: 20px"
            >
              <template #title>
                签到功能说明
              </template>
              <p>1. 用户在签到时间内进入直播间可进行签到</p>
              <p>2. 每个用户每场直播只能签到一次</p>
              <p>3. 签到成功后自动发放对应奖励</p>
            </el-alert>
          </el-form>

          <div class="action-buttons">
            <el-button type="primary" @click="saveSignIn" :loading="savingSignIn">
              保存签到配置
            </el-button>
          </div>
        </el-tab-pane>

        <!-- 敏感词配置 -->
        <el-tab-pane label="敏感词" name="sensitiveWords">
          <div class="sensitive-words-section">
            <div class="section-header">
              <span class="section-desc">设置敏感词后，用户发送的弹幕将自动过滤或替换敏感词</span>
            </div>

            <div class="add-word-area">
              <el-input
                v-model="newWord"
                placeholder="输入敏感词，按回车添加"
                @keyup.enter="addSensitiveWord"
                clearable
              >
                <template #append>
                  <el-button @click="addSensitiveWord">添加</el-button>
                </template>
              </el-input>
            </div>

            <div class="batch-import">
              <el-button size="small" @click="showBatchImport = true">
                <el-icon><Upload /></el-icon>
                批量导入
              </el-button>
              <el-button size="small" @click="clearAllWords" type="danger" plain>
                <el-icon><Delete /></el-icon>
                清空全部
              </el-button>
            </div>

            <div class="words-list">
              <el-tag
                v-for="(word, index) in sensitiveWords"
                :key="index"
                closable
                @close="removeSensitiveWord(index)"
                class="word-tag"
              >
                {{ word }}
              </el-tag>
              <el-empty v-if="sensitiveWords.length === 0" description="暂无敏感词" :image-size="80" />
            </div>

            <div class="words-count">
              共 {{ sensitiveWords.length }} 个敏感词
            </div>
          </div>

          <div class="action-buttons">
            <el-button type="primary" @click="saveSensitiveWords" :loading="savingSensitiveWords">
              保存敏感词配置
            </el-button>
          </div>

          <!-- 批量导入弹窗 -->
          <el-dialog
            v-model="showBatchImport"
            title="批量导入敏感词"
            width="500px"
            append-to-body
          >
            <el-input
              v-model="batchImportText"
              type="textarea"
              :rows="10"
              placeholder="请输入敏感词，每行一个"
            />
            <template #footer>
              <el-button @click="showBatchImport = false">取消</el-button>
              <el-button type="primary" @click="handleBatchImport">导入</el-button>
            </template>
          </el-dialog>
        </el-tab-pane>
      </el-tabs>
    </div>
  </el-drawer>
</template>


<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Upload, Delete } from '@element-plus/icons-vue'
import {
  type LiveRoom,
  type LiveRoomFeatures,
  type LiveRoomMarquee,
  type LiveRoomSignIn,
  getLiveRoom,
  updateRoomFeatures,
  updateRoomMarquee,
  updateRoomSignIn,
  updateSensitiveWords
} from '@/api/live'

// Props
const props = defineProps<{
  modelValue: boolean
  roomId: string
}>()

// Emits
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'success'): void
}>()

// Computed
const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

// Refs
const activeTab = ref('features')
const loading = ref(false)
const savingFeatures = ref(false)
const savingMarquee = ref(false)
const savingSignIn = ref(false)
const savingSensitiveWords = ref(false)
const newWord = ref('')
const showBatchImport = ref(false)
const batchImportText = ref('')

// Default features
const defaultFeatures: LiveRoomFeatures = {
  enable_emoji: true,
  enable_enter_message: true,
  enable_order_message: true,
  enable_share: true,
  enable_like: true,
  enable_co_host: false,
  show_order_avatar: true,
  show_order_nickname: true,
  show_order_quantity: true,
  enable_marquee: false,
  enable_sign_in: false,
  enable_anti_idle: false
}

// Default marquee
const defaultMarquee: LiveRoomMarquee = {
  content: '',
  speed: 5,
  position: 'top',
  color: '#ffffff'
}

// Default sign in
const defaultSignIn: LiveRoomSignIn = {
  start_time: '',
  end_time: '',
  reward_type: 'points',
  reward_value: 10
}

// Reactive data
const features = reactive<LiveRoomFeatures>({ ...defaultFeatures })
const marquee = reactive<LiveRoomMarquee>({ ...defaultMarquee })
const signIn = reactive<LiveRoomSignIn>({ ...defaultSignIn })
const sensitiveWords = ref<string[]>([])

// Speed marks for slider
const speedMarks = {
  1: '慢',
  5: '中',
  10: '快'
}

// Load room configuration
async function loadRoomConfig() {
  if (!props.roomId) return
  
  loading.value = true
  try {
    const room = await getLiveRoom(props.roomId)
    
    // Load features
    if (room.features) {
      Object.assign(features, room.features)
    }
    
    // Load marquee
    if (room.marquee) {
      Object.assign(marquee, room.marquee)
    }
    
    // Load sign in
    if (room.sign_in) {
      Object.assign(signIn, room.sign_in)
    }
    
    // Load sensitive words
    sensitiveWords.value = room.sensitive_words || []
  } catch (error) {
    ElMessage.error('加载直播间配置失败')
    console.error('Failed to load room config:', error)
  } finally {
    loading.value = false
  }
}

// Save features
async function saveFeatures() {
  savingFeatures.value = true
  try {
    await updateRoomFeatures(props.roomId, features)
    ElMessage.success('功能配置保存成功')
    emit('success')
  } catch (error) {
    ElMessage.error('功能配置保存失败')
    console.error('Failed to save features:', error)
  } finally {
    savingFeatures.value = false
  }
}

// Save marquee
async function saveMarquee() {
  savingMarquee.value = true
  try {
    await updateRoomMarquee(props.roomId, marquee)
    ElMessage.success('跑马灯配置保存成功')
    emit('success')
  } catch (error) {
    ElMessage.error('跑马灯配置保存失败')
    console.error('Failed to save marquee:', error)
  } finally {
    savingMarquee.value = false
  }
}

// Save sign in
async function saveSignIn() {
  savingSignIn.value = true
  try {
    await updateRoomSignIn(props.roomId, signIn)
    ElMessage.success('签到配置保存成功')
    emit('success')
  } catch (error) {
    ElMessage.error('签到配置保存失败')
    console.error('Failed to save sign in:', error)
  } finally {
    savingSignIn.value = false
  }
}

// Save sensitive words
async function saveSensitiveWords() {
  savingSensitiveWords.value = true
  try {
    await updateSensitiveWords(props.roomId, sensitiveWords.value)
    ElMessage.success('敏感词配置保存成功')
    emit('success')
  } catch (error) {
    ElMessage.error('敏感词配置保存失败')
    console.error('Failed to save sensitive words:', error)
  } finally {
    savingSensitiveWords.value = false
  }
}

// Add sensitive word
function addSensitiveWord() {
  const word = newWord.value.trim()
  if (!word) {
    ElMessage.warning('请输入敏感词')
    return
  }
  if (sensitiveWords.value.includes(word)) {
    ElMessage.warning('该敏感词已存在')
    return
  }
  sensitiveWords.value.push(word)
  newWord.value = ''
}

// Remove sensitive word
function removeSensitiveWord(index: number) {
  sensitiveWords.value.splice(index, 1)
}

// Clear all words
async function clearAllWords() {
  if (sensitiveWords.value.length === 0) return
  
  try {
    await ElMessageBox.confirm('确定要清空所有敏感词吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    sensitiveWords.value = []
  } catch {
    // User cancelled
  }
}

// Batch import
function handleBatchImport() {
  const text = batchImportText.value.trim()
  if (!text) {
    ElMessage.warning('请输入敏感词')
    return
  }
  
  const words = text.split('\n')
    .map(w => w.trim())
    .filter(w => w && !sensitiveWords.value.includes(w))
  
  if (words.length === 0) {
    ElMessage.warning('没有新的敏感词可导入')
    return
  }
  
  sensitiveWords.value.push(...words)
  ElMessage.success(`成功导入 ${words.length} 个敏感词`)
  showBatchImport.value = false
  batchImportText.value = ''
}

// Close handler
function handleClose() {
  visible.value = false
}

// Reset data
function resetData() {
  Object.assign(features, defaultFeatures)
  Object.assign(marquee, defaultMarquee)
  Object.assign(signIn, defaultSignIn)
  sensitiveWords.value = []
  activeTab.value = 'features'
  newWord.value = ''
  batchImportText.value = ''
}

// Watch for dialog open
watch(() => props.modelValue, (val) => {
  if (val && props.roomId) {
    loadRoomConfig()
  } else if (!val) {
    resetData()
  }
})
</script>


<style scoped>
.config-panel {
  padding: 0 10px;
}

.feature-section {
  margin-bottom: 20px;
}

.section-title {
  font-size: 14px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 16px;
  padding-left: 10px;
  border-left: 3px solid #409eff;
}

.feature-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
}

.feature-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  background: #f5f7fa;
  border-radius: 8px;
}

.feature-label {
  font-size: 14px;
  color: #606266;
}

.config-form {
  padding: 10px 0;
}

.slider-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 8px;
}

.color-preview {
  margin-left: 16px;
  font-size: 14px;
}

.marquee-preview {
  width: 100%;
  height: 40px;
  border-radius: 8px;
  overflow: hidden;
  position: relative;
}

.marquee-text {
  position: absolute;
  white-space: nowrap;
  animation: marquee linear infinite;
  line-height: 40px;
  font-size: 14px;
}

@keyframes marquee {
  0% {
    transform: translateX(100%);
  }
  100% {
    transform: translateX(-100%);
  }
}

.time-separator {
  margin: 0 10px;
  color: #909399;
}

.unit-text {
  margin-left: 10px;
  color: #606266;
}

.sensitive-words-section {
  padding: 10px 0;
}

.section-header {
  margin-bottom: 16px;
}

.section-desc {
  font-size: 14px;
  color: #909399;
}

.add-word-area {
  margin-bottom: 16px;
}

.batch-import {
  display: flex;
  gap: 10px;
  margin-bottom: 16px;
}

.words-list {
  min-height: 150px;
  max-height: 300px;
  overflow-y: auto;
  padding: 16px;
  background: #f5f7fa;
  border-radius: 8px;
  margin-bottom: 10px;
}

.word-tag {
  margin: 4px;
}

.words-count {
  font-size: 12px;
  color: #909399;
  text-align: right;
}

.action-buttons {
  margin-top: 24px;
  padding-top: 16px;
  border-top: 1px solid #ebeef5;
  display: flex;
  justify-content: flex-end;
}

:deep(.el-tabs__content) {
  padding: 10px 0;
}

:deep(.el-alert__content) {
  p {
    margin: 4px 0;
    font-size: 12px;
    color: #909399;
  }
}

:deep(.el-slider__marks-text) {
  font-size: 12px;
}
</style>
