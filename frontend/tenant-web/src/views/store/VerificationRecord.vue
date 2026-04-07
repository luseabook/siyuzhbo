<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { listVerifications, listStores, type VerificationRecord, type Store } from '@/api/store'

const loading = ref(false)
const records = ref<VerificationRecord[]>([])
const total = ref(0)
const page = ref(1)
const storeFilter = ref('')
const storeOptions = ref<Store[]>([])

const fetchStoreOptions = async () => {
  try {
    const res = await listStores({ page: 1, page_size: 100 })
    const data = (res as any).data || res
    storeOptions.value = data.items || []
  } catch { /* silent */ }
}

const fetchRecords = async () => {
  loading.value = true
  try {
    const res = await listVerifications({ store_id: storeFilter.value, page: page.value, page_size: 20 })
    const data = (res as any).data || res
    records.value = data.items || []
    total.value = data.total || 0
  } catch { ElMessage.error('加载核销记录失败') }
  finally { loading.value = false }
}

onMounted(() => { fetchStoreOptions(); fetchRecords() })
</script>

<template>
  <div class="verification-records">
    <el-card shadow="never">
      <template #header><span>核销记录</span></template>

      <div style="margin-bottom: 16px">
        <el-select v-model="storeFilter" placeholder="筛选门店" clearable @change="fetchRecords" style="width: 200px">
          <el-option v-for="s in storeOptions" :key="s.id" :label="s.name" :value="s.id" />
        </el-select>
      </div>

      <el-table :data="records" v-loading="loading" stripe>
        <el-table-column prop="store_name" label="门店" min-width="150" />
        <el-table-column prop="clerk_name" label="核销员" width="100" />
        <el-table-column prop="order_no" label="订单号" width="180" />
        <el-table-column prop="verify_code" label="核销码" width="120" />
        <el-table-column label="金额" width="100">
          <template #default="{ row }">
            <span style="font-weight: 600; color: #e6a23c">¥{{ row.amount?.toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'verified' ? 'success' : 'info'" size="small">
              {{ row.status === 'verified' ? '已核销' : '已取消' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="核销时间" width="180">
          <template #default="{ row }">{{ new Date(row.verified_at).toLocaleString('zh-CN') }}</template>
        </el-table-column>
      </el-table>
      <div style="display: flex; justify-content: flex-end; margin-top: 16px">
        <el-pagination :current-page="page" :page-size="20" :total="total" layout="total, prev, pager, next" @current-change="(p: number) => { page = p; fetchRecords() }" />
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.verification-records { padding: 20px; }
</style>
