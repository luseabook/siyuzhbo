<template>
  <div class="article-list">
    <!-- Statistics Cards -->
    <el-row :gutter="20" class="stats-row">
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.total_articles }}</div>
            <div class="stat-label">文章总数</div>
          </div>
          <el-icon class="stat-icon" :size="40"><Document /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.published_articles }}</div>
            <div class="stat-label">已发布</div>
          </div>
          <el-icon class="stat-icon" :size="40"><Promotion /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.draft_articles }}</div>
            <div class="stat-label">草稿</div>
          </div>
          <el-icon class="stat-icon" :size="40"><Edit /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.total_view_count }}</div>
            <div class="stat-label">总浏览量</div>
          </div>
          <el-icon class="stat-icon" :size="40"><View /></el-icon>
        </el-card>
      </el-col>
    </el-row>

    <!-- Article List Card -->
    <el-card class="list-card">
      <template #header>
        <div class="card-header">
          <span>文章管理</span>
          <div class="header-actions">
            <el-button @click="goToCategories">
              <el-icon><Folder /></el-icon>
              分类管理
            </el-button>
            <el-button type="primary" @click="showCreateDialog">
              <el-icon><Plus /></el-icon>
              创建文章
            </el-button>
          </div>
        </div>
      </template>

      <!-- Search Form -->
      <el-form :inline="true" class="search-form">
        <el-form-item>
          <el-input
            v-model="filter.keyword"
            placeholder="搜索标题/摘要"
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
          <el-select v-model="filter.category_id" placeholder="选择分类" clearable style="width: 150px">
            <el-option
              v-for="cat in categories"
              :key="cat.id"
              :label="cat.name"
              :value="cat.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-select v-model="filter.status" placeholder="状态" clearable style="width: 120px">
            <el-option
              v-for="(item, key) in ARTICLE_STATUS_MAP"
              :key="key"
              :label="item.label"
              :value="key"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            style="width: 240px"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="search">搜索</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- Article Table -->
      <el-table :data="articles" v-loading="loading" border>
        <el-table-column label="封面" width="100">
          <template #default="{ row }">
            <el-image
              v-if="row.cover"
              :src="row.cover"
              :preview-src-list="[row.cover]"
              preview-teleported
              fit="cover"
              style="width: 60px; height: 60px; border-radius: 4px"
            />
            <div v-else class="no-cover">无封面</div>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" min-width="200">
          <template #default="{ row }">
            <div class="article-title">
              <span class="title-text">{{ row.title }}</span>
              <el-tag v-if="row.category_name" size="small" type="info">{{ row.category_name }}</el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="author" label="作者" width="100">
          <template #default="{ row }">
            {{ row.author || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ getStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="view_count" label="浏览量" width="100" align="center" />
        <el-table-column prop="sort_order" label="排序" width="80" align="center" />
        <el-table-column prop="published_at" label="发布时间" width="170">
          <template #default="{ row }">
            {{ row.published_at ? formatDateTime(row.published_at) : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="170">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="editArticle(row)">
              编辑
            </el-button>
            <el-button
              v-if="row.status === 'draft'"
              size="small"
              type="success"
              link
              @click="handlePublish(row)"
            >
              发布
            </el-button>
            <el-button
              v-if="row.status === 'published'"
              size="small"
              type="warning"
              link
              @click="handleOffline(row)"
            >
              下架
            </el-button>
            <el-button
              v-if="row.status === 'offline'"
              size="small"
              type="success"
              link
              @click="handlePublish(row)"
            >
              重新发布
            </el-button>
            <el-popconfirm
              title="确定要删除此文章吗？"
              @confirm="handleDelete(row)"
            >
              <template #reference>
                <el-button size="small" type="danger" link>删除</el-button>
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
          @size-change="loadArticles"
          @current-change="loadArticles"
        />
      </div>
    </el-card>

    <!-- Article Form Dialog -->
    <ArticleForm
      v-model="showFormDialog"
      :article="editingArticle"
      :categories="categories"
      @success="handleFormSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Plus, Search, Document, Promotion, Edit, View, Folder } from '@element-plus/icons-vue'
import {
  getArticleList,
  getArticleStatistics,
  getAllArticleCategories,
  deleteArticle,
  updateArticleStatus,
  ARTICLE_STATUS_MAP,
  getStatusLabel,
  getStatusType,
  type Article,
  type ArticleCategory,
  type ArticleStatistics
} from '@/api/article'
import ArticleForm from '@/components/content/ArticleForm.vue'

const router = useRouter()

// List state
const articles = ref<Article[]>([])
const categories = ref<ArticleCategory[]>([])
const loading = ref(false)
const total = ref(0)
const dateRange = ref<[string, string] | null>(null)

const filter = reactive({
  keyword: '',
  category_id: '',
  status: '',
  page: 1,
  per_page: 20
})

// Statistics
const statistics = ref<ArticleStatistics>({
  total_articles: 0,
  published_articles: 0,
  draft_articles: 0,
  offline_articles: 0,
  total_categories: 0,
  total_view_count: 0
})

// Form dialog
const showFormDialog = ref(false)
const editingArticle = ref<Article | null>(null)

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

// Load articles
async function loadArticles() {
  loading.value = true
  try {
    const params: any = {
      ...filter,
      category_id: filter.category_id || undefined,
      status: filter.status || undefined,
      keyword: filter.keyword || undefined
    }

    if (dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }

    const result = await getArticleList(params)
    articles.value = result.data || []
    total.value = result.total || 0
  } catch (error) {
    console.error('Failed to load articles:', error)
    articles.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// Load statistics
async function loadStatistics() {
  try {
    statistics.value = await getArticleStatistics()
  } catch (error) {
    console.error('Failed to load statistics:', error)
  }
}

// Load categories
async function loadCategories() {
  try {
    categories.value = await getAllArticleCategories()
  } catch (error) {
    console.error('Failed to load categories:', error)
  }
}

// Search
function search() {
  filter.page = 1
  loadArticles()
}

function resetSearch() {
  filter.keyword = ''
  filter.category_id = ''
  filter.status = ''
  dateRange.value = null
  filter.page = 1
  loadArticles()
}

// Go to categories page
function goToCategories() {
  router.push('/content/categories')
}

// Create article
function showCreateDialog() {
  editingArticle.value = null
  showFormDialog.value = true
}

// Edit article
function editArticle(article: Article) {
  editingArticle.value = article
  showFormDialog.value = true
}

// Handle form success
function handleFormSuccess() {
  loadArticles()
  loadStatistics()
}

// Publish article
async function handlePublish(article: Article) {
  try {
    await updateArticleStatus(article.id, 'published')
    ElMessage.success('文章发布成功')
    loadArticles()
    loadStatistics()
  } catch (error: any) {
    const msg = error?.response?.data?.error || '发布失败'
    ElMessage.error(msg)
  }
}

// Offline article
async function handleOffline(article: Article) {
  try {
    await updateArticleStatus(article.id, 'offline')
    ElMessage.success('文章已下架')
    loadArticles()
    loadStatistics()
  } catch (error: any) {
    const msg = error?.response?.data?.error || '下架失败'
    ElMessage.error(msg)
  }
}

// Delete article
async function handleDelete(article: Article) {
  try {
    await deleteArticle(article.id)
    ElMessage.success('文章删除成功')
    loadArticles()
    loadStatistics()
  } catch (error: any) {
    const msg = error?.response?.data?.error || '删除失败'
    ElMessage.error(msg)
  }
}

// Initialize
onMounted(() => {
  loadCategories()
  loadArticles()
  loadStatistics()
})
</script>

<style scoped>
.article-list {
  padding: 20px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  position: relative;
  overflow: hidden;
}

.stat-card :deep(.el-card__body) {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
}

.stat-content {
  z-index: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: 600;
  color: #303133;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 4px;
}

.stat-icon {
  color: #409EFF;
  opacity: 0.3;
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

.article-title {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.title-text {
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.no-cover {
  width: 60px;
  height: 60px;
  background: #f5f7fa;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #909399;
  font-size: 12px;
}
</style>
