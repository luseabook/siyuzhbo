<template>
  <el-form label-position="top" size="small">
    <!-- 基础设置 -->
    <el-divider content-position="left">基础设置</el-divider>
    
    <el-form-item label="标题">
      <el-input v-model="localProps.title" placeholder="请输入标题" />
    </el-form-item>
    
    <el-form-item label="显示标题">
      <el-switch v-model="localProps.showTitle" />
    </el-form-item>
    
    <!-- 布局设置 -->
    <el-divider content-position="left">布局设置</el-divider>
    
    <el-form-item label="布局方式">
      <el-radio-group v-model="localProps.layout">
        <el-radio-button value="scroll">横向滚动</el-radio-button>
        <el-radio-button value="list">列表</el-radio-button>
        <el-radio-button value="grid">网格</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <el-form-item label="样式">
      <el-radio-group v-model="localProps.style">
        <el-radio-button value="ticket">票券</el-radio-button>
        <el-radio-button value="card">卡片</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <!-- 数据设置 -->
    <el-divider content-position="left">数据设置</el-divider>
    
    <el-form-item label="数据源">
      <el-radio-group v-model="localProps.source">
        <el-radio-button value="auto">自动获取</el-radio-button>
        <el-radio-button value="manual">手动选择</el-radio-button>
      </el-radio-group>
    </el-form-item>
    
    <el-form-item v-if="localProps.source === 'manual'" label="选择优惠券">
      <div class="coupon-selector">
        <el-tag
          v-for="id in localProps.couponIds"
          :key="id"
          closable
          @close="removeCoupon(id)"
        >
          优惠券 #{{ id }}
        </el-tag>
        <el-button type="primary" link @click="showCouponDialog = true">
          <el-icon><Plus /></el-icon> 添加优惠券
        </el-button>
      </div>
    </el-form-item>
    
    <el-form-item label="显示数量">
      <el-input-number v-model="localProps.limit" :min="1" :max="20" />
    </el-form-item>
    
    <!-- 样式设置 -->
    <el-divider content-position="left">样式设置</el-divider>
    
    <el-form-item label="主题色">
      <el-color-picker v-model="localProps.themeColor" show-alpha />
    </el-form-item>
    
    <el-form-item label="按钮文字">
      <el-input v-model="localProps.buttonText" placeholder="立即领取" />
    </el-form-item>
    
    <!-- 边距设置 -->
    <el-divider content-position="left">边距设置</el-divider>
    
    <el-form-item label="上边距">
      <el-slider v-model="localProps.marginTop" :min="0" :max="50" show-input />
    </el-form-item>
    
    <el-form-item label="下边距">
      <el-slider v-model="localProps.marginBottom" :min="0" :max="50" show-input />
    </el-form-item>
    
    <el-form-item label="左边距">
      <el-slider v-model="localProps.marginLeft" :min="0" :max="30" show-input />
    </el-form-item>
    
    <el-form-item label="右边距">
      <el-slider v-model="localProps.marginRight" :min="0" :max="30" show-input />
    </el-form-item>
    
    <el-form-item label="背景颜色">
      <el-color-picker v-model="localProps.backgroundColor" show-alpha />
    </el-form-item>
    
    <!-- 优惠券选择对话框 -->
    <el-dialog v-model="showCouponDialog" title="选择优惠券" width="500px">
      <div class="coupon-dialog-content">
        <p class="dialog-tip">请输入优惠券ID添加（实际使用时会从后端获取优惠券列表）</p>
        <el-input-number v-model="newCouponId" :min="1" placeholder="优惠券ID" />
      </div>
      <template #footer>
        <el-button @click="showCouponDialog = false">取消</el-button>
        <el-button type="primary" @click="addCoupon">添加</el-button>
      </template>
    </el-dialog>
  </el-form>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import type { CouponProps } from '../components/types'

const props = defineProps<{ modelValue: CouponProps }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: CouponProps): void }>()

const localProps = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const showCouponDialog = ref(false)
const newCouponId = ref(1)

function addCoupon() {
  if (newCouponId.value && !localProps.value.couponIds.includes(newCouponId.value)) {
    localProps.value.couponIds.push(newCouponId.value)
  }
  showCouponDialog.value = false
}

function removeCoupon(id: number) {
  const index = localProps.value.couponIds.indexOf(id)
  if (index > -1) {
    localProps.value.couponIds.splice(index, 1)
  }
}
</script>

<style scoped lang="scss">
.coupon-selector {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.coupon-dialog-content {
  .dialog-tip {
    color: #999;
    font-size: 12px;
    margin-bottom: 12px;
  }
}
</style>
