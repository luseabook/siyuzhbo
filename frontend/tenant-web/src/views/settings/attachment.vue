<template>
  <div class="attachment-page">
    <div class="page-header">
      <h2>素材管理</h2>
      <p class="page-desc">集中管理图片、视频等素材文件，支持分类管理</p>
    </div>

    <div class="main-layout">
      <!-- 左侧分类 -->
      <div class="category-panel">
        <div class="category-header">
          <span>分类目录</span>
          <el-button type="primary" link size="small" @click="addCategory">+ 新建</el-button>
        </div>
        <div class="category-list">
          <div
            class="category-item"
            :class="{ active: selectedCategory === '' }"
            @click="selectedCategory = ''; loadAttachments()"
          >
            <span>全部文件</span>
          </div>
          <div
            v-for="cat in categories"
            :key="cat.id"
            class="category-item"
            :class="{ active: selectedCategory === cat.id }"
            @click="selectedCategory = cat.id; loadAttachments()"
          >
            <span>{{ cat.name }}</span>
            <el-button type="danger" link size="small" @click.stop="deleteCategory(cat)">×</el-button>
          </div>
        </div>
      </div>

      <!-- 右侧附件 -->
      <div class="attachment-panel">
        <div class="attachment-toolbar">
          <el-select v-model="filter.file_type" placeholder="全部类型" clearable style="width: 120px" @change="loadAttachments">
            <el-option label="图片" value="image" />
            <el-option label="视频" value="video" />
            <el-option label="文件" value="file" />
          </el-select>
          <el-input v-model="filter.keyword" placeholder="搜索文件名" clearable style="width: 200px" @keyup.enter="loadAttachments" />
          <el-button type="primary" @click="loadAttachments">搜索</el-button>
        </div>

        <div v-loading="loading" class="attachment-grid">
          <div v-if="attachments.length === 0" class="empty-state">
            <el-empty description="暂无文件" />
          </div>
          <div
            v-for="att in attachments"
            :key="att.id"
            class="attachment-card"
          >
            <div class="card-preview">
              <img v-if="att.file_type === 'image'" :src="att.url" :alt="att.name" />
              <div v-else class="file-icon">📄</div>
            </div>
            <div class="card-info">
              <span class="card-name" :title="att.name">{{ att.name }}</span>
              <div class="card-actions">
                <el-button type="danger" link size="small" @click="deleteAttachment(att)">删除</el-button>
              </div>
            </div>
          </div>
        </div>

        <div class="pagination-wrap">
          <el-pagination v-model:current-page="filter.page" v-model:page-size="filter.per_page" :total="total"
            :page-sizes="[30, 60]" layout="total, sizes, prev, pager, next" @current-change="loadAttachments" @size-change="loadAttachments" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '@/api/request'

const loading = ref(false)
const categories = ref<any[]>([])
const attachments = ref<any[]>([])
const total = ref(0)
const selectedCategory = ref('')
const filter = ref({ file_type: '', keyword: '', page: 1, per_page: 30 })

async function loadCategories() {
  try {
    const res = await request.get<any, any[]>('/operator/attachment-categories')
    categories.value = res || []
  } catch { categories.value = [] }
}

async function loadAttachments() {
  loading.value = true
  try {
    const params = { ...filter.value, category_id: selectedCategory.value }
    const res = await request.get<any, any>('/operator/attachments', { params })
    attachments.value = res.data || []
    total.value = res.total || 0
  } catch { attachments.value = [] }
  finally { loading.value = false }
}

async function addCategory() {
  const { value } = await ElMessageBox.prompt('请输入分类名称', '新建分类', { inputPattern: /\S+/, inputErrorMessage: '名称不能为空' })
  try {
    await request.post('/operator/attachment-categories', { name: value })
    ElMessage.success('已创建')
    loadCategories()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '创建失败')
  }
}

async function deleteCategory(cat: any) {
  try {
    await ElMessageBox.confirm(`删除分类「${cat.name}」后，其下文件将移至"未分类"`, '删除分类', { type: 'warning' })
    await request.delete(`/operator/attachment-categories/${cat.id}`)
    ElMessage.success('已删除')
    if (selectedCategory.value === cat.id) selectedCategory.value = ''
    loadCategories()
    loadAttachments()
  } catch { /* cancel */ }
}

async function deleteAttachment(att: any) {
  try {
    await ElMessageBox.confirm(`确定删除「${att.name}」？`, '删除文件', { type: 'warning' })
    await request.delete(`/operator/attachments/${att.id}`)
    ElMessage.success('已删除')
    loadAttachments()
  } catch { /* cancel */ }
}

onMounted(() => { loadCategories(); loadAttachments() })
</script>

<style scoped lang="scss">
.attachment-page { padding: 20px; }
.page-header { margin-bottom: 20px;
  h2 { margin: 0 0 4px; } .page-desc { margin: 0; font-size: 13px; color: #909399; } }

.main-layout { display: flex; gap: 16px; height: calc(100vh - 180px); }

.category-panel {
  width: 200px; flex-shrink: 0; background: #fff; border-radius: 8px; border: 1px solid #ebeef5; overflow: auto;
  .category-header { padding: 12px 16px; border-bottom: 1px solid #ebeef5; display: flex; justify-content: space-between; align-items: center; font-weight: 600; font-size: 14px; }
  .category-item { padding: 10px 16px; cursor: pointer; font-size: 13px; display: flex; justify-content: space-between; align-items: center; transition: background 0.2s;
    &:hover { background: #f5f7fa; }
    &.active { background: #ecf5ff; color: #409eff; font-weight: 500; }
  }
}

.attachment-panel { flex: 1; display: flex; flex-direction: column; }
.attachment-toolbar { display: flex; gap: 8px; margin-bottom: 16px; }

.attachment-grid {
  flex: 1; overflow: auto; display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr)); gap: 12px;
  align-content: start;
}

.attachment-card {
  border: 1px solid #ebeef5; border-radius: 8px; overflow: hidden; background: #fff; transition: box-shadow 0.2s;
  &:hover { box-shadow: 0 2px 12px rgba(0,0,0,0.08); }
  .card-preview { height: 120px; display: flex; align-items: center; justify-content: center; background: #f5f7fa;
    img { width: 100%; height: 100%; object-fit: cover; }
    .file-icon { font-size: 40px; }
  }
  .card-info { padding: 8px; }
  .card-name { font-size: 12px; color: #303133; display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .card-actions { margin-top: 4px; display: flex; justify-content: flex-end; }
}

.empty-state { grid-column: 1 / -1; display: flex; align-items: center; justify-content: center; min-height: 300px; }
.pagination-wrap { padding: 16px 0; display: flex; justify-content: flex-end; }
</style>
