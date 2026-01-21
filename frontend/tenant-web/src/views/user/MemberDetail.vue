<template>
  <div class="member-detail" v-loading="loading">
    <el-page-header @back="goBack" :title="'返回会员列表'">
      <template #content>
        <span class="page-title">会员详情</span>
        <el-tag :type="getStatusType(member.status)" style="margin-left: 12px">
          {{ getStatusLabel(member.status) }}
        </el-tag>
      </template>
    </el-page-header>

    <div class="detail-content" v-if="member.id">
      <!-- 会员基本信息 -->
      <el-card class="detail-card">
        <template #header>
          <div class="card-header">
            <span>基本信息</span>
            <el-button size="small" type="primary" link @click="showMemberForm = true">
              编辑信息
            </el-button>
          </div>
        </template>
        <div class="member-profile">
          <el-avatar :size="80" :src="member.avatar || defaultAvatar" class="member-avatar" />
          <div class="member-info">
            <div class="member-name">
              {{ member.nickname }}
              <el-tag :color="getLevelColor(member.level)" effect="dark" size="small" style="margin-left: 8px">
                {{ getLevelLabel(member.level) }}
              </el-tag>
            </div>
            <div class="member-id">ID: {{ member.id }}</div>
          </div>
        </div>
        <el-descriptions :column="3" border style="margin-top: 20px">
          <el-descriptions-item label="手机号">{{ member.phone || '-' }}</el-descriptions-item>
          <el-descriptions-item label="真实姓名">{{ member.real_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="性别">{{ getGenderLabel(member.gender || 0) }}</el-descriptions-item>
          <el-descriptions-item label="生日">{{ member.birthday ? formatDate(member.birthday) : '-' }}</el-descriptions-item>
          <el-descriptions-item label="注册时间">{{ formatDateTime(member.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="最后登录">{{ member.last_login_at ? formatDateTime(member.last_login_at) : '-' }}</el-descriptions-item>
          <el-descriptions-item label="推荐人">{{ member.promoter_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="首次进入直播间">{{ member.first_room_time ? formatDateTime(member.first_room_time) : '-' }}</el-descriptions-item>
          <el-descriptions-item label="备注" :span="1">{{ member.remark || '-' }}</el-descriptions-item>
        </el-descriptions>
      </el-card>

      <!-- 消费统计 -->
      <el-card class="detail-card">
        <template #header><span>消费统计</span></template>
        <el-row :gutter="20">
          <el-col :span="8">
            <div class="stat-item">
              <div class="stat-value">¥{{ member.total_spent?.toFixed(2) || '0.00' }}</div>
              <div class="stat-label">累计消费</div>
            </div>
          </el-col>
          <el-col :span="8">
            <div class="stat-item">
              <div class="stat-value">{{ member.order_count || 0 }}</div>
              <div class="stat-label">订单数量</div>
            </div>
          </el-col>
          <el-col :span="8">
            <div class="stat-item">
              <div class="stat-value">¥{{ member.order_count ? (member.total_spent / member.order_count).toFixed(2) : '0.00' }}</div>
              <div class="stat-label">客单价</div>
            </div>
          </el-col>
        </el-row>
      </el-card>

      <!-- 标签页切换 -->
      <el-card class="detail-card">
        <el-tabs v-model="activeTab" @tab-change="handleTabChange">
          <!-- 消费记录 -->
          <el-tab-pane label="消费记录" name="orders">
            <el-table :data="orders" v-loading="ordersLoading" border>
              <el-table-column prop="order_no" label="订单号" width="180" />
              <el-table-column prop="status" label="状态" width="100">
                <template #default="{ row }">
                  <el-tag :type="getOrderStatusType(row.status)" size="small">
                    {{ getOrderStatusLabel(row.status) }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column label="商品" min-width="200">
                <template #default="{ row }">
                  <div v-if="row.items && row.items.length > 0">
                    {{ row.items[0].product_name }}
                    <span v-if="row.items.length > 1" class="more-items">等{{ row.items.length }}件商品</span>
                  </div>
                  <span v-else>-</span>
                </template>
              </el-table-column>
              <el-table-column prop="paid_amount" label="实付金额" width="120">
                <template #default="{ row }">¥{{ row.paid_amount?.toFixed(2) }}</template>
              </el-table-column>
              <el-table-column prop="created_at" label="下单时间" width="180">
                <template #default="{ row }">{{ formatDateTime(row.created_at) }}</template>
              </el-table-column>
              <el-table-column label="操作" width="100" fixed="right">
                <template #default="{ row }">
                  <el-button size="small" link type="primary" @click="viewOrder(row)">查看</el-button>
                </template>
              </el-table-column>
            </el-table>
            <div class="pagination-wrapper" v-if="ordersTotal > 0">
              <el-pagination
                v-model:current-page="ordersPage"
                :page-size="10"
                :total="ordersTotal"
                layout="total, prev, pager, next"
                @current-change="loadOrders"
              />
            </div>
            <el-empty v-if="!ordersLoading && orders.length === 0" description="暂无消费记录" />
          </el-tab-pane>

          <!-- 积分记录 - 暂未实现 -->
          <!-- <el-tab-pane label="积分记录" name="points">
            <el-table :data="pointsRecords" v-loading="pointsLoading" border>
              <el-table-column prop="type" label="类型" width="100">
                <template #default="{ row }">
                  <el-tag :type="getPointsTypeTag(row.type)" size="small">
                    {{ getPointsTypeLabel(row.type) }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="points" label="积分变动" width="120">
                <template #default="{ row }">
                  <span :class="row.points > 0 ? 'points-add' : 'points-sub'">
                    {{ row.points > 0 ? '+' : '' }}{{ row.points }}
                  </span>
                </template>
              </el-table-column>
              <el-table-column prop="balance" label="积分余额" width="120" />
              <el-table-column prop="source" label="来源" min-width="150" />
              <el-table-column prop="remark" label="备注" min-width="150">
                <template #default="{ row }">{{ row.remark || '-' }}</template>
              </el-table-column>
              <el-table-column prop="created_at" label="时间" width="180">
                <template #default="{ row }">{{ formatDateTime(row.created_at) }}</template>
              </el-table-column>
            </el-table>
            <div class="pagination-wrapper" v-if="pointsTotal > 0">
              <el-pagination
                v-model:current-page="pointsPage"
                :page-size="10"
                :total="pointsTotal"
                layout="total, prev, pager, next"
                @current-change="loadPointsRecords"
              />
            </div>
            <el-empty v-if="!pointsLoading && pointsRecords.length === 0" description="暂无积分记录" />
          </el-tab-pane> -->

          <!-- 优惠券列表 - 暂未实现 -->
          <!-- <el-tab-pane label="优惠券" name="coupons">
            <el-radio-group v-model="couponStatus" size="small" style="margin-bottom: 15px" @change="loadCoupons">
              <el-radio-button label="">全部</el-radio-button>
              <el-radio-button label="unused">未使用</el-radio-button>
              <el-radio-button label="used">已使用</el-radio-button>
              <el-radio-button label="expired">已过期</el-radio-button>
            </el-radio-group>
            <el-table :data="coupons" v-loading="couponsLoading" border>
              <el-table-column prop="name" label="优惠券名称" min-width="150" />
              <el-table-column prop="type" label="类型" width="100">
                <template #default="{ row }">{{ getCouponTypeLabel(row.type) }}</template>
              </el-table-column>
              <el-table-column label="优惠" width="120">
                <template #default="{ row }">
                  <span v-if="row.type === 'full_reduce'">减¥{{ row.value }}</span>
                  <span v-else-if="row.type === 'discount'">{{ row.value }}折</span>
                  <span v-else>¥{{ row.value }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="min_price" label="使用门槛" width="120">
                <template #default="{ row }">满¥{{ row.min_price }}</template>
              </el-table-column>
              <el-table-column prop="status" label="状态" width="100">
                <template #default="{ row }">
                  <el-tag :type="getCouponStatusType(row.status)" size="small">
                    {{ getCouponStatusLabel(row.status) }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column label="有效期" width="200">
                <template #default="{ row }">
                  {{ formatDate(row.use_start_time) }} ~ {{ formatDate(row.use_end_time) }}
                </template>
              </el-table-column>
            </el-table>
            <div class="pagination-wrapper" v-if="couponsTotal > 0">
              <el-pagination
                v-model:current-page="couponsPage"
                :page-size="10"
                :total="couponsTotal"
                layout="total, prev, pager, next"
                @current-change="loadCoupons"
              />
            </div>
            <el-empty v-if="!couponsLoading && coupons.length === 0" description="暂无优惠券" />
          </el-tab-pane> -->

          <!-- 会员标签 -->
          <el-tab-pane label="会员标签" name="tags">
            <div class="tags-container" v-loading="tagsLoading">
              <el-tag
                v-for="tag in memberTags"
                :key="tag.id"
                :color="tag.color"
                effect="dark"
                size="large"
                class="member-tag"
              >
                {{ tag.name }}
              </el-tag>
              <el-empty v-if="!tagsLoading && memberTags.length === 0" description="暂无标签" />
            </div>
          </el-tab-pane>
        </el-tabs>
      </el-card>
    </div>

    <!-- 编辑会员信息弹窗 -->
    <MemberForm
      v-model:visible="showMemberForm"
      :member-id="memberId"
      @success="handleMemberFormSuccess"
    />
  </div>
</template>


<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  getMember,
  getMemberOrders,
  getMemberPointsRecords,
  getMemberCoupons,
  getMemberTags,
  getLevelLabel,
  getLevelColor,
  getStatusLabel,
  getStatusType,
  getGenderLabel,
  type Member,
  type PointsRecord,
  type MemberCoupon
} from '@/api/member'
import MemberForm from '@/components/user/MemberForm.vue'

const route = useRoute()
const router = useRouter()

// Default avatar
const defaultAvatar = 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'

// State
const loading = ref(false)
const member = ref<Member>({} as Member)
const activeTab = ref('orders')

// Member form dialog
const showMemberForm = ref(false)
const memberId = computed(() => route.params.id as string)

// Orders state
const orders = ref<any[]>([])
const ordersLoading = ref(false)
const ordersPage = ref(1)
const ordersTotal = ref(0)

// Points state
const pointsRecords = ref<PointsRecord[]>([])
const pointsLoading = ref(false)
const pointsPage = ref(1)
const pointsTotal = ref(0)
const pointsBalance = computed(() => {
  if (pointsRecords.value.length > 0) {
    return pointsRecords.value[0].balance
  }
  return 0
})

// Coupons state
const coupons = ref<MemberCoupon[]>([])
const couponsLoading = ref(false)
const couponsPage = ref(1)
const couponsTotal = ref(0)
const couponStatus = ref('')

// Tags state
const memberTags = ref<any[]>([])
const tagsLoading = ref(false)

// Order status helpers
const ORDER_STATUS_MAP: Record<string, { label: string; type: string }> = {
  pending: { label: '待支付', type: 'warning' },
  paid: { label: '待发货', type: 'primary' },
  shipped: { label: '已发货', type: 'info' },
  completed: { label: '已完成', type: 'success' },
  cancelled: { label: '已取消', type: 'info' },
  refunding: { label: '退款中', type: 'danger' },
  refunded: { label: '已退款', type: 'info' }
}

function getOrderStatusLabel(status: string): string {
  return ORDER_STATUS_MAP[status]?.label || status
}

function getOrderStatusType(status: string): string {
  return ORDER_STATUS_MAP[status]?.type || 'info'
}

// Points type helpers
function getPointsTypeLabel(type: string): string {
  const map: Record<string, string> = {
    earn: '获得',
    spend: '消费',
    adjust: '调整'
  }
  return map[type] || type
}

function getPointsTypeTag(type: string): string {
  const map: Record<string, string> = {
    earn: 'success',
    spend: 'danger',
    adjust: 'warning'
  }
  return map[type] || 'info'
}

// Coupon helpers
function getCouponTypeLabel(type: string): string {
  const map: Record<string, string> = {
    full_reduce: '满减券',
    discount: '折扣券',
    product: '商品券'
  }
  return map[type] || type
}

function getCouponStatusLabel(status: string): string {
  const map: Record<string, string> = {
    unused: '未使用',
    used: '已使用',
    expired: '已过期'
  }
  return map[status] || status
}

function getCouponStatusType(status: string): string {
  const map: Record<string, string> = {
    unused: 'success',
    used: 'info',
    expired: 'danger'
  }
  return map[status] || 'info'
}

// Date formatters
function formatDate(dateStr: string): string {
  if (!dateStr) return '-'
  return dateStr.split('T')[0]
}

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

// Navigation
function goBack() {
  router.push('/user/member')
}

function viewOrder(order: any) {
  router.push(`/order/detail/${order.id}`)
}

// Load member data
async function loadMember() {
  const id = route.params.id as string
  if (!id) {
    ElMessage.error('会员ID不存在')
    router.push('/user/member')
    return
  }

  loading.value = true
  try {
    member.value = await getMember(id)
  } catch (error) {
    console.error('Failed to load member:', error)
    ElMessage.error('加载会员信息失败')
  } finally {
    loading.value = false
  }
}

// Load orders
async function loadOrders() {
  const memberId = route.params.id as string
  if (!memberId) return

  ordersLoading.value = true
  try {
    const result = await getMemberOrders(memberId, { page: ordersPage.value, per_page: 10 })
    orders.value = result.data || []
    ordersTotal.value = result.total || 0
  } catch (error) {
    console.error('Failed to load orders:', error)
    // Use empty array on error
    orders.value = []
    ordersTotal.value = 0
  } finally {
    ordersLoading.value = false
  }
}

// Load points records
async function loadPointsRecords() {
  const memberId = route.params.id as string
  if (!memberId) return

  pointsLoading.value = true
  try {
    const result = await getMemberPointsRecords(memberId, { page: pointsPage.value, per_page: 10 })
    pointsRecords.value = result.data || []
    pointsTotal.value = result.total || 0
  } catch (error) {
    console.error('Failed to load points records:', error)
    // Use empty array on error
    pointsRecords.value = []
    pointsTotal.value = 0
  } finally {
    pointsLoading.value = false
  }
}

// Load coupons
async function loadCoupons() {
  const memberId = route.params.id as string
  if (!memberId) return

  couponsLoading.value = true
  try {
    const result = await getMemberCoupons(memberId, { 
      status: couponStatus.value || undefined, 
      page: couponsPage.value, 
      per_page: 10 
    })
    coupons.value = result.data || []
    couponsTotal.value = result.total || 0
  } catch (error) {
    console.error('Failed to load coupons:', error)
    // Use empty array on error
    coupons.value = []
    couponsTotal.value = 0
  } finally {
    couponsLoading.value = false
  }
}

// Load tags
async function loadTags() {
  const memberId = route.params.id as string
  if (!memberId) return

  tagsLoading.value = true
  try {
    memberTags.value = await getMemberTags(memberId)
  } catch (error) {
    console.error('Failed to load tags:', error)
    memberTags.value = []
  } finally {
    tagsLoading.value = false
  }
}

// Handle tab change
function handleTabChange(tab: string) {
  switch (tab) {
    case 'orders':
      if (orders.value.length === 0) loadOrders()
      break
    case 'tags':
      if (memberTags.value.length === 0) loadTags()
      break
  }
}

// Handle member form success
async function handleMemberFormSuccess() {
  await loadMember()
  // Reload points records to get updated balance
  if (activeTab.value === 'points') {
    await loadPointsRecords()
  }
}

// Lifecycle
onMounted(() => {
  loadMember()
  loadOrders()
})
</script>

<style scoped>
.member-detail {
  padding: 20px;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
}

.detail-content {
  margin-top: 20px;
}

.detail-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.member-profile {
  display: flex;
  align-items: center;
  gap: 20px;
}

.member-avatar {
  flex-shrink: 0;
}

.member-info {
  flex: 1;
}

.member-name {
  font-size: 20px;
  font-weight: 600;
  margin-bottom: 8px;
}

.member-id {
  color: #909399;
  font-size: 14px;
}

.stat-item {
  text-align: center;
  padding: 20px;
  background: #f5f7fa;
  border-radius: 8px;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: #409eff;
  margin-bottom: 8px;
}

.stat-label {
  color: #909399;
  font-size: 14px;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.more-items {
  color: #909399;
  font-size: 12px;
  margin-left: 4px;
}

.points-add {
  color: #67c23a;
  font-weight: 500;
}

.points-sub {
  color: #f56c6c;
  font-weight: 500;
}

.tags-container {
  min-height: 100px;
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  padding: 10px 0;
}

.member-tag {
  font-size: 14px;
}
</style>
