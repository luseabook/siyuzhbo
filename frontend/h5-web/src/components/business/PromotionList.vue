<template>
  <view class="promotion-list" v-if="promotions.length > 0">
    <view class="promotion-header" @click="toggleExpand">
      <view class="header-left">
        <text class="header-icon">🎁</text>
        <text class="header-title">促销</text>
      </view>
      <view class="header-right">
        <view class="promotion-tags">
          <view 
            v-for="(p, idx) in displayPromotions" 
            :key="p.id" 
            class="tag-item"
            :style="{ backgroundColor: getTypeColor(p.type) }"
          >
            {{ getTagText(p) }}
          </view>
          <text v-if="promotions.length > maxDisplay" class="more-count">
            +{{ promotions.length - maxDisplay }}
          </text>
        </view>
        <text class="arrow" :class="{ expanded }">›</text>
      </view>
    </view>
    
    <view class="promotion-detail" v-if="expanded">
      <view 
        v-for="promotion in promotions" 
        :key="promotion.id" 
        class="promotion-item"
      >
        <view class="item-header">
          <view class="type-tag" :style="{ backgroundColor: getTypeColor(promotion.type) }">
            {{ promotion.type_name }}
          </view>
          <text class="item-name">{{ promotion.name }}</text>
        </view>
        <view class="item-rules">
          <view v-for="rule in promotion.rules" :key="rule.id" class="rule-item">
            <text class="rule-text">{{ rule.rule_description }}</text>
          </view>
        </view>
        <view class="item-time" v-if="promotion.end_time">
          <text class="time-text">有效期至 {{ formatDate(promotion.end_time) }}</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import type { Promotion, PromotionType } from '../../api/promotion'
import { formatPromotionTag, getPromotionTypeColor } from '../../api/promotion'

interface Props {
  promotions: Promotion[]
  maxDisplay?: number
}

const props = withDefaults(defineProps<Props>(), {
  maxDisplay: 2
})

const expanded = ref(false)

const displayPromotions = computed(() => {
  return props.promotions.slice(0, props.maxDisplay)
})

const toggleExpand = () => {
  expanded.value = !expanded.value
}

const getTypeColor = (type: PromotionType) => {
  return getPromotionTypeColor(type)
}

const getTagText = (promotion: Promotion) => {
  return formatPromotionTag(promotion)
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  return `${date.getMonth() + 1}月${date.getDate()}日`
}
</script>

<style scoped>
.promotion-list {
  background: #fff;
  border-radius: 12rpx;
  overflow: hidden;
}

.promotion-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24rpx;
}

.header-left {
  display: flex;
  align-items: center;
}

.header-icon {
  font-size: 32rpx;
  margin-right: 12rpx;
}

.header-title {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
}

.header-right {
  display: flex;
  align-items: center;
  flex: 1;
  justify-content: flex-end;
}

.promotion-tags {
  display: flex;
  align-items: center;
  gap: 12rpx;
  flex-wrap: wrap;
  justify-content: flex-end;
  max-width: 400rpx;
}

.tag-item {
  color: #fff;
  font-size: 22rpx;
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
  white-space: nowrap;
}

.more-count {
  font-size: 22rpx;
  color: #999;
}

.arrow {
  font-size: 32rpx;
  color: #ccc;
  margin-left: 12rpx;
  transition: transform 0.2s;
}

.arrow.expanded {
  transform: rotate(90deg);
}

.promotion-detail {
  border-top: 1rpx solid #f5f5f5;
  padding: 0 24rpx 24rpx;
}

.promotion-item {
  padding: 20rpx 0;
  border-bottom: 1rpx solid #f5f5f5;
}

.promotion-item:last-child {
  border-bottom: none;
}

.item-header {
  display: flex;
  align-items: center;
  margin-bottom: 12rpx;
}

.type-tag {
  color: #fff;
  font-size: 20rpx;
  padding: 4rpx 10rpx;
  border-radius: 4rpx;
  margin-right: 12rpx;
}

.item-name {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
}

.item-rules {
  padding-left: 8rpx;
}

.rule-item {
  padding: 8rpx 0;
}

.rule-text {
  font-size: 26rpx;
  color: #666;
}

.item-time {
  margin-top: 12rpx;
  padding-left: 8rpx;
}

.time-text {
  font-size: 22rpx;
  color: #999;
}
</style>
