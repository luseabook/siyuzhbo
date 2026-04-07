<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { listTransactions, type TransactionListParams, type AssetTransaction } from '@/api/points'

const loading = ref(false)
const tableData = ref<AssetTransaction[]>([])
const total = ref(0)

const queryParams = reactive<TransactionListParams>({
  asset_type: 'points',
  page: 1,
  page_size: 20,
  scene: '',
  user_id: '',
  start_date: '',
  end_date: ''
})

const dateRange = ref<[string, string] | null>(null)

const sceneOptions = [
  { label: '全部', value: '' },
  { label: '消费赠送', value: 'order_reward' },
  { label: '订单抵扣', value: 'order_deduct' },
  { label: '后台调整', value: 'admin_adjust' },
  { label: '积分兑换', value: 'convert' },
  { label: '签到', value: 'sign_in' }
]

const fetchData = async () => {
  loading.value = true
  if (dateRange.value) {
    queryParams.start_date = dateRange.value[0]
    queryParams.end_date = dateRange.value[1]
  } else {
    queryParams.start_date = ''
    queryParams.end_date = ''
  }
  try {
    const res = await listTransactions(queryParams)
    const data = (res as any).data || res
    tableData.value = data.items || []
    total.value = data.total || 0
  } catch {
    ElMessage.error('查询失败')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  queryParams.page = 1
  fetchData()
}

const handlePageChange = (page: number) => {
  queryParams.page = page
  fetchData()
}

const getSceneLabel = (scene: string) => {
  const map: Record<string, string> = {
    order_reward: '消费赠送',
    order_deduct: '订单抵扣',
    admin_adjust: '后台调整',
    convert: '积分兑换',
    sign_in: '签到',
    recharge: '充值',
    withdraw: '提现'
  }
  return map[scene] || scene
}

onMounted(fetchData)
</script>

<template>
  <div class="points-detail">
    <el-card shadow="never">
      <template #header>
        <span style="font-size: 16px; font-weight: 600">积分明细</span>
      </template>

      <!-- 筛选工具栏 -->
      <div class="filter-bar">
        <el-radio-group v-model="queryParams.asset_type" @change="handleSearch" style="margin-right: 16px">
          <el-radio-button value="points">积分</el-radio-button>
          <el-radio-button value="balance">余额</el-radio-button>
        </el-radio-group>

        <el-select v-model="queryParams.scene" placeholder="变动场景" clearable style="width: 150px; margin-right: 12px" @change="handleSearch">
          <el-option v-for="opt in sceneOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
        </el-select>

        <el-date-picker v-model="dateRange" type="daterange" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" style="margin-right: 12px" @change="handleSearch" />

        <el-button type="primary" @click="handleSearch">查询</el-button>
      </div>

      <!-- 数据表格 -->
      <el-table :data="tableData" v-loading="loading" stripe style="margin-top: 16px">
        <el-table-column label="用户" min-width="150">
          <template #default="{ row }">
            <div style="display: flex; align-items: center; gap: 8px">
              <el-avatar :src="row.avatar" :size="28" />
              <span>{{ row.nickname || '-' }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="变动场景" width="120">
          <template #default="{ row }">
            <el-tag :type="row.amount > 0 ? 'success' : 'danger'" size="small">
              {{ getSceneLabel(row.scene) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="变动数额" width="120">
          <template #default="{ row }">
            <span :style="{ color: row.amount > 0 ? '#67c23a' : '#f56c6c', fontWeight: 600 }">
              {{ row.amount > 0 ? '+' : '' }}{{ row.amount }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="balance_after" label="变动后余额" width="120" />
        <el-table-column prop="description" label="说明" min-width="200" />
        <el-table-column prop="admin_remark" label="备注" min-width="150" />
        <el-table-column label="时间" width="180">
          <template #default="{ row }">
            {{ new Date(row.created_at).toLocaleString('zh-CN') }}
          </template>
        </el-table-column>
      </el-table>

      <div style="display: flex; justify-content: flex-end; margin-top: 16px">
        <el-pagination
          v-model:current-page="queryParams.page"
          :page-size="queryParams.page_size"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.points-detail {
  padding: 20px;
}
.filter-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
