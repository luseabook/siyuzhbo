<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listClerks, createClerk, deleteClerk, listStores, type StoreClerk, type Store } from '@/api/store'

const loading = ref(false)
const dialogVisible = ref(false)
const clerks = ref<StoreClerk[]>([])
const total = ref(0)
const page = ref(1)
const storeFilter = ref('')
const storeOptions = ref<Store[]>([])

const form = reactive({ store_id: '', name: '', phone: '', role: 'clerk' })

const resetForm = () => Object.assign(form, { store_id: '', name: '', phone: '', role: 'clerk' })

const fetchStoreOptions = async () => {
  try {
    const res = await listStores({ page: 1, page_size: 100 })
    const data = (res as any).data || res
    storeOptions.value = data.items || []
  } catch { /* silent */ }
}

const fetchClerks = async () => {
  loading.value = true
  try {
    const res = await listClerks({ store_id: storeFilter.value, page: page.value, page_size: 20 })
    const data = (res as any).data || res
    clerks.value = data.items || []
    total.value = data.total || 0
  } catch { ElMessage.error('加载失败') }
  finally { loading.value = false }
}

const handleAdd = () => { resetForm(); dialogVisible.value = true }

const handleDelete = async (row: StoreClerk) => {
  await ElMessageBox.confirm(`确定删除店员「${row.name}」？`, '提示', { type: 'warning' })
  try {
    await deleteClerk(row.id)
    ElMessage.success('删除成功')
    fetchClerks()
  } catch { ElMessage.error('删除失败') }
}

const handleSubmit = async () => {
  if (!form.store_id || !form.name || !form.phone) {
    ElMessage.warning('请完善店员信息')
    return
  }
  try {
    await createClerk(form)
    ElMessage.success('添加成功')
    dialogVisible.value = false
    fetchClerks()
  } catch { ElMessage.error('操作失败') }
}

onMounted(() => { fetchStoreOptions(); fetchClerks() })
</script>

<template>
  <div class="clerk-list">
    <el-card shadow="never">
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center">
          <span>店员管理</span>
          <el-button type="primary" @click="handleAdd">添加店员</el-button>
        </div>
      </template>

      <div style="margin-bottom: 16px">
        <el-select v-model="storeFilter" placeholder="筛选门店" clearable @change="fetchClerks" style="width: 200px">
          <el-option v-for="s in storeOptions" :key="s.id" :label="s.name" :value="s.id" />
        </el-select>
      </div>

      <el-table :data="clerks" v-loading="loading" stripe>
        <el-table-column prop="store_name" label="所属门店" min-width="150" />
        <el-table-column prop="name" label="姓名" width="120" />
        <el-table-column prop="phone" label="手机号" width="140" />
        <el-table-column label="角色" width="100">
          <template #default="{ row }">
            <el-tag :type="row.role === 'manager' ? 'warning' : ''" size="small">{{ row.role === 'manager' ? '店长' : '店员' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.is_enabled ? 'success' : 'info'" size="small">{{ row.is_enabled ? '在职' : '离职' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div style="display: flex; justify-content: flex-end; margin-top: 16px">
        <el-pagination :current-page="page" :page-size="20" :total="total" layout="total, prev, pager, next" @current-change="(p: number) => { page = p; fetchClerks() }" />
      </div>
    </el-card>

    <!-- 添加店员弹窗 -->
    <el-dialog v-model="dialogVisible" title="添加店员" width="480px" destroy-on-close>
      <el-form :model="form" label-width="90px">
        <el-form-item label="所属门店" required>
          <el-select v-model="form.store_id" placeholder="选择门店" style="width: 100%">
            <el-option v-for="s in storeOptions" :key="s.id" :label="s.name" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="姓名" required>
          <el-input v-model="form.name" placeholder="店员姓名" />
        </el-form-item>
        <el-form-item label="手机号" required>
          <el-input v-model="form.phone" placeholder="手机号" />
        </el-form-item>
        <el-form-item label="角色">
          <el-radio-group v-model="form.role">
            <el-radio value="manager">店长</el-radio>
            <el-radio value="clerk">店员</el-radio>
          </el-radio-group>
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
.clerk-list { padding: 20px; }
</style>
