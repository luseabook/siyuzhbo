<template>
  <div class="payment-router-config">
    <div class="section-header">
      <span class="title">路由策略配置</span>
    </div>

    <el-form
      ref="formRef"
      :model="form"
      label-width="140px"
      class="config-form"
    >
      <el-divider content-position="left">通道启用控制</el-divider>
      
      <el-form-item label="汇付多商户">
        <el-switch v-model="form.huifu_multi_enabled" @change="emitUpdate" />
        <span class="form-tip inline-tip">开启后支持汇付多商户轮换与自动重试（汇付优先）</span>
      </el-form-item>

      <el-form-item label="微信多商户">
        <el-switch v-model="form.wechat_multi_enabled" @change="emitUpdate" />
        <span class="form-tip inline-tip">开启后支持微信原生 V3 多商户轮换与自动重试</span>
      </el-form-item>

      <el-divider content-position="left">轮换策略配置</el-divider>
      <el-form-item label="选择策略">
        <el-radio-group v-model="form.selection_strategy" @change="handleStrategyChange">
          <el-radio-button value="random">随机选择</el-radio-button>
          <el-radio-button value="weighted">加权随机</el-radio-button>
          <el-radio-button value="round_robin">轮询选择</el-radio-button>
          <el-radio-button value="smart">智能路由</el-radio-button>
        </el-radio-group>
        <div class="form-tip">
          <span v-if="form.selection_strategy === 'random'">从可用商户号中随机选择一个</span>
          <span v-else-if="form.selection_strategy === 'weighted'">根据商户号权重进行加权随机选择，权重越高被选中概率越大</span>
          <span v-else-if="form.selection_strategy === 'round_robin'">按顺序轮流使用各商户号，均匀分配流量</span>
          <span v-else-if="form.selection_strategy === 'smart'">综合考虑成功率、限额使用率、风险评分等因素智能选择</span>
        </div>
      </el-form-item>

      <el-form-item label="最大重试次数">
        <el-input-number
          v-model="form.max_retry_count"
          :min="1"
          :max="5"
          :step="1"
          style="width: 200px"
        />
        <div class="form-tip">支付失败时切换商户号重试的最大次数</div>
      </el-form-item>

      <template v-if="form.selection_strategy === 'weighted'">
        <el-divider content-position="left">权重配置</el-divider>
        
        <el-form-item label="商户号权重">
          <div class="weight-config">
            <div v-if="merchants.length === 0" class="no-merchants">
              暂无商户号，请先添加商户号
            </div>
            <div v-else class="weight-list">
              <div v-for="merchant in merchants" :key="merchant.id" class="weight-item">
                <span class="merchant-name">{{ merchant.name }}</span>
                <span class="merchant-mch-id">({{ merchant.mch_id }})</span>
                <el-input-number
                  v-model="merchant.weight"
                  :min="1"
                  :max="100"
                  :step="1"
                  size="small"
                  style="width: 120px"
                  @change="handleWeightChange(merchant)"
                />
                <el-tag v-if="!merchant.enabled" type="info" size="small">已禁用</el-tag>
              </div>
            </div>
          </div>
          <div class="form-tip">调整各商户号的权重值，权重越高被选中的概率越大</div>
        </el-form-item>
      </template>

      <template v-if="form.selection_strategy === 'smart'">
        <el-divider content-position="left">智能路由参数</el-divider>
        
        <el-alert
          type="info"
          :closable="false"
          show-icon
          class="smart-info"
        >
          <template #title>
            智能路由综合评分算法
          </template>
          <template #default>
            <ul class="score-factors">
              <li>成功率权重: 35% - 历史支付成功率越高，评分越高</li>
              <li>限额使用率权重: 25% - 当日限额使用率越低，评分越高</li>
              <li>风险评分权重: 20% - 风险评分越低，评分越高</li>
              <li>配置权重: 10% - 商户号配置的权重值</li>
              <li>新号保护权重: 10% - 新商户号在养护期内会降低大额交易评分</li>
            </ul>
          </template>
        </el-alert>
      </template>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import type { FormInstance } from 'element-plus'
import type { MerchantAccount, PaymentRouterConfig } from '@/api/merchantAccount'

interface MerchantWithWeight extends MerchantAccount {
  weight: number
}

const props = defineProps<{
  config: Partial<PaymentRouterConfig>
  merchants: MerchantWithWeight[]
}>()

const emit = defineEmits<{
  (e: 'update', config: Partial<PaymentRouterConfig>): void
  (e: 'update-weight', merchantId: string, weight: number): void
}>()

const formRef = ref<FormInstance>()

const form = reactive({
  selection_strategy: 'random' as 'random' | 'weighted' | 'round_robin' | 'smart',
  max_retry_count: 3,
  huifu_multi_enabled: false,
  wechat_multi_enabled: false
})

// Watch for config changes
watch(() => props.config, (config) => {
  if (config) {
    form.selection_strategy = config.selection_strategy ?? 'random'
    form.max_retry_count = config.max_retry_count ?? 3
    form.huifu_multi_enabled = config.huifu_multi_enabled ?? false
    form.wechat_multi_enabled = config.wechat_multi_enabled ?? false
  }
}, { immediate: true, deep: true })

function handleStrategyChange() {
  emitUpdate()
}

function handleWeightChange(merchant: MerchantWithWeight) {
  emit('update-weight', merchant.id, merchant.weight)
}

function emitUpdate() {
  emit('update', {
    selection_strategy: form.selection_strategy,
    max_retry_count: form.max_retry_count,
    huifu_multi_enabled: form.huifu_multi_enabled,
    wechat_multi_enabled: form.wechat_multi_enabled
  })
}

// Expose method to get current form values
defineExpose({
  getFormData: () => ({
    selection_strategy: form.selection_strategy,
    max_retry_count: form.max_retry_count,
    huifu_multi_enabled: form.huifu_multi_enabled,
    wechat_multi_enabled: form.wechat_multi_enabled
  })
})
</script>

<style scoped>
.payment-router-config {
  background: #fff;
  border-radius: 4px;
}

.section-header {
  margin-bottom: 16px;
}

.section-header .title {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.config-form {
  max-width: 800px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.5;
}

.weight-config {
  width: 100%;
}

.no-merchants {
  color: #909399;
  font-size: 14px;
}

.weight-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.weight-item {
  display: flex;
  align-items: center;
  gap: 12px;
}

.merchant-name {
  font-weight: 500;
  color: #303133;
  min-width: 100px;
}

.merchant-mch-id {
  color: #909399;
  font-size: 12px;
  min-width: 120px;
}

.smart-info {
  margin-top: 8px;
}

.score-factors {
  margin: 8px 0 0 0;
  padding-left: 20px;
  font-size: 13px;
  line-height: 1.8;
}

.score-factors li {
  color: #606266;
}

:deep(.el-divider__text) {
  font-weight: 500;
  color: #303133;
}

:deep(.el-radio-button__inner) {
  padding: 8px 16px;
}
</style>
