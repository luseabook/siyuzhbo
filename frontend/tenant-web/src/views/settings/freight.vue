<template>
  <div class="freight-page">
    <div class="page-header">
      <el-button type="primary" @click="handleAdd"><el-icon><Plus /></el-icon>添加运费模板</el-button>
    </div>
    <el-table :data="freightList" v-loading="loading" border>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="模板名称" />
      <el-table-column prop="charge_type" label="计费方式" width="100">
        <template #default="{ row }">{{ row.charge_type === 'weight' ? '按重量' : row.charge_type === 'piece' ? '按件数' : '按体积' }}</template>
      </el-table-column>
      <el-table-column prop="is_default" label="默认模板" width="100">
        <template #default="{ row }"><el-tag v-if="row.is_default" type="success">默认</el-tag></template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180" />
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="handleEdit(row)">编辑</el-button>
          <el-button v-if="!row.is_default" type="success" link @click="handleSetDefault(row)">设为默认</el-button>
          <el-button type="danger" link @click="handleDelete(row)" :disabled="row.is_default">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑运费模板' : '添加运费模板'" width="800px">
      <el-form :model="form" label-width="120px">
        <el-form-item label="模板名称" required><el-input v-model="form.name" style="width: 300px" /></el-form-item>
        <el-form-item label="计费方式"><el-radio-group v-model="form.charge_type"><el-radio label="piece">按件数</el-radio><el-radio label="weight">按重量</el-radio><el-radio label="volume">按体积</el-radio></el-radio-group></el-form-item>
        <el-divider>配送区域及运费</el-divider>
        <div v-for="(rule, idx) in form.rules" :key="idx" style="margin-bottom: 16px; padding: 16px; background: #f5f7fa; border-radius: 4px">
          <el-row :gutter="16">
            <el-col :span="24"><el-form-item label="配送区域"><el-select v-model="rule.regions" multiple filterable allow-create placeholder="输入省份名称" style="width: 100%" /></el-form-item></el-col>
            <el-col :span="6"><el-form-item :label="form.charge_type === 'piece' ? '首件' : form.charge_type === 'weight' ? '首重(kg)' : '首体积(m³)'"><el-input-number v-model="rule.first" :min="0" :precision="2" /></el-form-item></el-col>
            <el-col :span="6"><el-form-item label="首费(元)"><el-input-number v-model="rule.first_fee" :min="0" :precision="2" /></el-form-item></el-col>
            <el-col :span="6"><el-form-item :label="form.charge_type === 'piece' ? '续件' : form.charge_type === 'weight' ? '续重(kg)' : '续体积(m³)'"><el-input-number v-model="rule.additional" :min="0" :precision="2" /></el-form-item></el-col>
            <el-col :span="6"><el-form-item label="续费(元)"><el-input-number v-model="rule.additional_fee" :min="0" :precision="2" /></el-form-item></el-col>
          </el-row>
          <el-button type="danger" link @click="form.rules.splice(idx, 1)" v-if="form.rules.length > 1">删除此区域</el-button>
        </div>
        <el-button type="primary" link @click="form.rules.push({ regions: [], first: 1, first_fee: 0, additional: 1, additional_fee: 0 })">+ 添加配送区域</el-button>
      </el-form>
      <template #footer><el-button @click="dialogVisible = false">取消</el-button><el-button type="primary" @click="handleSubmit">确定</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '@/api/request'

const loading = ref(false)
const freightList = ref<any[]>([])
const dialogVisible = ref(false)
const editingId = ref('')
const form = ref<any>({ name: '', charge_type: 'piece', rules: [{ regions: [], first: 1, first_fee: 0, additional: 1, additional_fee: 0 }] })

const fetchList = async () => { loading.value = true; try { const res = await request.get('/freight/templates'); freightList.value = res.data?.list || [] } finally { loading.value = false } }
const handleAdd = () => { editingId.value = ''; form.value = { name: '', charge_type: 'piece', rules: [{ regions: [], first: 1, first_fee: 0, additional: 1, additional_fee: 0 }] }; dialogVisible.value = true }
const handleEdit = (row: any) => { editingId.value = row.id; form.value = { name: row.name, charge_type: row.charge_type, rules: JSON.parse(JSON.stringify(row.rules || [])) }; dialogVisible.value = true }
const handleSubmit = async () => {
  if (editingId.value) { await request.put(`/freight/templates/${editingId.value}`, form.value); ElMessage.success('更新成功') }
  else { await request.post('/freight/templates', form.value); ElMessage.success('添加成功') }
  dialogVisible.value = false; fetchList()
}
const handleSetDefault = async (row: any) => { await request.post(`/freight/templates/${row.id}/set-default`); ElMessage.success('设置成功'); fetchList() }
const handleDelete = async (row: any) => { await ElMessageBox.confirm('确定删除？'); await request.delete(`/freight/templates/${row.id}`); ElMessage.success('已删除'); fetchList() }

onMounted(fetchList)
</script>

<style scoped>
.freight-page { padding: 20px; }
.page-header { margin-bottom: 16px; }
</style>
