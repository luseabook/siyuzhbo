<template>
  <div class="home-page-management">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>首页装修</span>
        </div>
      </template>

      <el-tabs v-model="activeTab">
        <el-tab-pane label="页面管理" name="pages">
          <div class="tab-header">
            <el-button type="primary" @click="createPage">
              <el-icon><Plus /></el-icon> 新建首页
            </el-button>
          </div>

          <el-table :data="pageList" v-loading="loading" style="width: 100%">
        <el-table-column prop="name" label="页面名称" min-width="200">
          <template #default="{ row }">
            <div class="page-name">
              <span>{{ row.name }}</span>
              <el-tag v-if="row.is_home" type="success" size="small">当前首页</el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="is_published" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.is_published ? 'success' : 'warning'" size="small">
              {{ row.is_published ? '已发布' : '草稿' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="updated_at" label="更新时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.updated_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="300" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="editPage(row)">编辑</el-button>
            <el-button type="primary" link @click="previewPage(row)">预览</el-button>
            <el-button type="primary" link @click="copyPage(row)">复制</el-button>
            <el-button v-if="!row.is_published" type="success" link @click="publishPage(row)">发布</el-button>
            <el-button v-if="!row.is_home && row.is_published" type="primary" link @click="setAsHome(row)">设为首页</el-button>
            <el-button v-if="!row.is_home" type="danger" link @click="deletePage(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

          <div class="pagination-wrapper" v-if="total > perPage">
            <el-pagination
              v-model:current-page="currentPage"
              v-model:page-size="perPage"
              :total="total"
              :page-sizes="[10, 20, 50]"
              layout="total, sizes, prev, pager, next"
              @size-change="loadPageList"
              @current-change="loadPageList"
            />
          </div>
        </el-tab-pane>

        <el-tab-pane label="模版市场" name="templates">
          <!-- 行业筛选 -->
          <div class="template-filter">
            <div
              v-for="cat in industryCategories"
              :key="cat.name"
              class="filter-chip"
              :class="{ active: selectedIndustry === cat.name }"
              @click="selectedIndustry = cat.name"
            >
              <span>{{ cat.icon }}</span>
              <span>{{ cat.label }}</span>
            </div>
          </div>
          <!-- 模版卡片 -->
          <div class="template-cards">
            <div v-for="tpl in filteredTemplates" :key="tpl.id" class="tpl-card">
              <div class="tpl-cover" :style="{ background: `linear-gradient(135deg, ${tpl.coverGradient[0]}, ${tpl.coverGradient[1]})` }">
                <span class="tpl-emoji">{{ tpl.coverEmoji }}</span>
                <div class="tpl-tags">
                  <span v-for="tag in tpl.tags" :key="tag" class="tpl-tag">{{ tag }}</span>
                </div>
              </div>
              <div class="tpl-info">
                <div class="tpl-name">{{ tpl.name }}</div>
                <div class="tpl-desc">{{ tpl.description }}</div>
                <div class="tpl-actions">
                  <span class="tpl-meta">{{ tpl.components.length }} 个组件</span>
                  <el-button type="primary" size="small" @click="useTemplate(tpl)">使用模版</el-button>
                </div>
              </div>
            </div>
          </div>
          <el-empty v-if="filteredTemplates.length === 0" description="暂无此分类的模版" />
        </el-tab-pane>

        <el-tab-pane label="使用说明" name="guide">
          <div class="guide-content">
            <h3>📖 店铺装修使用指南</h3>
            
            <el-divider content-position="left">基本流程</el-divider>
            <el-steps :active="5" align-center finish-status="success" class="guide-steps">
              <el-step title="新建" description="创建新页面" />
              <el-step title="编辑" description="拖拽组件装修" />
              <el-step title="预览" description="查看效果" />
              <el-step title="发布" description="保存配置" />
              <el-step title="设为首页" description="应用到小程序" />
            </el-steps>

            <el-divider content-position="left">操作说明</el-divider>
            <el-descriptions :column="1" border>
              <el-descriptions-item label="新建首页">
                点击「新建首页」按钮，输入页面名称后进入编辑器
              </el-descriptions-item>
              <el-descriptions-item label="编辑">
                进入可视化编辑器，从左侧拖拽组件到中间画布，右侧配置组件属性
              </el-descriptions-item>
              <el-descriptions-item label="预览">
                在新窗口中预览页面效果，模拟小程序显示
              </el-descriptions-item>
              <el-descriptions-item label="复制">
                基于现有页面创建副本，方便快速制作相似页面
              </el-descriptions-item>
              <el-descriptions-item label="发布">
                将草稿状态的页面发布，发布后配置才会生效
              </el-descriptions-item>
              <el-descriptions-item label="设为首页">
                将此页面设为小程序首页，小程序打开时显示此页面
              </el-descriptions-item>
            </el-descriptions>

            <el-divider content-position="left">轮播图配置</el-divider>
            <el-alert type="info" :closable="false" show-icon class="guide-alert">
              <template #title>轮播图有两种配置方式</template>
              <template #default>
                <ol class="guide-list">
                  <li><strong>店铺设置 → 基本信息 → 轮播图</strong>：简单配置，适合快速设置</li>
                  <li><strong>DIY编辑器 → 轮播图组件</strong>：高级配置，支持更多样式选项</li>
                </ol>
                <p>两种方式配置的轮播图会自动合并显示在小程序首页。</p>
              </template>
            </el-alert>

            <el-divider content-position="left">常见问题</el-divider>
            <el-collapse>
              <el-collapse-item title="Q: 为什么修改后小程序没有变化？" name="1">
                <p>请确认：</p>
                <ol class="guide-list">
                  <li>页面已「发布」（状态显示"已发布"）</li>
                  <li>页面已「设为首页」（显示"当前首页"标签）</li>
                  <li>小程序端下拉刷新或重新进入</li>
                </ol>
              </el-collapse-item>
              <el-collapse-item title="Q: 可以创建多个首页吗？" name="2">
                <p>可以创建多个页面，但只能有一个「当前首页」。您可以：</p>
                <ul class="guide-list">
                  <li>创建多个页面作为备选方案</li>
                  <li>随时切换哪个页面作为首页</li>
                  <li>复制现有页面进行修改</li>
                </ul>
              </el-collapse-item>
              <el-collapse-item title="Q: 编辑器中有哪些组件可用？" name="3">
                <p>目前支持的组件：</p>
                <ul class="guide-list">
                  <li><strong>轮播图</strong>：首页顶部图片轮播</li>
                  <li><strong>分类导航</strong>：商品分类入口</li>
                  <li><strong>商品列表</strong>：展示商品</li>
                  <li><strong>富文本</strong>：自定义图文内容</li>
                  <li><strong>公告</strong>：滚动公告信息</li>
                </ul>
              </el-collapse-item>
            </el-collapse>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 新建页面对话框 -->
    <el-dialog v-model="createDialogVisible" title="新建首页" width="400px">
      <el-form :model="newPageForm" label-width="80px">
        <el-form-item label="页面名称" required>
          <el-input v-model="newPageForm.name" placeholder="请输入页面名称" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmCreatePage" :loading="creating">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { getDiyPageList, deleteDiyPage, setHomePage, publishDiyPage, copyDiyPage, createDiyPage } from '@/api/diy'
import type { DiyPage } from '@/api/diy'
import { presetTemplates, industryCategories, applyTemplate } from '@/components/diy/components/templates'
import type { DiyTemplate } from '@/components/diy/components/templates'

const router = useRouter()
const loading = ref(false)
const creating = ref(false)
const activeTab = ref('pages')

const pageList = ref<DiyPage[]>([])
const total = ref(0)
const currentPage = ref(1)
const perPage = ref(10)

const createDialogVisible = ref(false)
const newPageForm = ref({ name: '' })
const selectedIndustry = ref('all')

const filteredTemplates = computed(() => {
  if (selectedIndustry.value === 'all') return presetTemplates
  return presetTemplates.filter((t: DiyTemplate) => t.industry === selectedIndustry.value)
})

function formatDate(dateStr: string) {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN', {
    year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit'
  })
}

async function loadPageList() {
  loading.value = true
  try {
    // 不传type参数，获取所有类型的页面
    const params = { page: currentPage.value, per_page: perPage.value }
    const res = await getDiyPageList(params) as any
    let list: DiyPage[] = []
    if (res?.data?.data && Array.isArray(res.data.data)) {
      list = res.data.data
      total.value = res.data.total || 0
    } else if (res?.data && Array.isArray(res.data)) {
      list = res.data
      total.value = res.total || 0
    }
    // 直接使用后端返回的列表，不再前端过滤
    pageList.value = list
  } catch (e) {
    pageList.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function createPage() {
  newPageForm.value = { name: '' }
  createDialogVisible.value = true
}

async function confirmCreatePage() {
  if (!newPageForm.value.name.trim()) {
    ElMessage.warning('请输入页面名称')
    return
  }
  creating.value = true
  try {
    const res = await createDiyPage({ name: newPageForm.value.name, type: 'home' }) as any
    createDialogVisible.value = false
    ElMessage.success('创建成功')
    const pageId = res?.data?.id || res?.id
    if (pageId) router.push(`/diy/editor/${pageId}`)
    else loadPageList()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '创建失败')
  } finally {
    creating.value = false
  }
}

function editPage(row: DiyPage) { router.push(`/diy/editor/${row.id}`) }

function previewPage(row: DiyPage) {
  window.open(`${window.location.origin}/h5/preview?page=${row.id}`, '_blank', 'width=430,height=750')
}

async function copyPage(row: DiyPage) {
  try {
    await ElMessageBox.confirm(`确定要复制页面"${row.name}"吗？`, '复制页面', { type: 'info' })
    const res = await copyDiyPage(row.id) as any
    ElMessage.success('复制成功')
    const pageId = res?.data?.id || res?.id
    if (pageId) router.push(`/diy/editor/${pageId}`)
    else loadPageList()
  } catch (e: any) {
    if (e !== 'cancel') ElMessage.error(e.response?.data?.error || '复制失败')
  }
}

async function publishPage(row: DiyPage) {
  try {
    await ElMessageBox.confirm('发布后，此页面配置将应用到小程序端。确定要发布吗？', '确认发布', { type: 'info' })
    await publishDiyPage(row.id)
    ElMessage.success('发布成功')
    loadPageList()
  } catch (e: any) {
    if (e !== 'cancel') ElMessage.error(e.response?.data?.error || '发布失败')
  }
}

async function setAsHome(row: DiyPage) {
  // 验证页面是否已发布
  if (!row.is_published) {
    ElMessage.warning('请先发布页面后再设为首页')
    return
  }
  
  try {
    await ElMessageBox.confirm('设为首页后，此页面将作为小程序的首页展示。确定吗？', '设为首页', { type: 'info' })
    await setHomePage(row.id)
    ElMessage.success('设置成功')
    loadPageList()
  } catch (e: any) {
    if (e !== 'cancel') ElMessage.error(e.response?.data?.error || '设置失败')
  }
}

async function deletePage(row: DiyPage) {
  try {
    await ElMessageBox.confirm(`确定删除页面"${row.name}"吗？删除后无法恢复。`, '删除页面', { type: 'warning' })
    await deleteDiyPage(row.id)
    ElMessage.success('删除成功')
    loadPageList()
  } catch (e: any) {
    if (e !== 'cancel') ElMessage.error(e.response?.data?.error || '删除失败')
  }
}

// 使用模版：创建新页面并带上模版数据
async function useTemplate(tpl: DiyTemplate) {
  try {
    const data = applyTemplate(tpl)
    const res = await createDiyPage({
      name: tpl.name,
      type: 'home',
      config: {
        page: data.pageConfig,
        components: data.components
      }
    }) as any
    ElMessage.success(`已基于「${tpl.name}」创建页面`)
    const pageId = res?.data?.id || res?.id
    if (pageId) router.push(`/diy/editor/${pageId}`)
    else loadPageList()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '创建失败')
  }
}

onMounted(() => {
  loadPageList()
})
</script>

<style scoped lang="scss">
.home-page-management {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.tab-header {
  margin-bottom: 16px;
  display: flex;
  justify-content: flex-end;
}

.page-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.guide-content {
  padding: 20px;
  
  h3 {
    margin-bottom: 20px;
    color: #303133;
  }
}

.guide-steps {
  margin: 20px 0;
}

.guide-alert {
  margin: 16px 0;
}

.guide-list {
  margin: 8px 0;
  padding-left: 20px;
  
  li {
    margin: 6px 0;
    line-height: 1.6;
  }
}

:deep(.el-collapse-item__content) {
  padding: 10px 20px;
  color: #606266;
  line-height: 1.8;
}

:deep(.el-descriptions__label) {
  width: 100px;
  font-weight: 500;
}

// 模版市场样式
.template-filter {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 20px;
  padding-bottom: 16px;
  border-bottom: 1px solid #f0f0f0;
}

.filter-chip {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 6px 14px;
  border-radius: 20px;
  cursor: pointer;
  font-size: 13px;
  color: #666;
  background: #f5f5f5;
  transition: all 0.2s;
  &:hover { background: #e8e8e8; }
  &.active { background: #409eff; color: #fff; font-weight: 500; }
}

.template-cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.tpl-card {
  border-radius: 12px;
  overflow: hidden;
  background: #fff;
  border: 1px solid #eee;
  transition: all 0.25s;
  cursor: default;
  &:hover { box-shadow: 0 4px 16px rgba(0,0,0,0.1); transform: translateY(-2px); }
}

.tpl-cover {
  height: 100px;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  .tpl-emoji { font-size: 36px; filter: drop-shadow(0 2px 4px rgba(0,0,0,0.2)); }
  .tpl-tags {
    position: absolute;
    top: 8px;
    right: 8px;
    display: flex;
    gap: 4px;
  }
  .tpl-tag {
    font-size: 10px;
    padding: 2px 8px;
    border-radius: 10px;
    background: rgba(255,255,255,0.3);
    color: #fff;
    backdrop-filter: blur(4px);
  }
}

.tpl-info {
  padding: 12px;
  .tpl-name { font-size: 14px; font-weight: 600; color: #333; margin-bottom: 6px; }
  .tpl-desc {
    font-size: 12px; color: #999; line-height: 1.5;
    display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical;
    overflow: hidden; min-height: 36px;
  }
  .tpl-actions {
    display: flex; align-items: center; justify-content: space-between; margin-top: 10px;
    .tpl-meta { font-size: 11px; color: #bbb; }
  }
}
</style>
