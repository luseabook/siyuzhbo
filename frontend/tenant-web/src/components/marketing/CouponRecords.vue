<template>
  <el-dialog
    v-model="dialogVisible"
    :title="coupon ? `${coupon.name} - 领取记录` : '领取记录'"
    width="900px"
    :close-on-click-modal="false"
    @close="handleClose"
    @open="loadRecords"
  >
    <!-- 统计信息 -->
    <div class="record-stats" v-if="coupon">
      <el-row :gutter="20">
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">发放总量</div>
            <div class="stat-value">{{ coupon.total > 0 ? coupon.total : '不限量' }}</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">剩余数量</div>
            <div class="stat-value">{{ coupon.total > 0 ? coupon.remain : '-' }}</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">已领取</div>
            <div class="stat-value highlight">{{ coupon.receive_count }}</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-label">已使用</div>
            <div class="stat-value success">{{ coupon.use_count }}</div>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 筛选 -->
    <div class="filter-bar">
      <el-radio-group v-model="filter.status" @change="search">
        <el-radio-button value="">全部</el-radio-button>
        <el-radio-button value="unused">未使用</el-radio-button>
        <el-radio-button value="used">已使用</el-radio-button>
        <el-radio-button value="expired">已过期</el-radio-button>
      </el-radio-group>
    </div>

    <!-- 记录列表 -->
    <el-table :data="records" v-loading="loading" border stripe max-height="400">
      <el-table-column prop="user_name" label="用户" width="120">
        <template #default="{ row }">
          {{ row.user_name || row.user_id }}
        </template>
      </el-table-column>
      <el-table-column prop="source_name" label="来源" width="100">
        <template #default="{ row }">
          <el-tag size="small" :type="getSourceType(row.source)">
            {{ row.source_name }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="received_at" label="领取时间" width="170">
        <template #default="{ row }">
          {{ formatDateTime(row.received_at) }}
        </template>
      </el-table-column>
      <el-table-column prop="status_name" label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="getUserCouponStatusType(row.status)" size="small">
            {{ row.status_name }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="order_no" label="使用订单" width="180">
        <template #default="{ row }">
          <el-link v-if="row.order_no" type="primary" @click="viewOrder(row.order_id)">
            {{ row.order_no }}
          </el-link>
          <span v-else class="text-muted">-</span>
        </template>
      </el-table-column>
      <el-table-column prop="used_at" label="使用时间" width="170">
        <template #default="{ row }">
          <span v-if="row.used_at">{{ formatDateTime(row.used_at) }}</span>
          <span v-else class="text-muted">-</span>
        </template>
      </el-table-column>
      <el-table-column label="有效期" min-width="200">
        <template #default="{ row }">
          <div class="date-range">
            {{ formatDate(row.use_start_time) }} 至 {{ formatDate(row.use_end_time) }}
          </div>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <div class="pagination-wrapper">
      <el-pagination
        v-model:current-page="filter.page"
        v-model:page-size="filter.page_size"
        :page-sizes="[10, 20, 50]"
        :total="total"
        layout="total, sizes, prev, pager, next"
        @size-change="loadRecords"
        @current-change="loadRecords"
      />
    </div>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">关闭</el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  getCouponRecords,
  getUserCouponStatusType,
  type Coupon,
  type UserCoupon,
  type UserCouponFilter,
  type UserCouponSource
} from '@/api/coupon'

const props = defineProps<{
  visible: boolean
  coupon: Coupon | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

const router = useRouter()
const records = ref<UserCoupon[]>([])
const loading = ref(false)
const total = ref(0)

const filter = reactive<UserCouponFilter>({
  status: '',
  page: 1,
  page_size: 10
})

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

// Watch for coupon changes
watch(() => props.coupon, () => {
  if (props.visible && props.coupon) {
    filter.page = 1
    filter.status = ''
    loadRecords()
  }
})

function formatDateTime(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

function formatDate(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  })
}

function getSourceType(source: UserCouponSource): 'primary' | 'success' | 'warning' | 'info' {
  const types: Record<UserCouponSource, 'primary' | 'success' | 'warning' | 'info'> = {
    claim: 'primary',
    admin: 'warning',
    activity: 'success',
    system: 'info'
  }
  return types[source] || 'info'
}

async function loadRecords() {
  if (!props.coupon) return

  loading.value = true
  try {
    const params: UserCouponFilter = {
      page: filter.page,
      page_size: filter.page_size
    }
    if (filter.status) {
      params.status = filter.status as any
    }

    const res = await getCouponRecords(props.coupon.id, params)
    records.value = res.list || []
    total.value = res.total || 0
  } catch (error) {
    console.error('Failed to load records:', error)
    ElMessage.error('加载记录失败')
  } finally {
    loading.value = false
  }
}

function search() {
  filter.page = 1
  loadRecords()
}

function viewOrder(orderId: string) {
  if (orderId) {
    router.push(`/order/detail/${orderId}`)
    handleClose()
  }
}

function handleClose() {
  emit('update:visible', false)
}
</script>

<style scoped>
.record-stats {
  background: #f5f7fa;
  padding: 16px;
  border-radius: 8px;
  margin-bottom: 16px;
}

.stat-item {
  text-align: center;
}

.stat-label {
  font-size: 13px;
  color: #909399;
  margin-bottom: 4px;
}

.stat-value {
  font-size: 20px;
  font-weight: 600;
  color: #303133;
}

.stat-value.highlight {
  color: #409eff;
}

.stat-value.success {
  color: #67c23a;
}

.filter-bar {
  margin-bottom: 16px;
}

.date-range {
  font-size: 13px;
  color: #606266;
}

.text-muted {
  color: #909399;
}

.pagination-wrapper {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
}
</style>
