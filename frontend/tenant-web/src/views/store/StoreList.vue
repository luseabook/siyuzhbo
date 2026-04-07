<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listStores, createStore, updateStore, deleteStore, type Store } from '@/api/store'

const loading = ref(false)
const dialogVisible = ref(false)
const editingId = ref('')
const stores = ref<Store[]>([])
const total = ref(0)
const page = ref(1)

const form = reactive<Partial<Store>>({
  name: '', phone: '', province: '', city: '', district: '', address: '',
  latitude: 0, longitude: 0, business_hours: '', image: '', sort: 0, is_enabled: true
})

const resetForm = () => {
  Object.assign(form, {
    name: '', phone: '', province: '', city: '', district: '', address: '',
    latitude: 0, longitude: 0, business_hours: '', image: '', sort: 0, is_enabled: true
  })
  editingId.value = ''
}

const fetchStores = async () => {
  loading.value = true
  try {
    const res = await listStores({ page: page.value, page_size: 20 })
    const data = (res as any).data || res
    stores.value = data.items || []
    total.value = data.total || 0
  } catch { ElMessage.error('加载门店列表失败') }
  finally { loading.value = false }
}

const handleAdd = () => { resetForm(); dialogVisible.value = true }

const handleEdit = (row: Store) => {
  editingId.value = row.id
  Object.assign(form, row)
  dialogVisible.value = true
}

const handleDelete = async (row: Store) => {
  await ElMessageBox.confirm(`确定删除门店「${row.name}」？删除后店员也将一并清除`, '提示', { type: 'warning' })
  try {
    await deleteStore(row.id)
    ElMessage.success('删除成功')
    fetchStores()
  } catch { ElMessage.error('删除失败') }
}

const handleSubmit = async () => {
  if (!form.name) { ElMessage.warning('请输入门店名称'); return }
  try {
    if (editingId.value) {
      await updateStore(editingId.value, form)
      ElMessage.success('更新成功')
    } else {
      await createStore(form)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchStores()
  } catch { ElMessage.error('操作失败') }
}

onMounted(fetchStores)
</script>

<template>
  <div class="store-list">
    <el-card shadow="never">
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center">
          <span>门店列表</span>
          <el-button type="primary" @click="handleAdd">添加门店</el-button>
        </div>
      </template>

      <el-table :data="stores" v-loading="loading" stripe>
        <el-table-column prop="name" label="门店名称" min-width="150" />
        <el-table-column prop="phone" label="联系电话" width="130" />
        <el-table-column label="地区" width="180">
          <template #default="{ row }">{{ [row.province, row.city, row.district].filter(Boolean).join(' ') || '--' }}</template>
        </el-table-column>
        <el-table-column prop="address" label="详细地址" min-width="200" show-overflow-tooltip />
        <el-table-column prop="business_hours" label="营业时间" width="140" />
        <el-table-column prop="clerk_count" label="店员数" width="80" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.is_enabled ? 'success' : 'info'" size="small">{{ row.is_enabled ? '营业' : '休息' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div style="display: flex; justify-content: flex-end; margin-top: 16px">
        <el-pagination :current-page="page" :page-size="20" :total="total" layout="total, prev, pager, next" @current-change="(p: number) => { page = p; fetchStores() }" />
      </div>
    </el-card>

    <!-- 门店编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑门店' : '添加门店'" width="620px" destroy-on-close>
      <el-form :model="form" label-width="100px">
        <el-form-item label="门店名称" required>
          <el-input v-model="form.name" placeholder="门店名称" />
        </el-form-item>
        <el-form-item label="联系电话">
          <el-input v-model="form.phone" placeholder="联系电话" />
        </el-form-item>
        <el-row :gutter="12">
          <el-col :span="8">
            <el-form-item label="省份"><el-input v-model="form.province" placeholder="省" /></el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="城市"><el-input v-model="form.city" placeholder="市" /></el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="区县"><el-input v-model="form.district" placeholder="区" /></el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="详细地址">
          <el-input v-model="form.address" type="textarea" :rows="2" placeholder="路/街/门牌号" />
        </el-form-item>
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="经度"><el-input-number v-model="form.longitude" :precision="6" style="width: 100%" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="纬度"><el-input-number v-model="form.latitude" :precision="6" style="width: 100%" /></el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="营业时间">
          <el-input v-model="form.business_hours" placeholder="例如: 09:00 - 21:00" />
        </el-form-item>
        <el-form-item label="门店图片">
          <el-input v-model="form.image" placeholder="图片URL" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item v-if="editingId" label="营业状态">
          <el-switch v-model="form.is_enabled" active-text="营业" inactive-text="休息" />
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
.store-list { padding: 20px; }
</style>
