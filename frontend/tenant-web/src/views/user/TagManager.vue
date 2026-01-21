<template>
  <div class="tag-manager">
    <!-- Statistics Cards -->
    <el-row :gutter="20" class="stats-row">
      <el-col :span="8">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.total_tags }}</div>
            <div class="stat-label">标签总数</div>
          </div>
          <el-icon class="stat-icon" :size="40"><PriceTag /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ statistics.total_tagged_users }}</div>
            <div class="stat-label">已打标用户</div>
          </div>
          <el-icon class="stat-icon" :size="40"><User /></el-icon>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ averageUsersPerTag }}</div>
            <div class="stat-label">平均每标签用户数</div>
          </div>
          <el-icon class="stat-icon" :size="40"><DataAnalysis /></el-icon>
        </el-card>
      </el-col>
    </el-row>

    <!-- Tag List Card -->
    <el-card class="tag-list-card">
      <template #header>
        <div class="card-header">
          <span>标签管理</span>
          <div class="header-actions">
            <el-button type="primary" @click="showCreateDialog">
              <el-icon><Plus /></el-icon>
              创建标签
            </el-button>
            <el-button @click="showBatchTagDialog">
              <el-icon><Collection /></el-icon>
              批量打标签
            </el-button>
          </div>
        </div>
      </template>

      <!-- Search -->
      <el-form :inline="true" class="search-form">
        <el-form-item>
          <el-input
            v-model="keyword"
            placeholder="搜索标签名称"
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
          <el-button type="primary" @click="search">搜索</el-button>
        </el-form-item>
        <el-form-item>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- Tag Table -->
      <el-table :data="tags" v-loading="loading" border>
        <el-table-column prop="name" label="标签名称" min-width="150">
          <template #default="{ row }">
            <el-tag :color="row.color || '#409EFF'" effect="dark" size="default">
              {{ row.name }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="description" label="描述" min-width="200">
          <template #default="{ row }">
            {{ row.description || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="user_count" label="用户数" width="120" align="center">
          <template #default="{ row }">
            <el-button type="primary" link @click="viewTagMembers(row)">
              {{ row.user_count }}
            </el-button>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="editTag(row)">编辑</el-button>
            <el-popconfirm
              title="确定要删除此标签吗？删除后将移除所有用户关联。"
              @confirm="handleDeleteTag(row)"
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
          v-model:current-page="page"
          :page-size="perPage"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="loadTags"
        />
      </div>
    </el-card>

    <!-- Create/Edit Tag Dialog -->
    <el-dialog
      v-model="showTagDialog"
      :title="editingTag ? '编辑标签' : '创建标签'"
      width="500px"
      @close="resetTagForm"
    >
      <el-form
        ref="tagFormRef"
        :model="tagForm"
        :rules="tagFormRules"
        label-width="80px"
      >
        <el-form-item label="标签名称" prop="name">
          <el-input v-model="tagForm.name" placeholder="请输入标签名称" maxlength="100" />
        </el-form-item>
        <el-form-item label="标签颜色" prop="color">
          <div class="color-picker-wrapper">
            <el-color-picker v-model="tagForm.color" :predefine="TAG_COLOR_PRESETS" />
            <div class="color-presets">
              <span
                v-for="color in TAG_COLOR_PRESETS"
                :key="color"
                class="color-preset"
                :style="{ backgroundColor: color }"
                :class="{ active: tagForm.color === color }"
                @click="tagForm.color = color"
              />
            </div>
          </div>
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input
            v-model="tagForm.description"
            type="textarea"
            :rows="3"
            placeholder="请输入标签描述（可选）"
            maxlength="500"
          />
        </el-form-item>
        <el-form-item label="预览">
          <el-tag :color="tagForm.color || '#409EFF'" effect="dark" size="large">
            {{ tagForm.name || '标签预览' }}
          </el-tag>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showTagDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSaveTag" :loading="saving">
          {{ editingTag ? '保存' : '创建' }}
        </el-button>
      </template>
    </el-dialog>

    <!-- Tag Members Dialog -->
    <el-dialog
      v-model="showMembersDialog"
      :title="`标签用户 - ${viewingTag?.name || ''}`"
      width="700px"
    >
      <el-table :data="tagMembers" v-loading="membersLoading" border max-height="400">
        <el-table-column prop="id" label="ID" width="100" />
        <el-table-column label="用户信息" min-width="200">
          <template #default="{ row }">
            <div class="member-info">
              <el-avatar :size="32" :src="row.avatar || defaultAvatar" />
              <div class="member-detail">
                <div class="member-name">{{ row.nickname }}</div>
                <div class="member-phone">{{ row.phone || '-' }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="level" label="等级" width="100" />
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-popconfirm
              title="确定要移除此用户的标签吗？"
              @confirm="handleRemoveMemberTag(row)"
            >
              <template #reference>
                <el-button size="small" type="danger" link>移除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination-wrapper" v-if="membersTotal > 0">
        <el-pagination
          v-model:current-page="membersPage"
          :page-size="membersPerPage"
          :total="membersTotal"
          layout="total, prev, pager, next"
          @current-change="loadTagMembers"
        />
      </div>
    </el-dialog>

    <!-- Batch Tag Dialog -->
    <el-dialog
      v-model="showBatchDialog"
      title="批量打标签"
      width="600px"
    >
      <el-form label-width="100px">
        <el-form-item label="选择会员">
          <el-select
            v-model="batchMemberIds"
            multiple
            filterable
            remote
            reserve-keyword
            placeholder="搜索并选择会员"
            :remote-method="searchMembersForBatch"
            :loading="searchingMembers"
            style="width: 100%"
          >
            <el-option
              v-for="member in searchedMembers"
              :key="member.id"
              :label="`${member.nickname} (${member.phone || 'N/A'})`"
              :value="member.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="选择标签">
          <el-select
            v-model="batchTagIds"
            multiple
            placeholder="选择要添加的标签"
            style="width: 100%"
          >
            <el-option
              v-for="tag in allTags"
              :key="tag.id"
              :label="tag.name"
              :value="tag.id"
            >
              <el-tag :color="tag.color || '#409EFF'" effect="dark" size="small">
                {{ tag.name }}
              </el-tag>
            </el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showBatchDialog = false">取消</el-button>
        <el-button
          type="primary"
          @click="handleBatchAddTags"
          :loading="batchSaving"
          :disabled="batchMemberIds.length === 0 || batchTagIds.length === 0"
        >
          确定添加
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Search, Collection, PriceTag, User, DataAnalysis } from '@element-plus/icons-vue'
import {
  getUserTagList,
  getAllUserTags,
  createUserTag,
  updateUserTag,
  deleteUserTag,
  getUserTagStatistics,
  getMembersByTag,
  batchAddMemberTags,
  removeMemberTag,
  TAG_COLOR_PRESETS,
  type UserTag,
  type UserTagStatistics,
  type TagMember
} from '@/api/userTag'
import { getMemberList, type Member } from '@/api/member'

const defaultAvatar = 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'

// Tag list state
const tags = ref<UserTag[]>([])
const allTags = ref<UserTag[]>([])
const loading = ref(false)
const keyword = ref('')
const page = ref(1)
const perPage = ref(20)
const total = ref(0)

// Statistics state
const statistics = ref<UserTagStatistics>({
  total_tags: 0,
  total_tagged_users: 0,
  tag_distribution: []
})

const averageUsersPerTag = computed(() => {
  if (statistics.value.total_tags === 0) return 0
  return Math.round(statistics.value.total_tagged_users / statistics.value.total_tags)
})

// Tag form state
const showTagDialog = ref(false)
const editingTag = ref<UserTag | null>(null)
const tagFormRef = ref<FormInstance>()
const saving = ref(false)
const tagForm = reactive({
  name: '',
  color: '#409EFF',
  description: ''
})

const tagFormRules: FormRules = {
  name: [
    { required: true, message: '请输入标签名称', trigger: 'blur' },
    { max: 100, message: '标签名称不能超过100个字符', trigger: 'blur' }
  ],
  description: [
    { max: 500, message: '描述不能超过500个字符', trigger: 'blur' }
  ]
}

// Tag members state
const showMembersDialog = ref(false)
const viewingTag = ref<UserTag | null>(null)
const tagMembers = ref<TagMember[]>([])
const membersLoading = ref(false)
const membersPage = ref(1)
const membersPerPage = ref(10)
const membersTotal = ref(0)

// Batch tag state
const showBatchDialog = ref(false)
const selectedMembers = ref<string[]>([])
const batchMemberIds = ref<string[]>([])
const batchTagIds = ref<string[]>([])
const batchSaving = ref(false)
const searchedMembers = ref<Member[]>([])
const searchingMembers = ref(false)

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

// Load tags
async function loadTags() {
  loading.value = true
  try {
    const result = await getUserTagList({
      keyword: keyword.value || undefined,
      page: page.value,
      per_page: perPage.value
    })
    tags.value = result.data || []
    total.value = result.total || 0
  } catch (error) {
    console.error('Failed to load tags:', error)
    tags.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// Load all tags for dropdown
async function loadAllTags() {
  try {
    allTags.value = await getAllUserTags()
  } catch (error) {
    console.error('Failed to load all tags:', error)
    allTags.value = []
  }
}

// Load statistics
async function loadStatistics() {
  try {
    statistics.value = await getUserTagStatistics()
  } catch (error) {
    console.error('Failed to load statistics:', error)
  }
}

// Search
function search() {
  page.value = 1
  loadTags()
}

function resetSearch() {
  keyword.value = ''
  page.value = 1
  loadTags()
}

// Create tag dialog
function showCreateDialog() {
  editingTag.value = null
  tagForm.name = ''
  tagForm.color = '#409EFF'
  tagForm.description = ''
  showTagDialog.value = true
}

// Edit tag
function editTag(tag: UserTag) {
  editingTag.value = tag
  tagForm.name = tag.name
  tagForm.color = tag.color || '#409EFF'
  tagForm.description = tag.description || ''
  showTagDialog.value = true
}

// Reset tag form
function resetTagForm() {
  tagFormRef.value?.resetFields()
  editingTag.value = null
}

// Save tag
async function handleSaveTag() {
  if (!tagFormRef.value) return
  
  const valid = await tagFormRef.value.validate().catch(() => false)
  if (!valid) return

  saving.value = true
  try {
    if (editingTag.value) {
      await updateUserTag(editingTag.value.id, {
        name: tagForm.name,
        color: tagForm.color,
        description: tagForm.description
      })
      ElMessage.success('标签更新成功')
    } else {
      await createUserTag({
        name: tagForm.name,
        color: tagForm.color,
        description: tagForm.description
      })
      ElMessage.success('标签创建成功')
    }
    showTagDialog.value = false
    loadTags()
    loadAllTags()
    loadStatistics()
  } catch (error: any) {
    const message = error?.response?.data?.error || '操作失败'
    ElMessage.error(message)
  } finally {
    saving.value = false
  }
}

// Delete tag
async function handleDeleteTag(tag: UserTag) {
  try {
    await deleteUserTag(tag.id)
    ElMessage.success('标签删除成功')
    loadTags()
    loadAllTags()
    loadStatistics()
  } catch (error: any) {
    const message = error?.response?.data?.error || '删除失败'
    ElMessage.error(message)
  }
}

// View tag members
async function viewTagMembers(tag: UserTag) {
  viewingTag.value = tag
  membersPage.value = 1
  showMembersDialog.value = true
  await loadTagMembers()
}

// Load tag members
async function loadTagMembers() {
  if (!viewingTag.value) return
  
  membersLoading.value = true
  try {
    const result = await getMembersByTag(viewingTag.value.id, {
      page: membersPage.value,
      per_page: membersPerPage.value
    })
    tagMembers.value = result.data || []
    membersTotal.value = result.total || 0
  } catch (error) {
    console.error('Failed to load tag members:', error)
    tagMembers.value = []
    membersTotal.value = 0
  } finally {
    membersLoading.value = false
  }
}

// Remove member tag
async function handleRemoveMemberTag(member: TagMember) {
  if (!viewingTag.value) return
  
  try {
    await removeMemberTag({
      member_id: member.id,
      tag_id: viewingTag.value.id
    })
    ElMessage.success('已移除用户标签')
    loadTagMembers()
    loadTags()
    loadStatistics()
  } catch (error: any) {
    const message = error?.response?.data?.error || '移除失败'
    ElMessage.error(message)
  }
}

// Show batch tag dialog
function showBatchTagDialog() {
  batchMemberIds.value = []
  batchTagIds.value = []
  searchedMembers.value = []
  showBatchDialog.value = true
}

// Search members for batch tagging
async function searchMembersForBatch(query: string) {
  if (!query) {
    searchedMembers.value = []
    return
  }
  
  searchingMembers.value = true
  try {
    const result = await getMemberList({
      keyword: query,
      page: 1,
      per_page: 20
    })
    searchedMembers.value = result.data || []
  } catch (error) {
    console.error('Failed to search members:', error)
    searchedMembers.value = []
  } finally {
    searchingMembers.value = false
  }
}

// Batch add tags
async function handleBatchAddTags() {
  if (batchMemberIds.value.length === 0 || batchTagIds.value.length === 0) {
    ElMessage.warning('请选择会员和标签')
    return
  }

  batchSaving.value = true
  try {
    await batchAddMemberTags({
      member_ids: batchMemberIds.value,
      tag_ids: batchTagIds.value
    })
    ElMessage.success(`成功为 ${batchMemberIds.value.length} 个会员添加 ${batchTagIds.value.length} 个标签`)
    showBatchDialog.value = false
    loadTags()
    loadStatistics()
  } catch (error: any) {
    const message = error?.response?.data?.error || '批量添加失败'
    ElMessage.error(message)
  } finally {
    batchSaving.value = false
  }
}

// Initialize
onMounted(() => {
  loadTags()
  loadAllTags()
  loadStatistics()
})
</script>

<style scoped>
.tag-manager {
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

.tag-list-card {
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

.color-picker-wrapper {
  display: flex;
  align-items: center;
  gap: 16px;
}

.color-presets {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.color-preset {
  width: 24px;
  height: 24px;
  border-radius: 4px;
  cursor: pointer;
  border: 2px solid transparent;
  transition: all 0.2s;
}

.color-preset:hover {
  transform: scale(1.1);
}

.color-preset.active {
  border-color: #303133;
}

.member-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.member-detail {
  flex: 1;
}

.member-name {
  font-weight: 500;
}

.member-phone {
  color: #909399;
  font-size: 12px;
}
</style>
