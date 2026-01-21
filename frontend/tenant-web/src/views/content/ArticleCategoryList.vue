<template>
  <div class="category-list">
    <!-- Category List Card -->
    <el-card class="list-card">
      <template #header>
        <div class="card-header">
          <span>文章分类管理</span>
          <div class="header-actions">
            <el-button @click="goToArticles">
              <el-icon><Document /></el-icon>
              文章列表
            </el-button>
            <el-button type="primary" @click="showCreateDialog">
              <el-icon><Plus /></el-icon>
              创建分类
            </el-button>
          </div>
        </div>
      </template>

      <!-- Search Form -->
      <el-form :inline="true" class="search-form">
        <el-form-item>
          <el-input
            v-model="filter.keyword"
            placeholder="搜索分类名称"
            clearable
            @keyup.enter="search"
            style="width: 200px"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item>
          <el-select v-model="filter.status" placeholder="状态" clearable style="width: 120px">
            <el-option label="启用" value="enabled" />
            <el-option label="禁用" value="disabled" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="search">搜索</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- Category Table -->
      <el-table :data="categories" v-loading="loading" border>
        <el-table-column prop="name" label="分类名称" min-width="200" />
        <el-table-column prop="article_count" label="文章数量" width="120" align="center">
          <template #default="{ row }">
            <el-tag type="info">{{ row.article_count }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="sort_order" label="排序" width="100" align="center" />
        <el-table-column prop="status" label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="row.status === 'enabled' ? 'success' : 'info'" size="small">
              {{ row.status === 'enabled' ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="170">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="editCategory(row)">
              编辑
            </el-button>
            <el-button
              v-if="row.status === 'enabled'"
              size="small"
              type="warning"
              link
              @click="handleToggleStatus(row, 'disabled')"
            >
              禁用
            </el-button>
            <el-button
              v-else
              size="small"
              type="success"
              link
              @click="handleToggleStatus(row, 'enabled')"
            >
              启用
            </el-button>
            <el-popconfirm
              title="确定要删除此分类吗？"
              @confirm="handleDelete(row)"
            >
              <template #reference>
                <el-button
                  size="small"
                  type="danger"
                  link
                  :disabled="row.article_count > 0"
                >
                  删除
                </el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <!-- Pagination -->
      <div class="pagination-wrapper" v-if="total > 0">
        <el-pagination
          v-model:current-page="filter.page"
          v-model:page-size="filter.per_page"
          :total="total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadCategories"
          @current-change="loadCategories"
        />
      </div>
    </el-card>

    <!-- Category Form Dialog -->
    <el-dialog
      v-model="showFormDialog"
      :title="editingCategory ? '编辑分类' : '创建分类'"
      width="500px"
      @close="handleCloseDialog"
    >
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="80px"
      >
        <el-form-item label="分类名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入分类名称" maxlength="50" show-word-limit />
        </el-form-item>
        <el-form-item label="排序" prop="sort_order">
          <el-input-number v-model="form.sort_order" :min="0" :max="9999" style="width: 100%" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="form.status">
            <el-radio value="enabled">启用</el-radio>
            <el-radio value="disabled">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="handleCloseDialog">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">
          {{ editingCategory ? '保存' : '创建' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Search, Document } from '@element-plus/icons-vue'
import {
  getArticleCategoryList,
  createArticleCategory,
  updateArticleCategory,
  deleteArticleCategory,
  type ArticleCategory
} from '@/api/article'

const router = useRouter()

// List state
const categories = ref<ArticleCategory[]>([])
const loading = ref(false)
const total = ref(0)

const filter = reactive({
  keyword: '',
  status: '',
  page: 1,
  per_page: 20
})

// Form dialog
const showFormDialog = ref(false)
const editingCategory = ref<ArticleCategory | null>(null)
const formRef = ref<FormInstance>()
const submitting = ref(false)

const form = reactive({
  name: '',
  sort_order: 0,
  status: 'enabled'
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入分类名称', trigger: 'blur' },
    { max: 50, message: '分类名称不能超过50个字符', trigger: 'blur' }
  ]
}

// Format date time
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

// Load categories
async function loadCategories() {
  loading.value = true
  try {
    const params: any = {
      ...filter,
      keyword: filter.keyword || undefined,
      status: filter.status || undefined
    }

    const result = await getArticleCategoryList(params)
    categories.value = result.data || []
    total.value = result.total || 0
  } catch (error) {
    console.error('Failed to load categories:', error)
    categories.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// Search
function search() {
  filter.page = 1
  loadCategories()
}

function resetSearch() {
  filter.keyword = ''
  filter.status = ''
  filter.page = 1
  loadCategories()
}

// Go to articles page
function goToArticles() {
  router.push('/content/articles')
}

// Create category
function showCreateDialog() {
  editingCategory.value = null
  form.name = ''
  form.sort_order = 0
  form.status = 'enabled'
  showFormDialog.value = true
}

// Edit category
function editCategory(category: ArticleCategory) {
  editingCategory.value = category
  form.name = category.name
  form.sort_order = category.sort_order
  form.status = category.status
  showFormDialog.value = true
}

// Close dialog
function handleCloseDialog() {
  showFormDialog.value = false
  editingCategory.value = null
  formRef.value?.resetFields()
}

// Submit form
async function handleSubmit() {
  if (!formRef.value) return

  await formRef.value.validate(async (valid) => {
    if (!valid) return

    submitting.value = true
    try {
      if (editingCategory.value) {
        await updateArticleCategory(editingCategory.value.id, {
          name: form.name,
          sort_order: form.sort_order,
          status: form.status
        })
        ElMessage.success('分类更新成功')
      } else {
        await createArticleCategory({
          name: form.name,
          sort_order: form.sort_order,
          status: form.status
        })
        ElMessage.success('分类创建成功')
      }
      handleCloseDialog()
      loadCategories()
    } catch (error: any) {
      const msg = error?.response?.data?.error || (editingCategory.value ? '更新失败' : '创建失败')
      ElMessage.error(msg)
    } finally {
      submitting.value = false
    }
  })
}

// Toggle status
async function handleToggleStatus(category: ArticleCategory, status: string) {
  try {
    await updateArticleCategory(category.id, { status })
    ElMessage.success(status === 'enabled' ? '分类已启用' : '分类已禁用')
    loadCategories()
  } catch (error: any) {
    const msg = error?.response?.data?.error || '操作失败'
    ElMessage.error(msg)
  }
}

// Delete category
async function handleDelete(category: ArticleCategory) {
  try {
    await deleteArticleCategory(category.id)
    ElMessage.success('分类删除成功')
    loadCategories()
  } catch (error: any) {
    const msg = error?.response?.data?.error || '删除失败'
    ElMessage.error(msg)
  }
}

// Initialize
onMounted(() => {
  loadCategories()
})
</script>

<style scoped>
.category-list {
  padding: 20px;
}

.list-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.search-form {
  margin-bottom: 20px;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
