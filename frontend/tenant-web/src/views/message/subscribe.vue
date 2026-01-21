<template>
  <div class="subscribe-page">
    <el-alert type="info" :closable="false" style="margin-bottom: 16px">
      小程序订阅消息模板配置，需要在微信公众平台申请模板后填入模板ID
    </el-alert>
    <el-card header="订阅消息模板配置">
      <el-form :model="form" label-width="180px">
        <el-form-item label="订单发货通知">
          <el-input v-model="form.order_ship" placeholder="请输入模板ID" style="width: 400px" />
        </el-form-item>
        <el-form-item label="退款成功通知">
          <el-input v-model="form.order_refund" placeholder="请输入模板ID" style="width: 400px" />
        </el-form-item>
        <el-form-item label="直播开播提醒">
          <el-input v-model="form.live_start" placeholder="请输入模板ID" style="width: 400px" />
        </el-form-item>
        <el-form-item label="佣金到账通知">
          <el-input v-model="form.commission_arrive" placeholder="请输入模板ID" style="width: 400px" />
        </el-form-item>
        <el-form-item label="提现成功通知">
          <el-input v-model="form.withdraw_success" placeholder="请输入模板ID" style="width: 400px" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSave">保存配置</el-button>
        </el-form-item>
      </el-form>
    </el-card>
    <el-card header="发送记录" style="margin-top: 16px">
      <el-table :data="logList" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="template_name" label="模板名称" />
        <el-table-column prop="user_nickname" label="接收用户" width="120" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'success' ? 'success' : 'danger'">{{ row.status === 'success' ? '成功' : '失败' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="error_msg" label="错误信息" />
        <el-table-column prop="created_at" label="发送时间" width="180" />
      </el-table>
      <el-pagination v-model:current-page="page" :total="total" layout="total, prev, pager, next" @current-change="fetchLogs" style="margin-top: 16px" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import request from '@/api/request'

const form = ref({ order_ship: '', order_refund: '', live_start: '', commission_arrive: '', withdraw_success: '' })
const logList = ref<any[]>([])
const page = ref(1)
const total = ref(0)

const fetchConfig = async () => {
  const res = await request.get('/subscribe-templates')
  if (res.data) form.value = { ...form.value, ...res.data }
}

const fetchLogs = async () => {
  const res = await request.get('/subscribe-messages/logs', { params: { page: page.value, page_size: 20 } })
  logList.value = res.data?.list || []
  total.value = res.data?.total || 0
}

const handleSave = async () => {
  await request.put('/subscribe-templates', form.value)
  ElMessage.success('保存成功')
}

onMounted(() => { fetchConfig(); fetchLogs() })
</script>

<style scoped>
.subscribe-page { padding: 20px; }
</style>
