<template>
  <view class="withdraw-page">
    <view class="balance-card">
      <text class="label">可提现金额</text>
      <text class="amount">¥{{ availableAmount }}</text>
    </view>
    <view class="form">
      <view class="form-item">
        <text class="label">提现金额</text>
        <input class="input" type="digit" v-model="amount" placeholder="请输入提现金额" />
        <text class="all-btn" @click="amount = availableAmount">全部提现</text>
      </view>
      <view class="tips">
        <text>提现说明：</text>
        <text>1. 最低提现金额为10元</text>
        <text>2. 提现将在1-3个工作日内到账</text>
        <text>3. 提现至微信零钱</text>
      </view>
    </view>
    <button class="submit-btn" :disabled="!canSubmit" @click="submitWithdraw">申请提现</button>
    <view class="history">
      <text class="title">提现记录</text>
      <view class="record" v-for="item in records" :key="item.id">
        <view class="left"><text class="amount">¥{{ item.amount }}</text><text class="time">{{ item.createdAt }}</text></view>
        <text class="status" :class="item.status">{{ statusMap[item.status] }}</text>
      </view>
      <view class="empty" v-if="records.length === 0"><text>暂无提现记录</text></view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getPromoterInfo, applyWithdraw } from '../../../api'
import { useFeatureSwitchStore } from '../../../store/featureSwitch'

// Feature switch check (Requirements 16.3: Hide distribution features in review mode)
const featureSwitchStore = useFeatureSwitchStore()
onLoad(() => {
  if (!featureSwitchStore.enableDistribution) {
    uni.showToast({ title: '该功能暂未开放', icon: 'none' })
    setTimeout(() => uni.navigateBack(), 1500)
  }
})

const availableAmount = ref('0.00')
const amount = ref('')
const records = ref<any[]>([])
const statusMap: Record<string, string> = { pending: '审核中', approved: '已通过', rejected: '已拒绝', paid: '已打款' }
const canSubmit = computed(() => parseFloat(amount.value) >= 10 && parseFloat(amount.value) <= parseFloat(availableAmount.value))
onMounted(async () => {
  try { const res = await getPromoterInfo(); availableAmount.value = res.data?.availableCommission || '0.00'; records.value = res.data?.withdrawRecords || [] } catch (e) { console.error(e) }
})
const submitWithdraw = async () => {
  if (!canSubmit.value) return
  try {
    await applyWithdraw({ amount: parseFloat(amount.value) })
    uni.showToast({ title: '申请成功', icon: 'success' })
    amount.value = ''
    const res = await getPromoterInfo()
    availableAmount.value = res.data?.availableCommission || '0.00'
    records.value = res.data?.withdrawRecords || []
  } catch (e) { uni.showToast({ title: '申请失败', icon: 'none' }) }
}
</script>

<style lang="scss" scoped>
.withdraw-page { min-height: 100vh; background: #f5f5f5; padding: 20rpx; }
.balance-card { background: linear-gradient(135deg, #FF6B35, #FF8F5E); border-radius: 16rpx; padding: 40rpx; color: #fff; text-align: center; }
.balance-card .label { font-size: 26rpx; opacity: 0.8; }
.balance-card .amount { font-size: 60rpx; font-weight: bold; display: block; margin-top: 16rpx; }
.form { background: #fff; border-radius: 16rpx; padding: 24rpx; margin-top: 20rpx; }
.form-item { display: flex; align-items: center; padding: 20rpx 0; border-bottom: 1rpx solid #f0f0f0; }
.form-item .label { width: 160rpx; font-size: 28rpx; color: #333; }
.form-item .input { flex: 1; font-size: 32rpx; }
.all-btn { color: #FF6B35; font-size: 26rpx; }
.tips { padding-top: 20rpx; }
.tips text { display: block; font-size: 24rpx; color: #999; line-height: 1.8; }
.submit-btn { margin-top: 40rpx; background: #FF6B35; color: #fff; border-radius: 44rpx; height: 88rpx; font-size: 32rpx; }
.submit-btn[disabled] { background: #ccc; }
.history { background: #fff; border-radius: 16rpx; padding: 24rpx; margin-top: 20rpx; }
.history .title { font-size: 30rpx; font-weight: bold; color: #333; margin-bottom: 20rpx; }
.record { display: flex; justify-content: space-between; align-items: center; padding: 20rpx 0; border-bottom: 1rpx solid #f0f0f0; }
.record .amount { font-size: 32rpx; font-weight: bold; color: #333; }
.record .time { font-size: 24rpx; color: #999; display: block; margin-top: 8rpx; }
.status { font-size: 26rpx; }
.status.pending { color: #faad14; }
.status.approved, .status.paid { color: #52c41a; }
.status.rejected { color: #ff4d4f; }
.empty { text-align: center; padding: 40rpx 0; color: #999; font-size: 26rpx; }
</style>
