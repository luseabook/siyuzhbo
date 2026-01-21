<template>
  <div class="payment-page">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="微信支付" name="wechat">
        <el-card>
          <el-form :model="wechatConfig" label-width="160px">
            <el-form-item label="AppID"><el-input v-model="wechatConfig.app_id" style="width: 400px" /></el-form-item>
            <el-form-item label="商户号"><el-input v-model="wechatConfig.mch_id" style="width: 400px" /></el-form-item>
            <el-form-item label="API密钥"><el-input v-model="wechatConfig.api_key" type="password" show-password style="width: 400px" /></el-form-item>
            <el-form-item label="APIv3密钥"><el-input v-model="wechatConfig.api_v3_key" type="password" show-password style="width: 400px" /></el-form-item>
            <el-form-item label="证书序列号"><el-input v-model="wechatConfig.serial_no" style="width: 400px" /></el-form-item>
            <el-form-item label="商户私钥"><el-input v-model="wechatConfig.private_key" type="textarea" :rows="4" style="width: 400px" /></el-form-item>
            <el-form-item label="启用状态"><el-switch v-model="wechatConfig.enabled" /></el-form-item>
            <el-form-item><el-button type="primary" @click="saveWechat">保存配置</el-button></el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>
      <el-tab-pane label="支付宝" name="alipay">
        <el-card>
          <el-form :model="alipayConfig" label-width="160px">
            <el-form-item label="AppID"><el-input v-model="alipayConfig.app_id" style="width: 400px" /></el-form-item>
            <el-form-item label="应用私钥"><el-input v-model="alipayConfig.private_key" type="textarea" :rows="4" style="width: 400px" /></el-form-item>
            <el-form-item label="支付宝公钥"><el-input v-model="alipayConfig.alipay_public_key" type="textarea" :rows="4" style="width: 400px" /></el-form-item>
            <el-form-item label="启用状态"><el-switch v-model="alipayConfig.enabled" /></el-form-item>
            <el-form-item><el-button type="primary" @click="saveAlipay">保存配置</el-button></el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import request from '@/api/request'

const activeTab = ref('wechat')
const wechatConfig = ref({ app_id: '', mch_id: '', api_key: '', api_v3_key: '', serial_no: '', private_key: '', enabled: false })
const alipayConfig = ref({ app_id: '', private_key: '', alipay_public_key: '', enabled: false })

const fetchConfig = async () => {
  const res = await request.get('/payment/config')
  if (res.data?.wechat) wechatConfig.value = { ...wechatConfig.value, ...res.data.wechat }
  if (res.data?.alipay) alipayConfig.value = { ...alipayConfig.value, ...res.data.alipay }
}

const saveWechat = async () => { await request.put('/payment/config/wechat', wechatConfig.value); ElMessage.success('保存成功') }
const saveAlipay = async () => { await request.put('/payment/config/alipay', alipayConfig.value); ElMessage.success('保存成功') }

onMounted(fetchConfig)
</script>

<style scoped>
.payment-page { padding: 20px; }
</style>
