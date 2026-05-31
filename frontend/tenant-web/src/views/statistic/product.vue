<template>
  <!-- 商品统计页面 -->
  <div class="product-statistics">
    <!-- 商品概况区域 -->
    <el-card :bordered="false" shadow="never" class="stat-card">
      <div class="card-header">
        <div class="header-title">商品概况</div>
        <div class="header-actions">
          <span class="filter-label">时间筛选：</span>
          <el-date-picker
            v-model="timeVal"
            type="datetimerange"
            :editable="false"
            :clearable="false"
            format="YYYY/MM/DD"
            value-format="YYYY/MM/DD"
            range-separator="-"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            :shortcuts="dateShortcuts"
            class="date-picker"
            @change="onTimeChange"
          />
          <el-button type="primary" @click="onSearch">查询</el-button>
          <el-button type="primary" @click="onExport">导出</el-button>
        </div>
      </div>

      <!-- 指标卡片区域 -->
      <div class="stat-items">
        <div
          v-for="(item, index) in statList"
          :key="index"
          class="stat-item-wrapper"
        >
          <StatCard
            :name="item.name"
            :value="item.list.num"
            :percent="item.list.percent"
            :icon="item.icon"
            :color-index="index"
            :tooltip="item.txt"
          />
        </div>
      </div>

      <!-- 趋势图表 -->
      <div ref="trendChartRef" class="trend-chart" v-loading="loading.trend"></div>
    </el-card>

    <!-- 商品排行区域 -->
    <el-card :bordered="false" shadow="never" class="stat-card ranking-card">
      <div class="card-header">
        <div class="header-title">商品排行</div>
        <div class="header-actions">
          <span class="filter-label">商品分类：</span>
          <el-cascader
            v-model="rankForm.cate_id"
            :options="categoryOptions"
            :props="{ emitPath: false, multiple: true, checkStrictly: true }"
            placeholder="请选择商品分类"
            clearable
            filterable
            class="category-cascader"
            @change="onRankSearch"
          />
          <span class="filter-label">统计类型：</span>
          <el-select v-model="rankForm.sort" class="sort-select" @change="onRankSearch">
            <el-option
              v-for="item in sortOptions"
              :key="item.val"
              :label="item.name"
              :value="item.val"
            />
          </el-select>
          <span class="filter-label">时间筛选：</span>
          <el-date-picker
            v-model="rankTimeVal"
            type="datetimerange"
            :editable="false"
            :clearable="false"
            format="YYYY/MM/DD"
            value-format="YYYY/MM/DD"
            range-separator="-"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            :shortcuts="dateShortcuts"
            class="date-picker"
            @change="onRankTimeChange"
          />
          <el-button type="primary" @click="onRankSearch">查询</el-button>
        </div>
      </div>

      <!-- 商品排行表格 -->
      <el-table
        :data="rankList"
        :loading="loading.rank"
        highlight-row
        style="width: 100%"
      >
        <el-table-column label="商品图片" width="80">
          <template #default="{ row }">
            <div class="product-image">
              <el-image :src="row.image" class="img-thumbnail" fit="cover" :preview-src-list="row.image ? [row.image] : []" preview-teleported />
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="store_name" label="商品名称" min-width="180" />
        <el-table-column prop="visit" label="浏览量" min-width="100" />
        <el-table-column prop="user" label="访客数" min-width="100" />
        <el-table-column prop="cart" label="加购件数" min-width="100" />
        <el-table-column prop="orders" label="下单件数" min-width="100" />
        <el-table-column prop="pay" label="支付件数" min-width="100" />
        <el-table-column prop="price" label="支付金额" min-width="100" />
        <el-table-column label="毛利率(%)" min-width="100">
          <template #default="{ row }">
            {{ (row.profit * 100).toFixed(2) }}%
          </template>
        </el-table-column>
        <el-table-column prop="collect" label="收藏数" min-width="100" />
        <el-table-column label="访客-支付转化率(%)" min-width="140">
          <template #default="{ row }">
            {{ (row.changes * 100).toFixed(2) }}%
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import * as echarts from 'echarts'
import StatCard from './components/StatCard.vue'
import {
  getProductBasicStats,
  getProductTrendData,
  getProductRankingList,
  exportProductStats,
  type ProductBasicStats,
  type ProductRankItem
} from '@/api/statistic'
import { buildCsv, downloadCsv } from '@/utils/csvExport'

// 日期快捷选项
const dateShortcuts = [
  {
    text: '今天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setHours(0, 0, 0, 0)
      return [start, end]
    }
  },
  {
    text: '昨天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 1)
      start.setHours(0, 0, 0, 0)
      end.setDate(end.getDate() - 1)
      end.setHours(23, 59, 59, 999)
      return [start, end]
    }
  },
  {
    text: '最近7天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 6)
      return [start, end]
    }
  },
  {
    text: '最近30天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 29)
      return [start, end]
    }
  },
  {
    text: '上月',
    value: () => {
      const end = new Date()
      const start = new Date()
      const day = new Date(start.getFullYear(), start.getMonth(), 0).getDate()
      start.setMonth(start.getMonth() - 1, 1)
      end.setMonth(end.getMonth() - 1, day)
      return [start, end]
    }
  },
  {
    text: '本月',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(1)
      return [start, end]
    }
  },
  {
    text: '本年',
    value: () => {
      const end = new Date()
      const start = new Date(end.getFullYear(), 0, 1)
      return [start, end]
    }
  }
]

// 排序选项
const sortOptions = [
  { val: 'visit', name: '浏览量' },
  { val: 'user', name: '访客数' },
  { val: 'cart', name: '加购件数' },
  { val: 'orders', name: '下单件数' },
  { val: 'price', name: '支付金额' },
  { val: 'profit', name: '毛利率' },
  { val: 'collect', name: '收藏数' },
  { val: 'changes', name: '访客-支付转化率' }
]

// 时间选择
const timeVal = ref<[string, string]>(['', ''])
const rankTimeVal = ref<[string, string]>(['', ''])
const dataTime = ref('')
const rankDataTime = ref('')

// 加载状态
const loading = reactive({
  basic: false,
  trend: false,
  rank: false
})

// 统计数据列表
const statList = ref<Array<{
  name: string
  icon: string
  list: { num: number | string; percent: number }
  txt: string
}>>([])

// 排行表单
const rankForm = reactive({
  sort: 'visit',
  cate_id: [] as number[],
  data: ''
})

// 分类选项
const categoryOptions = ref<any[]>([])

// 排行列表
const rankList = ref<ProductRankItem[]>([])

// 图表
const trendChartRef = ref<HTMLElement>()
let trendChart: echarts.ECharts | null = null

// 初始化默认时间（近30天）
function initDefaultTime() {
  const end = new Date()
  const start = new Date()
  start.setDate(start.getDate() - 29)
  
  const formatDate = (d: Date) => {
    const y = d.getFullYear()
    const m = String(d.getMonth() + 1).padStart(2, '0')
    const day = String(d.getDate()).padStart(2, '0')
    return `${y}/${m}/${day}`
  }
  
  timeVal.value = [formatDate(start), formatDate(end)]
  rankTimeVal.value = [formatDate(start), formatDate(end)]
  dataTime.value = timeVal.value.join('-')
  rankDataTime.value = rankTimeVal.value.join('-')
  rankForm.data = rankDataTime.value
}

// 时间变化
function onTimeChange() {
  if (timeVal.value && timeVal.value[0] && timeVal.value[1]) {
    dataTime.value = timeVal.value.join('-')
  }
}

function onRankTimeChange() {
  if (rankTimeVal.value && rankTimeVal.value[0] && rankTimeVal.value[1]) {
    rankDataTime.value = rankTimeVal.value.join('-')
    rankForm.data = rankDataTime.value
  }
}

// 查询
function onSearch() {
  fetchBasicStats()
  fetchTrendData()
}

function onRankSearch() {
  fetchRankList()
}

// 导出
async function onExport() {
  try {
    const res = await exportProductStats(dataTime.value, {
      sort: rankForm.sort,
      cate_id: rankForm.cate_id,
      limit: 10000
    })
    const keys = res.filekey || []
    const headers = res.header || []
    if (keys.length === 0 || headers.length === 0) {
      ElMessage.warning('暂无可导出数据')
      return
    }

    const columns = keys.map((key, index) => ({
      key,
      header: headers[index] || key
    }))
    downloadCsv(res.filename || 'product_stats.csv', buildCsv(columns, res.export || []))
    ElMessage.success('导出成功')
  } catch {
    ElMessage.error('导出失败')
  }
}

// 获取基础统计数据
async function fetchBasicStats() {
  loading.basic = true
  try {
    const res = await getProductBasicStats(dataTime.value)
    updateStatList(res)
  } catch {
    // API调用失败时显示空数据
    updateStatList(getEmptyBasicStats())
  } finally {
    loading.basic = false
  }
}

// 获取空的基础统计数据
function getEmptyBasicStats(): ProductBasicStats {
  return {
    browse: { num: 0, percent: 0 },
    user: { num: 0, percent: 0 },
    cart: { num: 0, percent: 0 },
    order: { num: 0, percent: 0 },
    pay: { num: 0, percent: 0 },
    payPrice: { num: 0, percent: 0 },
    cost: { num: 0, percent: 0 },
    refundPrice: { num: 0, percent: 0 },
    refund: { num: 0, percent: 0 },
    payPercent: { num: '0%', percent: 0 }
  }
}

// 更新统计列表
function updateStatList(data: ProductBasicStats) {
  statList.value = [
    { name: '商品浏览量', icon: 'iconshangpinliulanliang', list: data.browse, txt: '在选定条件下，所有商品详情页被访问的次数，一个人在统计时间内访问多次记为多次' },
    { name: '商品访客数', icon: 'iconshangpinfangkeshu', list: data.user, txt: '在选定条件下，访问任何商品详情页的人数，一个人在统计时间范围内访问多次只记为一个' },
    { name: '加购件数', icon: 'iconjiagoujianshu', list: data.cart, txt: '在选定条件下，添加商品进入购物车的商品件数' },
    { name: '下单件数', icon: 'iconxiadanjianshu', list: data.order, txt: '在选定条件下，成功下单的商品件数之和' },
    { name: '支付件数', icon: 'iconzhifujianshu', list: data.pay, txt: '在选定条件下，成功付款订单的商品件数之和' },
    { name: '支付金额', icon: 'iconzhifujine', list: data.payPrice, txt: '在选定条件下，成功付款订单的商品金额之和' },
    { name: '成本金额', icon: 'iconchengbenjine', list: data.cost, txt: '在选定条件下，成功付款订单的商品成本金额之和' },
    { name: '退款金额', icon: 'icontuikuan', list: data.refundPrice, txt: '在选定条件下，成功退款的商品金额之和' },
    { name: '退款件数', icon: 'icontuikuanjianshu', list: data.refund, txt: '在选定条件下，成功退款的商品件数之和' },
    { name: '访客-支付转化率', icon: 'iconfangke-zhifuzhuanhuashuai', list: data.payPercent, txt: '在选定条件下，付款人数 / 访客数' }
  ]
}

// 获取趋势数据
async function fetchTrendData() {
  loading.trend = true
  try {
    const res = await getProductTrendData(dataTime.value)
    renderTrendChart(res.xAxis, res.series)
  } catch {
    // API调用失败时不渲染图表
  } finally {
    loading.trend = false
  }
}

// 渲染趋势图表
function renderTrendChart(xAxis: string[], series: any[]) {
  if (!trendChart) return
  
  const colors = ['#B37FEB', '#FFAB2B', '#1890FF', '#00C050']
  
  series.forEach((item, index) => {
    item.itemStyle = { color: colors[index % colors.length] }
  })
  
  trendChart.setOption({
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'cross', label: { backgroundColor: '#6a7985' } }
    },
    legend: { x: 'center', data: series.map(s => s.name) },
    grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
    toolbox: { show: true, right: '1.5%', feature: { saveAsImage: { name: '商品统计_' + Date.now() } } },
    xAxis: {
      type: 'category',
      boundaryGap: true,
      axisLabel: { interval: 0, rotate: 40, color: '#000000' },
      data: xAxis
    },
    yAxis: [
      { type: 'value', name: '金额', axisLine: { show: false }, axisTick: { show: false }, axisLabel: { color: '#7F8B9C' }, splitLine: { show: true, lineStyle: { color: '#F5F7F9' } } },
      { type: 'value', name: '数量', axisLine: { show: false }, axisTick: { show: false }, axisLabel: { color: '#7F8B9C' }, splitLine: { show: true, lineStyle: { color: '#F5F7F9' } } }
    ],
    series: series
  })
}

// 获取排行数据
async function fetchRankList() {
  loading.rank = true
  try {
    const res = await getProductRankingList({
      data: rankForm.data,
      sort: rankForm.sort,
      cate_id: rankForm.cate_id,
      limit: 10
    })
    // Ensure result is an array
    rankList.value = Array.isArray(res) ? res : []
  } catch {
    // API调用失败时显示空数据
    rankList.value = []
  } finally {
    loading.rank = false
  }
}

// 初始化图表
function initChart() {
  if (trendChartRef.value) {
    trendChart = echarts.init(trendChartRef.value)
  }
}

// 窗口resize
function handleResize() {
  trendChart?.resize()
}

onMounted(async () => {
  initDefaultTime()
  await nextTick()
  initChart()
  onSearch()
  onRankSearch()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  trendChart?.dispose()
  trendChart = null
})
</script>


<style scoped lang="scss">
.product-statistics {
  padding: 20px;
}

.stat-card {
  margin-bottom: 20px;
  position: relative;
  
  :deep(.el-card__body) {
    padding: 20px;
  }
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 20px;
}

.header-title {
  font-size: 16px;
  color: rgba(0, 0, 0, 0.85);
  font-weight: 500;
}

.header-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.filter-label {
  font-size: 12px;
  color: #606266;
}

.date-picker {
  width: 240px;
}

.category-cascader {
  width: 200px;
}

.sort-select {
  width: 140px;
}

.stat-items {
  display: flex;
  flex-wrap: wrap;
  margin-bottom: 20px;
}

.stat-item-wrapper {
  width: 20%;
  
  @media screen and (max-width: 1400px) {
    width: 25%;
  }
  
  @media screen and (max-width: 1200px) {
    width: 33.33%;
  }
  
  @media screen and (max-width: 900px) {
    width: 50%;
  }
}

.trend-chart {
  height: 400px;
  width: 100%;
}

.loading-spin {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
}

.ranking-card {
  .product-image {
    width: 50px;
    height: 50px;
    
    .img-thumbnail {
      width: 100%;
      height: 100%;
      object-fit: cover;
      border-radius: 4px;
      cursor: pointer;
    }
  }
}
</style>
