<template>
  <view class="invite-page">
    <!-- 海报区域 -->
    <view class="poster-wrapper">
      <view class="poster" id="poster">
        <view class="poster-header">
          <image :src="userInfo.avatar || '/static/default-avatar.png'" class="poster-avatar" />
          <text class="poster-name">{{ userInfo.nickname || '推广达人' }}</text>
          <text class="poster-desc">邀请您一起赚钱</text>
        </view>
        <view class="poster-body">
          <view class="qrcode-area">
            <image v-if="qrcodeUrl" :src="qrcodeUrl" class="qrcode-img" />
            <view v-else class="qrcode-placeholder">
              <text>加载中...</text>
            </view>
          </view>
          <text class="scan-tip">长按识别二维码</text>
        </view>
        <view class="poster-footer">
          <text class="invite-code">邀请码：{{ inviteCode || '--' }}</text>
        </view>
      </view>
    </view>

    <!-- 操作区 -->
    <view class="action-area">
      <view class="stat-row">
        <view class="stat-card">
          <text class="stat-value">{{ inviteCount }}</text>
          <text class="stat-label">已邀请</text>
        </view>
        <view class="stat-card">
          <text class="stat-value">¥{{ totalReward }}</text>
          <text class="stat-label">邀请奖励</text>
        </view>
      </view>

      <view class="btn-group">
        <button class="btn-save" @click="savePoster">保存海报</button>
        <button class="btn-share" open-type="share">分享给好友</button>
      </view>

      <view class="invite-link" @click="copyLink">
        <text class="link-label">专属链接：</text>
        <text class="link-text">{{ shareLink || '生成中...' }}</text>
        <text class="copy-btn">复制</text>
      </view>
    </view>

    <!-- 邀请记录 -->
    <view class="invite-records">
      <text class="section-title">邀请记录</text>
      <view v-if="records.length === 0" class="empty">
        <text>暂无邀请记录</text>
      </view>
      <view v-for="item in records" :key="item.id" class="record-item">
        <image :src="item.avatar || '/static/default-avatar.png'" class="record-avatar" />
        <view class="record-info">
          <text class="record-name">{{ item.nickname }}</text>
          <text class="record-time">{{ item.joinTime }}</text>
        </view>
        <text class="record-reward" v-if="item.reward">+¥{{ item.reward }}</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useUserStore } from '../../../store/user'
import { getShareLink, generatePoster, getTeamList } from '../../../api/distribution'

const userStore = useUserStore()
const userInfo = ref<any>({})
const qrcodeUrl = ref('')
const inviteCode = ref('')
const shareLink = ref('')
const inviteCount = ref(0)
const totalReward = ref('0.00')
const records = ref<any[]>([])

onMounted(async () => {
  userInfo.value = userStore.userInfo || {}

  // 获取分享链接
  try {
    const res = await getShareLink()
    shareLink.value = res.data?.link || ''
    inviteCode.value = res.data?.inviteCode || ''
  } catch (e) {
    console.error('获取分享链接失败', e)
  }

  // 获取海报二维码
  try {
    const res = await generatePoster()
    qrcodeUrl.value = res.data?.qrcodeUrl || res.data?.posterUrl || ''
  } catch (e) {
    console.error('获取海报失败', e)
  }

  // 获取邀请记录
  try {
    const res = await getTeamList({ page: 1, pageSize: 20, level: 1 })
    records.value = res.data?.items || res.data?.list || []
    inviteCount.value = res.data?.total || records.value.length
  } catch (e) {
    console.error('获取邀请记录失败', e)
  }
})

const copyLink = () => {
  if (!shareLink.value) return
  uni.setClipboardData({
    data: shareLink.value,
    success: () => uni.showToast({ title: '已复制链接', icon: 'success' })
  })
}

const savePoster = () => {
  if (!qrcodeUrl.value) {
    uni.showToast({ title: '海报加载中', icon: 'none' })
    return
  }
  uni.saveImageToPhotosAlbum({
    filePath: qrcodeUrl.value,
    success: () => uni.showToast({ title: '保存成功', icon: 'success' }),
    fail: () => uni.showToast({ title: '保存失败', icon: 'none' })
  })
}

// 分享
onShareAppMessage(() => ({
  title: `${userInfo.value.nickname || '好友'}邀您加入，一起赚钱`,
  path: `/pages/index/index?inviteCode=${inviteCode.value}`
}))
</script>

<script lang="ts">
export default { onShareAppMessage() { return {} } }
</script>

<style lang="scss" scoped>
.invite-page { min-height: 100vh; background: #f5f5f5; }
.poster-wrapper { padding: 30rpx; display: flex; justify-content: center; }
.poster {
  width: 580rpx; background: #fff; border-radius: 20rpx; overflow: hidden;
  box-shadow: 0 8rpx 30rpx rgba(0,0,0,0.1);
}
.poster-header {
  background: linear-gradient(135deg, #FF6B35, #FF8F5E); padding: 40rpx; text-align: center; color: #fff;
}
.poster-avatar { width: 100rpx; height: 100rpx; border-radius: 50%; border: 4rpx solid rgba(255,255,255,0.5); }
.poster-name { display: block; font-size: 30rpx; font-weight: bold; margin-top: 16rpx; }
.poster-desc { display: block; font-size: 24rpx; opacity: 0.8; margin-top: 8rpx; }
.poster-body { padding: 40rpx; text-align: center; }
.qrcode-area { display: flex; justify-content: center; }
.qrcode-img { width: 300rpx; height: 300rpx; }
.qrcode-placeholder { width: 300rpx; height: 300rpx; background: #f0f0f0; display: flex; align-items: center; justify-content: center; border-radius: 12rpx; }
.scan-tip { font-size: 24rpx; color: #999; margin-top: 16rpx; display: block; }
.poster-footer { padding: 20rpx 40rpx; border-top: 1rpx dashed #eee; text-align: center; }
.invite-code { font-size: 26rpx; color: #FF6B35; font-weight: 600; }

.action-area { padding: 0 30rpx; }
.stat-row { display: flex; gap: 20rpx; margin-bottom: 20rpx; }
.stat-card { flex: 1; background: #fff; border-radius: 12rpx; padding: 24rpx; text-align: center; }
.stat-value { display: block; font-size: 40rpx; font-weight: bold; color: #FF6B35; }
.stat-label { display: block; font-size: 24rpx; color: #999; margin-top: 8rpx; }

.btn-group { display: flex; gap: 20rpx; margin-bottom: 20rpx; }
.btn-save, .btn-share { flex: 1; height: 80rpx; border-radius: 40rpx; font-size: 28rpx; display: flex; align-items: center; justify-content: center; }
.btn-save { background: #fff; color: #FF6B35; border: 2rpx solid #FF6B35; }
.btn-share { background: #FF6B35; color: #fff; }

.invite-link {
  background: #fff; border-radius: 12rpx; padding: 20rpx 24rpx;
  display: flex; align-items: center; margin-bottom: 20rpx;
}
.link-label { font-size: 26rpx; color: #666; white-space: nowrap; }
.link-text { flex: 1; font-size: 24rpx; color: #999; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.copy-btn { font-size: 24rpx; color: #FF6B35; font-weight: 600; white-space: nowrap; margin-left: 16rpx; }

.invite-records { padding: 0 30rpx 40rpx; }
.section-title { font-size: 30rpx; font-weight: bold; color: #333; margin-bottom: 20rpx; display: block; }
.empty { text-align: center; padding: 60rpx; background: #fff; border-radius: 12rpx; }
.empty text { color: #ccc; font-size: 28rpx; }
.record-item {
  display: flex; align-items: center; background: #fff; border-radius: 12rpx;
  padding: 24rpx; margin-bottom: 16rpx;
}
.record-avatar { width: 72rpx; height: 72rpx; border-radius: 50%; margin-right: 20rpx; }
.record-info { flex: 1; }
.record-name { font-size: 28rpx; color: #333; display: block; }
.record-time { font-size: 24rpx; color: #999; margin-top: 4rpx; display: block; }
.record-reward { font-size: 28rpx; color: #FF6B35; font-weight: 600; }
</style>
