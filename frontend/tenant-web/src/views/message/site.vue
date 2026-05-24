<template>
  <div class="site-message-page">
    <div class="page-header">
      <el-button type="primary" @click="handleAdd"><el-icon><Plus /></el-icon>发送消息</el-button>
    </div>
    <el-table :data="messageList" v-loading="loading" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="title" label="标题" />
      <el-table-column prop="type" label="类型" width="100">
        <template #default="{ row }">
          <el-tag :type="row.type === 'system' ? 'primary' : row.type === 'promotion' ? 'success' : 'warning'">
            {{ getTypeLabel(row.type) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="target_type" label="发送对象" width="100">
        <template #default="{ row }">{{ getTargetLabel(row.target_type) }}</template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 'sent' ? 'success' : row.status === 'scheduled' ? 'warning' : 'info'">
            {{ getStatusLabel(row.status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="send_time" label="发送时间" width="180" />
      <el-table-column label="操作" width="150" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleView(row)">查看</el-button>
          <el-button v-if="row.status === 'draft'" type="success" link @click="handleSend(row)">发送</el-button>
          <el-button v-if="row.status !== 'sent'" type="danger" link @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" layout="total, prev, pager, next" @current-change="fetchList" style="margin-top: 16px" />

    <el-dialog v-model="dialogVisible" title="发送站内消息" width="600px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="消息标题" required><el-input v-model="form.title" placeholder="请输入标题" /></el-form-item>
        <el-form-item label="消息类型"><el-select v-model="form.type"><el-option label="系统消息" value="system" /><el-option label="营销消息" value="promotion" /><el-option label="订单消息" value="order" /></el-select></el-form-item>
        <el-form-item label="消息内容" required><el-input v-model="form.content" type="textarea" :rows="4" placeholder="请输入内容" /></el-form-item>
        <el-form-item label="发送对象"><el-radio-group v-model="form.target_type"><el-radio label="all">全部用户</el-radio><el-radio label="group">指定分组</el-radio><el-radio label="user">指定用户</el-radio></el-radio-group></el-form-item>
        <el-form-item v-if="form.target_type === 'group'" label="选择分组"><el-select v-model="form.target_ids" multiple placeholder="选择分组"><el-option v-for="g in groups" :key="g.id" :label="g.name" :value="g.id" /></el-select></el-form-item>
        <el-form-item label="发送方式"><el-radio-group v-model="form.send_type"><el-radio label="now">立即发送</el-radio><el-radio label="scheduled">定时发送</el-radio></el-radio-group></el-form-item>
        <el-form-item v-if="form.send_type === 'scheduled'" label="发送时间"><el-date-picker v-model="form.send_time" type="datetime" placeholder="选择时间" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="dialogVisible = false">取消</el-button><el-button type="primary" @click="handleSubmit">确定</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '@/api/request'

const TYPE_LABELS = {
  system: '系统',
  promotion: '营销',
  order: '订单',
} as const

const TARGET_LABELS = {
  all: '全部用户',
  group: '指定分组',
  user: '指定用户',
} as const

const STATUS_LABELS = {
  draft: '草稿',
  scheduled: '定时',
  sent: '已发送',
} as const

const loading = ref(false)
const messageList = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const dialogVisible = ref(false)
const form = ref({ title: '', type: 'system', content: '', target_type: 'all', target_ids: [], send_type: 'now', send_time: null })
const groups = ref<any[]>([])

const fetchList = async () => {
  loading.value = true
  try {
    const res = await request.get('/site-messages', { params: { page: page.value, page_size: pageSize.value } })
    messageList.value = res.list || []
    total.value = res.total || 0
  } finally { loading.value = false }
}

const fetchGroups = async () => { const res = await request.get('/user-groups'); groups.value = res.list || [] }

const getTypeLabel = (type: keyof typeof TYPE_LABELS | string) =>
  TYPE_LABELS[type as keyof typeof TYPE_LABELS] || type

const getTargetLabel = (type: keyof typeof TARGET_LABELS | string) =>
  TARGET_LABELS[type as keyof typeof TARGET_LABELS] || type

const getStatusLabel = (status: keyof typeof STATUS_LABELS | string) =>
  STATUS_LABELS[status as keyof typeof STATUS_LABELS] || status

const handleAdd = () => { form.value = { title: '', type: 'system', content: '', target_type: 'all', target_ids: [], send_type: 'now', send_time: null }; fetchGroups(); dialogVisible.value = true }
const handleView = (row: any) => { ElMessageBox.alert(row.content, row.title) }
const handleSubmit = async () => {
  await request.post('/site-messages', form.value)
  ElMessage.success('操作成功'); dialogVisible.value = false; fetchList()
}
const handleSend = async (row: any) => { await ElMessageBox.confirm('确定发送？'); await request.post(`/site-messages/${row.id}/send`); ElMessage.success('已发送'); fetchList() }
const handleDelete = async (row: any) => { await ElMessageBox.confirm('确定删除？'); await request.delete(`/site-messages/${row.id}`); ElMessage.success('已删除'); fetchList() }

onMounted(fetchList)
</script>

<style scoped>
.site-message-page { padding: 20px; }
.page-header { margin-bottom: 16px; }
</style>
