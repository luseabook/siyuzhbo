<template>
  <div class="promotion-page">
    <div class="page-header">
      <div>
        <h2>满减/满折促销</h2>
        <p class="page-desc">配置满减、满折、N元N件等促销活动，提升客单价</p>
      </div>
      <el-button type="primary" @click="openDialog()">新建促销</el-button>
    </div>

    <!-- 筛选 -->
    <el-card shadow="never" class="filter-card">
      <el-form :model="filter" inline>
        <el-form-item label="类型">
          <el-select v-model="filter.type" placeholder="全部" clearable style="width: 120px">
            <el-option label="满减" value="full_reduce" />
            <el-option label="满折" value="full_discount" />
            <el-option label="N元N件" value="n_piece_n_price" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filter.status" placeholder="全部" clearable style="width: 100px">
            <el-option label="草稿" value="draft" />
            <el-option label="进行中" value="active" />
            <el-option label="已暂停" value="paused" />
            <el-option label="已结束" value="ended" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadList">查询</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 列表 -->
    <el-card shadow="never">
      <el-table :data="list" v-loading="loading" stripe>
        <el-table-column prop="name" label="活动名称" min-width="160" />
        <el-table-column prop="type" label="类型" width="100">
          <template #default="{ row }">{{ typeMap[row.type] || row.type }}</template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="statusTagMap[row.status]" size="small">{{ statusMap[row.status] || row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="priority" label="优先级" width="70" />
        <el-table-column label="活动时间" width="180">
          <template #default="{ row }">
            {{ row.start_time ? formatDate(row.start_time) : '不限' }} ~
            {{ row.end_time ? formatDate(row.end_time) : '不限' }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="openDialog(row)">编辑</el-button>
            <el-button v-if="row.status === 'draft'" type="success" link size="small" @click="changeStatus(row.id, 'active')">启用</el-button>
            <el-button v-if="row.status === 'active'" type="warning" link size="small" @click="changeStatus(row.id, 'paused')">暂停</el-button>
            <el-button v-if="row.status === 'paused'" type="success" link size="small" @click="changeStatus(row.id, 'active')">恢复</el-button>
            <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination-wrap">
        <el-pagination v-model:current-page="filter.page" v-model:page-size="filter.per_page" :total="total"
          :page-sizes="[20, 50]" layout="total, sizes, prev, pager, next" @current-change="loadList" @size-change="loadList" />
      </div>
    </el-card>

    <!-- 新建/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑促销' : '新建促销'" width="600px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="活动名称" required>
          <el-input v-model="form.name" placeholder="请输入活动名称" />
        </el-form-item>
        <el-form-item label="促销类型" required>
          <el-select v-model="form.type" style="width: 100%">
            <el-option label="满减" value="full_reduce" />
            <el-option label="满折" value="full_discount" />
            <el-option label="N元N件" value="n_piece_n_price" />
          </el-select>
        </el-form-item>
        <el-form-item label="优先级">
          <el-input-number v-model="form.priority" :min="0" :max="100" />
        </el-form-item>
        <el-form-item label="是否叠加">
          <el-switch v-model="form.stackable" active-text="可叠加优惠券" />
        </el-form-item>
        <el-form-item label="活动时间">
          <el-date-picker v-model="form.time_range" type="datetimerange" range-separator="至"
            start-placeholder="开始时间" end-placeholder="结束时间" style="width: 100%" />
        </el-form-item>

        <!-- 满减规则 -->
        <el-form-item v-if="form.type === 'full_reduce' || form.type === 'full_discount'" label="阶梯规则">
          <div v-for="(rule, idx) in rules" :key="idx" class="rule-row">
            <span>满</span>
            <el-input-number v-model="rule.threshold" :min="0" :precision="2" size="small" style="width: 120px" />
            <span>{{ form.type === 'full_reduce' ? '减' : '打' }}</span>
            <el-input-number v-model="rule.discount" :min="0" :precision="2" size="small" style="width: 100px" />
            <span v-if="form.type === 'full_discount'">折</span>
            <el-button type="danger" link size="small" @click="rules.splice(idx, 1)">删除</el-button>
          </div>
          <el-button type="primary" link @click="rules.push({ threshold: 0, discount: 0 })">+ 添加阶梯</el-button>
        </el-form-item>

        <!-- N元N件 -->
        <el-form-item v-if="form.type === 'n_piece_n_price'" label="N元N件">
          <div class="rule-row">
            <el-input-number v-model="npieceConfig.count" :min="1" size="small" />
            <span>件</span>
            <el-input-number v-model="npieceConfig.price" :min="0" :precision="2" size="small" />
            <span>元</span>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '@/api/request'

const loading = ref(false)
const submitting = ref(false)
const list = ref<any[]>([])
const total = ref(0)
const dialogVisible = ref(false)
const editingId = ref('')

const filter = ref({ type: '', status: '', page: 1, per_page: 20 })

const form = ref({ name: '', type: 'full_reduce', priority: 0, stackable: false, time_range: null as any })
const rules = ref<{ threshold: number; discount: number }[]>([{ threshold: 100, discount: 10 }])
const npieceConfig = ref({ count: 3, price: 99 })

const typeMap: Record<string, string> = { full_reduce: '满减', full_discount: '满折', n_piece_n_price: 'N元N件' }
const statusMap: Record<string, string> = { draft: '草稿', active: '进行中', paused: '已暂停', ended: '已结束' }
const statusTagMap: Record<string, string> = { draft: 'info', active: 'success', paused: 'warning', ended: '' }

function formatDate(dateStr: string) {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleDateString('zh-CN')
}

function openDialog(row?: any) {
  if (row) {
    editingId.value = row.id
    form.value = { name: row.name, type: row.type, priority: row.priority, stackable: row.stackable, time_range: row.start_time && row.end_time ? [row.start_time, row.end_time] : null }
    try {
      // rules 可能是已解析的对象（json.RawMessage 直接返回 JSON），也可能仍是字符串
      const parsed = typeof row.rules === 'string' ? JSON.parse(row.rules) : row.rules
      if (row.type === 'n_piece_n_price') npieceConfig.value = parsed
      else rules.value = Array.isArray(parsed) ? parsed : []
    } catch { rules.value = [] }
  } else {
    editingId.value = ''
    form.value = { name: '', type: 'full_reduce', priority: 0, stackable: false, time_range: null }
    rules.value = [{ threshold: 100, discount: 10 }]
    npieceConfig.value = { count: 3, price: 99 }
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!form.value.name) { ElMessage.warning('请输入活动名称'); return }
  submitting.value = true
  try {
    // 直接发送对象/数组，后端 json.RawMessage 可正确接收原始 JSON
    const rulesData = form.value.type === 'n_piece_n_price' ? npieceConfig.value : rules.value
    const payload: any = {
      name: form.value.name, type: form.value.type, rules: rulesData,
      priority: form.value.priority, stackable: form.value.stackable, scope: 'all'
    }
    if (form.value.time_range) {
      payload.start_time = form.value.time_range[0]
      payload.end_time = form.value.time_range[1]
    }
    if (editingId.value) {
      await request.put(`/operator/promotions/${editingId.value}`, payload)
      ElMessage.success('已更新')
    } else {
      await request.post('/operator/promotions', payload)
      ElMessage.success('已创建')
    }
    dialogVisible.value = false
    loadList()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '操作失败')
  } finally {
    submitting.value = false
  }
}

async function changeStatus(id: string, status: string) {
  try {
    await request.put(`/operator/promotions/${id}/status`, { status })
    ElMessage.success('状态已更新')
    loadList()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '操作失败')
  }
}

async function handleDelete(row: any) {
  try {
    await ElMessageBox.confirm(`确定删除「${row.name}」吗？`, '删除促销', { type: 'warning' })
    await request.delete(`/operator/promotions/${row.id}`)
    ElMessage.success('已删除')
    loadList()
  } catch { /* cancel */ }
}

async function loadList() {
  loading.value = true
  try {
    const res = await request.get<any, any>('/operator/promotions/list', { params: filter.value })
    list.value = res.data || []
    total.value = res.total || 0
  } catch { list.value = [] }
  finally { loading.value = false }
}

onMounted(() => loadList())
</script>

<style scoped lang="scss">
.promotion-page { padding: 20px; }
.page-header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 20px;
  h2 { margin: 0 0 4px; } .page-desc { margin: 0; font-size: 13px; color: #909399; } }
.filter-card { margin-bottom: 16px; :deep(.el-card__body) { padding: 16px 16px 0; } }
.pagination-wrap { padding: 16px; display: flex; justify-content: flex-end; }
.rule-row { display: flex; align-items: center; gap: 8px; margin-bottom: 8px;
  span { font-size: 13px; color: #606266; white-space: nowrap; } }
</style>
