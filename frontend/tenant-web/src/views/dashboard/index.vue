<template>
  <div class="dashboard">
    <!-- 流量余额提醒卡片 -->
    <div class="traffic-balance-section">
      <TrafficBalanceCard ref="trafficCardRef" />
    </div>

    <!-- 统计卡片 -->
    <el-row :gutter="20" class="stat-cards">
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">今日销售额</div>
              <div class="stat-value">¥{{ formatNumber(stats.todaySales) }}</div>
              <div class="stat-compare">
                <span :class="stats.salesGrowth >= 0 ? 'up' : 'down'">
                  {{ stats.salesGrowth >= 0 ? '↑' : '↓' }} {{ Math.abs(stats.salesGrowth) }}%
                </span>
                <span class="compare-text">较昨日</span>
              </div>
            </div>
            <div class="stat-icon sales">
              <el-icon><Money /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">今日订单数</div>
              <div class="stat-value">{{ stats.todayOrders }}</div>
              <div class="stat-compare">
                <span :class="stats.ordersGrowth >= 0 ? 'up' : 'down'">
                  {{ stats.ordersGrowth >= 0 ? '↑' : '↓' }} {{ Math.abs(stats.ordersGrowth) }}%
                </span>
                <span class="compare-text">较昨日</span>
              </div>
            </div>
            <div class="stat-icon orders">
              <el-icon><Document /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">今日新增用户</div>
              <div class="stat-value">{{ stats.todayUsers }}</div>
              <div class="stat-compare">
                <span :class="stats.usersGrowth >= 0 ? 'up' : 'down'">
                  {{ stats.usersGrowth >= 0 ? '↑' : '↓' }} {{ Math.abs(stats.usersGrowth) }}%
                </span>
                <span class="compare-text">较昨日</span>
              </div>
            </div>
            <div class="stat-icon users">
              <el-icon><User /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">今日直播场次</div>
              <div class="stat-value">{{ stats.todayLives }}</div>
              <div class="stat-compare">
                <span class="neutral">累计观看 {{ stats.todayViews }} 人次</span>
              </div>
            </div>
            <div class="stat-icon lives">
              <el-icon><VideoCamera /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 快捷入口 -->
    <el-card class="quick-entry-card" shadow="never">
      <template #header>
        <span>快捷入口</span>
      </template>
      <el-row :gutter="20">
        <el-col :span="3" v-for="item in quickEntries" :key="item.path">
          <div class="entry-item" @click="$router.push(item.path)">
            <div class="entry-icon" :style="{ background: item.color }">
              <el-icon><component :is="item.icon" /></el-icon>
            </div>
            <div class="entry-name">{{ item.name }}</div>
          </div>
        </el-col>
      </el-row>
    </el-card>

    <!-- 图表区域 -->
    <el-row :gutter="20" class="charts-row">
      <el-col :span="12">
        <DashboardCharts ref="chartsRef" />
      </el-col>
      <el-col :span="12">
        <!-- 商品销售排行 -->
        <el-card shadow="never" class="rank-card">
          <template #header>
            <div class="chart-header">
              <div class="chart-title">
                <span class="title-bar"></span>
                <span>商品销售排行</span>
              </div>
              <el-radio-group v-model="productRankRange" size="small" @change="fetchProductRank">
                <el-radio-button label="today">今日</el-radio-button>
                <el-radio-button label="7">近7天</el-radio-button>
                <el-radio-button label="30">近30天</el-radio-button>
              </el-radio-group>
            </div>
          </template>
          <el-table :data="productRankList" style="width: 100%" size="small" max-height="300">
            <el-table-column label="排名" width="60" align="center">
              <template #default="{ $index }">
                <span :class="['rank-badge', `rank-${$index + 1}`]">{{ $index + 1 }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="name" label="商品名称" min-width="150" show-overflow-tooltip />
            <el-table-column prop="quantity" label="销量" width="80" align="right" />
            <el-table-column label="销售额" width="100" align="right">
              <template #default="{ row }">
                ¥{{ row.amount.toFixed(2) }}
              </template>
            </el-table-column>
          </el-table>
        </el-card>

        <!-- 待处理事项 -->
        <el-card shadow="never" class="todo-card">
          <template #header>
            <span>待处理事项</span>
          </template>
          <div class="todo-list">
            <div class="todo-item" @click="$router.push('/order/list?status=pending_ship')">
              <div class="todo-label">待发货订单</div>
              <div class="todo-count">{{ todos.pendingShip }}</div>
            </div>
            <div class="todo-item" @click="$router.push('/afterSale/list?status=pending')">
              <div class="todo-label">待处理售后</div>
              <div class="todo-count">{{ todos.pendingAftersale }}</div>
            </div>
            <div class="todo-item" @click="$router.push('/distribution/promoter?status=pending')">
              <div class="todo-label">待审核提现</div>
              <div class="todo-count">{{ todos.pendingWithdraw }}</div>
            </div>
            <div class="todo-item" @click="$router.push('/product/list?stock=low')">
              <div class="todo-label">库存预警商品</div>
              <div class="todo-count">{{ todos.lowStock }}</div>
            </div>
          </div>
        </el-card>

        <!-- 直播状态 -->
        <el-card shadow="never" class="live-card">
          <template #header>
            <div class="card-header">
              <span>直播状态</span>
              <el-button type="primary" link @click="$router.push('/live/list')">查看全部</el-button>
            </div>
          </template>
          <div v-if="liveRooms.length === 0" class="empty-state">
            <el-empty description="暂无直播" :image-size="60" />
          </div>
          <div v-else class="live-list">
            <div v-for="room in liveRooms" :key="room.id" class="live-item">
              <el-image :src="room.cover" class="live-cover" fit="cover">
                <template #error>
                  <div class="image-placeholder">
                    <el-icon><VideoCamera /></el-icon>
                  </div>
                </template>
              </el-image>
              <div class="live-info">
                <div class="live-name">{{ room.name }}</div>
                <div class="live-meta">
                  <el-tag :type="room.status === 'living' ? 'danger' : 'info'" size="small">
                    {{ room.status === 'living' ? '直播中' : '待开播' }}
                  </el-tag>
                  <span class="live-time">{{ room.scheduledTime }}</span>
                </div>
              </div>
              <el-button type="primary" size="small" @click="goToLiveScreen(room.id)">
                进入中控
              </el-button>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Money, Document, User, VideoCamera } from '@element-plus/icons-vue'
import DashboardCharts from '@/components/dashboard/DashboardCharts.vue'
import TrafficBalanceCard from '@/components/dashboard/TrafficBalanceCard.vue'
import { getDashboardOverview, getProductRank } from '@/api/dashboard'

const router = useRouter()

// Stats data
const stats = ref({
  todaySales: 0,
  salesGrowth: 0,
  todayOrders: 0,
  ordersGrowth: 0,
  todayUsers: 0,
  usersGrowth: 0,
  todayLives: 0,
  todayViews: 0
})

// Todo items
const todos = ref({
  pendingShip: 0,
  pendingAftersale: 0,
  pendingWithdraw: 0,
  lowStock: 0
})

// Live rooms
const liveRooms = ref<any[]>([])

// Product rank
const productRankRange = ref('30')
const productRankList = ref<any[]>([])

// Charts ref
const chartsRef = ref()

// Traffic card ref
const trafficCardRef = ref()

// Quick entries
const quickEntries = [
  { name: '商品管理', path: '/product/list', icon: 'Goods', color: '#409eff' },
  { name: '订单管理', path: '/order/list', icon: 'Document', color: '#67c23a' },
  { name: '直播管理', path: '/live/list', icon: 'VideoCamera', color: '#e6a23c' },
  { name: '会员管理', path: '/user/member', icon: 'User', color: '#f56c6c' },
  { name: '推广员', path: '/distribution/promoter', icon: 'Share', color: '#909399' },
  { name: '分销配置', path: '/distribution/config', icon: 'Money', color: '#b37feb' },
  { name: '消息管理', path: '/message/list', icon: 'Message', color: '#36cfc9' },
  { name: '系统设置', path: '/settings/shop', icon: 'Setting', color: '#597ef7' }
]

/**
 * Format number for display
 */
const formatNumber = (num: number) => {
  if (num >= 10000) {
    return (num / 10000).toFixed(2) + '万'
  }
  return num.toFixed(2)
}

/**
 * Fetch dashboard overview data
 */
const fetchDashboardData = async () => {
  try {
    const response = await getDashboardOverview()
    stats.value = {
      todaySales: response.stats.today_sales,
      salesGrowth: response.stats.sales_growth,
      todayOrders: response.stats.today_orders,
      ordersGrowth: response.stats.orders_growth,
      todayUsers: response.stats.today_users,
      usersGrowth: response.stats.users_growth,
      todayLives: response.stats.today_lives,
      todayViews: response.stats.today_views
    }
    todos.value = {
      pendingShip: response.todos.pending_ship,
      pendingAftersale: response.todos.pending_aftersale,
      pendingWithdraw: response.todos.pending_withdraw,
      lowStock: response.todos.low_stock
    }
    liveRooms.value = response.live_rooms.map(room => ({
      id: room.id,
      name: room.name,
      cover: room.cover,
      status: room.status,
      scheduledTime: room.scheduled_time
    }))
  } catch (error) {
    // API失败时显示0
    stats.value = {
      todaySales: 0,
      salesGrowth: 0,
      todayOrders: 0,
      ordersGrowth: 0,
      todayUsers: 0,
      usersGrowth: 0,
      todayLives: 0,
      todayViews: 0
    }
    todos.value = {
      pendingShip: 0,
      pendingAftersale: 0,
      pendingWithdraw: 0,
      lowStock: 0
    }
    liveRooms.value = []
  }
}

/**
 * Fetch product rank data
 */
const fetchProductRank = async () => {
  try {
    const response = await getProductRank(productRankRange.value, 5)
    productRankList.value = response.items.map(item => ({
      id: item.id,
      name: item.name,
      quantity: item.quantity,
      amount: item.amount
    }))
  } catch (error) {
    // API失败时显示空列表
    productRankList.value = []
  }
}

/**
 * Navigate to live screen
 */
const goToLiveScreen = (roomId: string) => {
  router.push(`/live/screen/${roomId}`)
}

// Lifecycle
onMounted(() => {
  fetchDashboardData()
  fetchProductRank()
})
</script>

<style scoped lang="scss">
.dashboard {
  padding: 20px;
}

.stat-cards {
  margin-bottom: 20px;
}

.traffic-balance-section {
  margin-bottom: 20px;
}

.stat-card {
  .stat-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .stat-title {
    color: #909399;
    font-size: 14px;
    margin-bottom: 8px;
  }
  .stat-value {
    font-size: 28px;
    font-weight: 600;
    color: #303133;
  }
  .stat-compare {
    margin-top: 8px;
    font-size: 12px;
    .up { color: #67c23a; }
    .down { color: #f56c6c; }
    .neutral { color: #909399; }
    .compare-text { color: #909399; margin-left: 4px; }
  }
  .stat-icon {
    width: 60px;
    height: 60px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 28px;
    color: #fff;
    &.sales { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); }
    &.orders { background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%); }
    &.users { background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%); }
    &.lives { background: linear-gradient(135deg, #fa709a 0%, #fee140 100%); }
  }
}

.quick-entry-card {
  margin-bottom: 20px;
  .entry-item {
    text-align: center;
    cursor: pointer;
    padding: 16px 0;
    border-radius: 8px;
    transition: background 0.3s;
    &:hover { background: #f5f7fa; }
  }
  .entry-icon {
    width: 48px;
    height: 48px;
    border-radius: 12px;
    display: flex;
    align-items: center;
    justify-content: center;
    margin: 0 auto 8px;
    font-size: 24px;
    color: #fff;
  }
  .entry-name {
    font-size: 13px;
    color: #606266;
  }
}

.charts-row {
  .el-col {
    display: flex;
    flex-direction: column;
    gap: 20px;
  }
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.chart-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  
  .title-bar {
    width: 4px;
    height: 16px;
    background: #409eff;
    border-radius: 2px;
  }
}

.rank-card {
  .rank-badge {
    display: inline-block;
    width: 24px;
    height: 24px;
    line-height: 24px;
    text-align: center;
    border-radius: 50%;
    font-size: 12px;
    font-weight: bold;
    
    &.rank-1 {
      background: linear-gradient(135deg, #ff6b6b, #ee5a5a);
      color: #fff;
    }
    &.rank-2 {
      background: linear-gradient(135deg, #ffa94d, #ff922b);
      color: #fff;
    }
    &.rank-3 {
      background: linear-gradient(135deg, #ffd43b, #fab005);
      color: #fff;
    }
    &.rank-4, &.rank-5 {
      background: #e9ecef;
      color: #666;
    }
  }
}

.todo-card {
  .todo-list {
    .todo-item {
      display: flex;
      justify-content: space-between;
      align-items: center;
      padding: 12px 0;
      border-bottom: 1px solid #ebeef5;
      cursor: pointer;
      transition: background 0.3s;
      &:hover { background: #f5f7fa; margin: 0 -20px; padding: 12px 20px; }
      &:last-child { border-bottom: none; }
    }
    .todo-label {
      font-size: 14px;
      color: #606266;
    }
    .todo-count {
      font-size: 18px;
      font-weight: 600;
      color: #f56c6c;
    }
  }
}

.live-card {
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  
  .empty-state {
    padding: 20px 0;
  }
  
  .live-list {
    .live-item {
      display: flex;
      align-items: center;
      padding: 12px 0;
      border-bottom: 1px solid #ebeef5;
      &:last-child { border-bottom: none; }
    }
    .live-cover {
      width: 80px;
      height: 45px;
      border-radius: 4px;
      margin-right: 12px;
      background: #f5f7fa;
    }
    .image-placeholder {
      width: 100%;
      height: 100%;
      display: flex;
      align-items: center;
      justify-content: center;
      color: #c0c4cc;
      font-size: 20px;
    }
    .live-info {
      flex: 1;
    }
    .live-name {
      font-size: 14px;
      color: #303133;
      margin-bottom: 4px;
    }
    .live-meta {
      display: flex;
      align-items: center;
      gap: 8px;
    }
    .live-time {
      font-size: 12px;
      color: #909399;
    }
  }
}
</style>
