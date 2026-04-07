<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getTradeSettings, updateTradeSettings, type TradeSettings } from '@/api/points'

const loading = ref(false)
const saving = ref(false)

const form = reactive<TradeSettings>({
  unpaid_cancel_minutes: 30,
  auto_receive_days: 15,
  auto_complete_days: 7,
  after_sale_days: 7,
  freight_overlay: false,
  invoice_enabled: false
})

const fetchSettings = async () => {
  loading.value = true
  try {
    const res = await getTradeSettings()
    const data = (res as any).data || res
    Object.assign(form, data)
  } catch {
    ElMessage.error('加载交易设置失败')
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  saving.value = true
  try {
    await updateTradeSettings(form)
    ElMessage.success('交易设置保存成功')
  } catch {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(fetchSettings)
</script>

<template>
  <div class="trade-settings" v-loading="loading">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span class="title">交易设置</span>
          <el-button type="primary" :loading="saving" @click="handleSave">保存设置</el-button>
        </div>
      </template>

      <el-form :model="form" label-width="140px" label-position="right">
        <el-divider content-position="left">订单超时</el-divider>
        <el-form-item label="未支付自动关闭">
          <el-input-number v-model="form.unpaid_cancel_minutes" :min="5" :max="1440" />
          <span class="form-tip">下单后 {{ form.unpaid_cancel_minutes }} 分钟未支付自动关闭</span>
        </el-form-item>

        <el-divider content-position="left">收货与完成</el-divider>
        <el-form-item label="自动确认收货">
          <el-input-number v-model="form.auto_receive_days" :min="1" :max="60" />
          <span class="form-tip">发货后 {{ form.auto_receive_days }} 天自动确认收货</span>
        </el-form-item>
        <el-form-item label="自动完成订单">
          <el-input-number v-model="form.auto_complete_days" :min="1" :max="30" />
          <span class="form-tip">确认收货后 {{ form.auto_complete_days }} 天订单自动完成</span>
        </el-form-item>

        <el-divider content-position="left">售后与发票</el-divider>
        <el-form-item label="售后申请期限">
          <el-input-number v-model="form.after_sale_days" :min="1" :max="90" />
          <span class="form-tip">确认收货后 {{ form.after_sale_days }} 天内可申请售后</span>
        </el-form-item>
        <el-form-item label="运费叠加">
          <el-switch v-model="form.freight_overlay" active-text="开启" inactive-text="关闭" />
          <span class="form-tip">多件商品运费是否叠加计算</span>
        </el-form-item>
        <el-form-item label="发票功能">
          <el-switch v-model="form.invoice_enabled" active-text="开启" inactive-text="关闭" />
          <span class="form-tip">允许用户下单时申请发票</span>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<style scoped>
.trade-settings {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.card-header .title {
  font-size: 16px;
  font-weight: 600;
}
.form-tip {
  margin-left: 12px;
  color: #909399;
  font-size: 13px;
}
</style>
