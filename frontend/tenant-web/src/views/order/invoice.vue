<template>
  <div class="invoice-page">
    <div class="page-header">
      <el-form :inline="true" :model="searchForm">
        <el-form-item label="订单号">
          <el-input v-model="searchForm.order_no" placeholder="订单号" clearable />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" placeholder="全部状态" clearable>
            <el-option label="待开票" value="pending" />
            <el-option label="已开票" value="issued" />
            <el-option label="已作废" value="cancelled" />
          </el-select>
        </el-form-item>
        <el-form-item label="发票类型">
          <el-select v-model="searchForm.type" placeholder="全部类型" clearable>
            <el-option label="普通发票" value="normal" />
            <el-option label="增值税专用发票" value="special" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchList">搜索</el-button>
        </el-form-item>
      </el-form>
    </div>

    <el-table :data="invoiceList" v-loading="loading" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="order_no" label="订单号" width="180" />
      <el-table-column prop="type" label="发票类型" width="140">
        <template #default="{ row }">
          {{ row.type === 'normal' ? '普通发票' : '增值税专用发票' }}
        </template>
      </el-table-column>
      <el-table-column prop="title_type" label="抬头类型" width="100">
        <template #default="{ row }">
          {{ row.title_type === 'personal' ? '个人' : '企业' }}
        </template>
      </el-table-column>
      <el-table-column prop="title" label="发票抬头" />
      <el-table-column prop="tax_no" label="税号" width="180" />
      <el-table-column prop="amount" label="金额" width="100">
        <template #default="{ row }">¥{{ row.amount }}</template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 'pending' ? 'warning' : row.status === 'issued' ? 'success' : 'info'">
            {{ row.status === 'pending' ? '待开票' : row.status === 'issued' ? '已开票' : '已作废' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="申请时间" width="180" />
      <el-table-column label="操作" width="180" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleView(row)">查看</el-button>
          <el-button v-if="row.status === 'pending'" type="success" link @click="handleIssue(row)">开票</el-button>
          <el-button v-if="row.status === 'issued'" type="warning" link @click="handleDownload(row)">下载</el-button>
          <el-button v-if="row.status === 'issued'" type="danger" link @click="handleCancel(row)">作废</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" layout="total, prev, pager, next" @current-change="fetchList" style="margin-top: 16px" />

    <el-dialog v-model="detailVisible" title="发票详情" width="600px">
      <el-descriptions :column="2" border v-if="currentItem">
        <el-descriptions-item label="订单号">{{ currentItem.order_no }}</el-descriptions-item>
        <el-descriptions-item label="发票类型">{{ currentItem.type === 'normal' ? '普通发票' : '增值税专用发票' }}</el-descriptions-item>
        <el-descriptions-item label="抬头类型">{{ currentItem.title_type === 'personal' ? '个人' : '企业' }}</el-descriptions-item>
        <el-descriptions-item label="发票抬头">{{ currentItem.title }}</el-descriptions-item>
        <el-descriptions-item label="税号">{{ currentItem.tax_no || '-' }}</el-descriptions-item>
        <el-descriptions-item label="金额">¥{{ currentItem.amount }}</el-descriptions-item>
        <el-descriptions-item label="邮箱">{{ currentItem.email }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ currentItem.status === 'pending' ? '待开票' : currentItem.status === 'issued' ? '已开票' : '已作废' }}</el-descriptions-item>
        <el-descriptions-item label="开票时间">{{ currentItem.issued_at || '-' }}</el-descriptions-item>
        <el-descriptions-item label="申请时间">{{ currentItem.created_at }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>

    <el-dialog v-model="issueVisible" title="开具发票" width="500px">
      <el-form :model="issueForm" label-width="100px">
        <el-form-item label="发票号码" required>
          <el-input v-model="issueForm.invoice_no" placeholder="请输入发票号码" />
        </el-form-item>
        <el-form-item label="发票文件">
          <el-input v-model="issueForm.file_url" placeholder="请输入发票文件URL" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="issueVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmIssue">确定开票</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '@/api/request'

const loading = ref(false)
const invoiceList = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const searchForm = ref({ order_no: '', status: '', type: '' })
const detailVisible = ref(false)
const issueVisible = ref(false)
const currentItem = ref<any>(null)
const issueForm = ref({ invoice_no: '', file_url: '' })

const fetchList = async () => {
  loading.value = true
  try {
    const res = await request.get('/operator/invoices', { params: { page: page.value, page_size: pageSize.value, ...searchForm.value } })
    invoiceList.value = res.data?.list || []
    total.value = res.data?.total || 0
  } finally {
    loading.value = false
  }
}

const handleView = (row: any) => {
  currentItem.value = row
  detailVisible.value = true
}

const handleIssue = (row: any) => {
  currentItem.value = row
  issueForm.value = { invoice_no: '', file_url: '' }
  issueVisible.value = true
}

const confirmIssue = async () => {
  await request.post(`/operator/invoices/${currentItem.value.id}/issue`, issueForm.value)
  ElMessage.success('开票成功')
  issueVisible.value = false
  fetchList()
}

const handleDownload = (row: any) => {
  if (row.file_url) {
    window.open(row.file_url, '_blank')
  } else {
    ElMessage.warning('暂无发票文件')
  }
}

const handleCancel = async (row: any) => {
  await ElMessageBox.confirm('确定作废该发票？', '提示')
  await request.post(`/operator/invoices/${row.id}/cancel`)
  ElMessage.success('已作废')
  fetchList()
}

onMounted(fetchList)
</script>

<style scoped>
.invoice-page { padding: 20px; }
.page-header { margin-bottom: 16px; }
</style>
