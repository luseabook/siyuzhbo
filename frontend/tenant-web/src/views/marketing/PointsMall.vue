<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listPointsGoods, createPointsGoods, updatePointsGoods, deletePointsGoods, listExchangeRecords, type PointsGoods } from '@/api/marketing'

const activeTab = ref('goods')
const loading = ref(false)
const dialogVisible = ref(false)
const editingId = ref('')

// 商品列表
const goods = ref<PointsGoods[]>([])
const total = ref(0)
const page = ref(1)
const statusFilter = ref('')

const form = reactive<Partial<PointsGoods>>({
  name: '', image: '', points_price: 100, cash_price: 0,
  exchange_type: 'points_only', stock: 100, limit_per_user: 0,
  product_id: '', sort: 0, status: 'draft'
})

const resetForm = () => {
  Object.assign(form, {
    name: '', image: '', points_price: 100, cash_price: 0,
    exchange_type: 'points_only', stock: 100, limit_per_user: 0,
    product_id: '', sort: 0, status: 'draft'
  })
  editingId.value = ''
}

const fetchGoods = async () => {
  loading.value = true
  try {
    const res = await listPointsGoods({ status: statusFilter.value, page: page.value, page_size: 20 })
    const data = (res as any).data || res
    goods.value = data.items || []
    total.value = data.total || 0
  } catch {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

const handleAdd = () => { resetForm(); dialogVisible.value = true }

const handleEdit = (row: PointsGoods) => {
  editingId.value = row.id
  Object.assign(form, row)
  dialogVisible.value = true
}

const handleDelete = async (row: PointsGoods) => {
  await ElMessageBox.confirm('确定删除该积分商品？', '提示', { type: 'warning' })
  try {
    await deletePointsGoods(row.id)
    ElMessage.success('删除成功')
    fetchGoods()
  } catch { ElMessage.error('删除失败') }
}

const handleSubmit = async () => {
  if (!form.name || !form.points_price) {
    ElMessage.warning('请填写商品名称和积分价格')
    return
  }
  try {
    if (editingId.value) {
      await updatePointsGoods(editingId.value, form)
      ElMessage.success('更新成功')
    } else {
      await createPointsGoods(form)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchGoods()
  } catch { ElMessage.error('操作失败') }
}

const handleToggleStatus = async (row: PointsGoods) => {
  const newStatus = row.status === 'on_sale' ? 'off_sale' : 'on_sale'
  await updatePointsGoods(row.id, { ...row, status: newStatus })
  ElMessage.success(newStatus === 'on_sale' ? '已上架' : '已下架')
  fetchGoods()
}

// 兑换记录
const exchangeRecords = ref<any[]>([])
const exchangeTotal = ref(0)
const exchangePage = ref(1)

const fetchExchangeRecords = async () => {
  loading.value = true
  try {
    const res = await listExchangeRecords({ page: exchangePage.value, page_size: 20 })
    const data = (res as any).data || res
    exchangeRecords.value = data.items || []
    exchangeTotal.value = data.total || 0
  } catch { ElMessage.error('加载兑换记录失败') }
  finally { loading.value = false }
}

const handleTabChange = (tab: string) => {
  if (tab === 'records') fetchExchangeRecords()
}

onMounted(fetchGoods)
</script>

<template>
  <div class="points-mall">
    <el-card shadow="never">
      <el-tabs v-model="activeTab" @tab-change="handleTabChange">
        <!-- 积分商品 -->
        <el-tab-pane label="积分商品" name="goods">
          <div style="display: flex; justify-content: space-between; margin-bottom: 16px">
            <el-radio-group v-model="statusFilter" @change="fetchGoods" size="small">
              <el-radio-button value="">全部</el-radio-button>
              <el-radio-button value="on_sale">上架中</el-radio-button>
              <el-radio-button value="off_sale">已下架</el-radio-button>
              <el-radio-button value="draft">草稿</el-radio-button>
            </el-radio-group>
            <el-button type="primary" @click="handleAdd">添加商品</el-button>
          </div>

          <el-table :data="goods" v-loading="loading" stripe>
            <el-table-column label="商品" min-width="200">
              <template #default="{ row }">
                <div style="display: flex; align-items: center; gap: 8px">
                  <el-image v-if="row.image" :src="row.image" style="width: 40px; height: 40px; border-radius: 4px" fit="cover" />
                  <span>{{ row.name }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="兑换价格" width="150">
              <template #default="{ row }">
                <span style="color: #e6a23c; font-weight: 600">{{ row.points_price }}积分</span>
                <span v-if="row.exchange_type === 'points_cash'" style="color: #909399"> + ¥{{ row.cash_price }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="stock" label="库存" width="80" />
            <el-table-column prop="sold_count" label="已兑" width="80" />
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <el-tag :type="row.status === 'on_sale' ? 'success' : row.status === 'draft' ? 'info' : 'warning'" size="small">
                  {{ row.status === 'on_sale' ? '上架' : row.status === 'draft' ? '草稿' : '下架' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="200" fixed="right">
              <template #default="{ row }">
                <el-button type="primary" link size="small" @click="handleEdit(row)">编辑</el-button>
                <el-button :type="row.status === 'on_sale' ? 'warning' : 'success'" link size="small" @click="handleToggleStatus(row)">
                  {{ row.status === 'on_sale' ? '下架' : '上架' }}
                </el-button>
                <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div style="display: flex; justify-content: flex-end; margin-top: 16px">
            <el-pagination :current-page="page" :page-size="20" :total="total" layout="total, prev, pager, next" @current-change="(p: number) => { page = p; fetchGoods() }" />
          </div>
        </el-tab-pane>

        <!-- 兑换记录 -->
        <el-tab-pane label="兑换记录" name="records">
          <el-table :data="exchangeRecords" v-loading="loading" stripe>
            <el-table-column prop="nickname" label="用户" min-width="120" />
            <el-table-column prop="goods_name" label="商品" min-width="150" />
            <el-table-column label="消耗积分" width="100">
              <template #default="{ row }">
                <span style="color: #f56c6c; font-weight: 600">-{{ row.points_cost }}</span>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <el-tag :type="row.status === 'completed' ? 'success' : 'info'" size="small">
                  {{ row.status === 'completed' ? '已完成' : '待处理' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="时间" width="180">
              <template #default="{ row }">{{ new Date(row.created_at).toLocaleString('zh-CN') }}</template>
            </el-table-column>
          </el-table>
          <div style="display: flex; justify-content: flex-end; margin-top: 16px">
            <el-pagination :current-page="exchangePage" :page-size="20" :total="exchangeTotal" layout="total, prev, pager, next" @current-change="(p: number) => { exchangePage = p; fetchExchangeRecords() }" />
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 商品编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑积分商品' : '添加积分商品'" width="580px" destroy-on-close>
      <el-form :model="form" label-width="110px">
        <el-form-item label="商品名称" required>
          <el-input v-model="form.name" placeholder="积分商品名称" />
        </el-form-item>
        <el-form-item label="商品图片">
          <el-input v-model="form.image" placeholder="图片URL" />
        </el-form-item>
        <el-form-item label="兑换方式">
          <el-radio-group v-model="form.exchange_type">
            <el-radio value="points_only">纯积分</el-radio>
            <el-radio value="points_cash">积分+现金</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="积分价格" required>
          <el-input-number v-model="form.points_price" :min="1" />
        </el-form-item>
        <el-form-item v-if="form.exchange_type === 'points_cash'" label="现金价格">
          <el-input-number v-model="form.cash_price" :min="0" :precision="2" />
        </el-form-item>
        <el-form-item label="库存">
          <el-input-number v-model="form.stock" :min="0" />
        </el-form-item>
        <el-form-item label="限购数量">
          <el-input-number v-model="form.limit_per_user" :min="0" />
          <span style="margin-left: 8px; color: #909399">0 = 不限购</span>
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.points-mall { padding: 20px; }
</style>
