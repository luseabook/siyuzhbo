<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { formApi } from '@/api/advanced'

const loading = ref(false)
const dialogVisible = ref(false)
const submissionsVisible = ref(false)
const editingId = ref('')
const items = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const submissions = ref<any[]>([])
const subTotal = ref(0)
const subPage = ref(1)
const currentTemplateName = ref('')

const form = reactive({ name: '', description: '', schema_json: '[]', status: 'active' })

const resetForm = () => { Object.assign(form, { name: '', description: '', schema_json: '[]', status: 'active' }); editingId.value = '' }

const fetchList = async () => {
  loading.value = true
  try {
    const res = await formApi.listTemplates({ page: page.value, page_size: 20 })
    const data = (res as any).data || res
    items.value = data.items || []; total.value = data.total || 0
  } catch { ElMessage.error('加载失败') }
  finally { loading.value = false }
}

const handleAdd = () => { resetForm(); dialogVisible.value = true }
const handleEdit = (row: any) => { editingId.value = row.id; Object.assign(form, row); dialogVisible.value = true }

const handleDelete = async (row: any) => {
  await ElMessageBox.confirm(`删除表单「${row.name}」及所有提交数据？`, '提示', { type: 'warning' })
  try { await formApi.deleteTemplate(row.id); ElMessage.success('删除成功'); fetchList() } catch { ElMessage.error('删除失败') }
}

const handleSubmit = async () => {
  if (!form.name) { ElMessage.warning('表单名称必填'); return }
  try {
    if (editingId.value) { await formApi.updateTemplate(editingId.value, form); ElMessage.success('更新成功') }
    else { await formApi.createTemplate(form); ElMessage.success('创建成功') }
    dialogVisible.value = false; fetchList()
  } catch { ElMessage.error('操作失败') }
}

const viewSubmissions = async (row: any) => {
  currentTemplateName.value = row.name
  editingId.value = row.id
  subPage.value = 1
  submissionsVisible.value = true
  await fetchSubmissions()
}

const fetchSubmissions = async () => {
  try {
    const res = await formApi.listSubmissions(editingId.value, { page: subPage.value, page_size: 20 })
    const data = (res as any).data || res
    submissions.value = data.items || []; subTotal.value = data.total || 0
  } catch { ElMessage.error('加载提交数据失败') }
}

onMounted(fetchList)
</script>

<template>
  <div style="padding: 20px">
    <el-card shadow="never">
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center">
          <span>万能表单</span>
          <el-button type="primary" @click="handleAdd">创建表单</el-button>
        </div>
      </template>
      <el-alert type="info" :closable="false" style="margin-bottom: 16px">
        通过JSONB Schema可创建任意结构的表单（调查问卷、报名表、预约表等），用户在H5端填写后数据集中管理。
      </el-alert>
      <el-table :data="items" v-loading="loading" stripe>
        <el-table-column prop="name" label="表单名称" min-width="150" />
        <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
        <el-table-column prop="submit_count" label="提交数" width="80" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">{{ row.status === 'active' ? '启用' : '停用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="viewSubmissions(row)">查看数据</el-button>
            <el-button type="primary" link size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div style="display: flex; justify-content: flex-end; margin-top: 16px">
        <el-pagination :current-page="page" :page-size="20" :total="total" layout="total, prev, pager, next" @current-change="(p: number) => { page = p; fetchList() }" />
      </div>
    </el-card>

    <!-- 表单编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑表单' : '创建表单'" width="600px" destroy-on-close>
      <el-form :model="form" label-width="100px">
        <el-form-item label="表单名称" required><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="描述"><el-input v-model="form.description" type="textarea" :rows="2" /></el-form-item>
        <el-form-item label="字段定义">
          <el-input v-model="form.schema_json" type="textarea" :rows="8" placeholder='[{"field":"name","type":"text","label":"姓名","required":true}]' />
          <div style="font-size: 12px; color: #909399; margin-top: 4px">
            字段类型: text/number/select/radio/checkbox/date/textarea/image
          </div>
        </el-form-item>
        <el-form-item v-if="editingId" label="状态">
          <el-select v-model="form.status"><el-option label="启用" value="active" /><el-option label="停用" value="inactive" /></el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 提交数据弹窗 -->
    <el-dialog v-model="submissionsVisible" :title="`${currentTemplateName} - 提交数据`" width="800px">
      <el-table :data="submissions" stripe>
        <el-table-column prop="nickname" label="提交人" width="120" />
        <el-table-column label="提交数据" min-width="300">
          <template #default="{ row }">
            <pre style="font-size: 12px; white-space: pre-wrap; margin: 0">{{ typeof row.data === 'string' ? row.data : JSON.stringify(row.data, null, 2) }}</pre>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }"><el-tag size="small">{{ row.status }}</el-tag></template>
        </el-table-column>
        <el-table-column label="时间" width="170">
          <template #default="{ row }">{{ new Date(row.created_at).toLocaleString('zh-CN') }}</template>
        </el-table-column>
      </el-table>
      <div style="display: flex; justify-content: flex-end; margin-top: 16px">
        <el-pagination :current-page="subPage" :page-size="20" :total="subTotal" layout="total, prev, pager, next" @current-change="(p: number) => { subPage = p; fetchSubmissions() }" />
      </div>
    </el-dialog>
  </div>
</template>
