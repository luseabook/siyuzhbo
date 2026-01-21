<template>
  <div class="member-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>会员列表</span>
          <div class="header-actions">
            <el-button @click="showExportDialog">
              <el-icon><Download /></el-icon>
              导出会员
            </el-button>
            <el-button @click="showImportDialog">
              <el-icon><Upload /></el-icon>
              导入会员
            </el-button>
            <el-button type="primary" @click="showCreateDialog">
              <el-icon><Plus /></el-icon>
              创建会员
            </el-button>
          </div>
        </div>
      </template>
      <el-form :inline="true" style="margin-bottom: 20px">
        <el-form-item><el-input v-model="memberId" placeholder="会员ID精确搜索" clearable @keyup.enter="search" style="width: 180px" /></el-form-item>
        <el-form-item><el-input v-model="keyword" placeholder="昵称/手机号模糊搜索" clearable @keyup.enter="search" style="width: 180px" /></el-form-item>
        <el-form-item>
          <el-select v-model="levelFilter" placeholder="会员等级" clearable style="width: 120px">
            <el-option label="普通会员" value="normal" />
            <el-option label="白银会员" value="silver" />
            <el-option label="黄金会员" value="gold" />
            <el-option label="铂金会员" value="platinum" />
            <el-option label="钻石会员" value="diamond" />
          </el-select>
        </el-form-item>
        <el-form-item><el-button type="primary" @click="search">搜索</el-button></el-form-item>
        <el-form-item><el-button @click="resetSearch">重置</el-button></el-form-item>
      </el-form>
      <el-table :data="members" v-loading="loading" border>
        <el-table-column label="序号" width="60" align="center">
          <template #default="{ $index }">
            {{ (page - 1) * perPage + $index + 1 }}
          </template>
        </el-table-column>
        <el-table-column label="会员信息" min-width="220">
          <template #default="{ row }">
            <div class="member-info">
              <el-avatar :size="45" :src="row.avatar || defaultAvatar" />
              <div class="member-detail">
                <div class="member-name">{{ row.nickname || '未设置昵称' }}</div>
                <div class="member-id">ID: {{ row.id?.substring(0, 8) }}...</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="手机号" width="130">
          <template #default="{ row }">
            <span v-if="row.phone">{{ row.phone }}</span>
            <span v-else class="text-muted">未绑定</span>
          </template>
        </el-table-column>
        <el-table-column label="真实姓名" width="100">
          <template #default="{ row }">
            <span v-if="row.real_name">{{ row.real_name }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="level" label="等级" width="100" align="center">
          <template #default="{ row }">
            <el-tag :color="getLevelColor(row.level)" effect="dark" size="small">
              {{ getLevelLabel(row.level) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="total_spent" label="累计消费" width="110" align="right">
          <template #default="{ row }">
            <span class="money">¥{{ row.total_spent?.toFixed(2) || '0.00' }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="order_count" label="订单数" width="80" align="center" />
        <el-table-column label="推广员" width="100">
          <template #default="{ row }">
            <span v-if="row.promoter_name">{{ row.promoter_name }}</span>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column label="最后登录" width="160">
          <template #default="{ row }">
            <span v-if="row.last_login_at">{{ formatDateTime(row.last_login_at) }}</span>
            <span v-else class="text-muted">从未登录</span>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="注册时间" width="160">
          <template #default="{ row }">{{ formatDateTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right" align="center">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="viewMember(row)">详情</el-button>
            <el-button size="small" type="primary" link @click="editMember(row)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination-wrapper" v-if="total > 0">
        <el-pagination
          v-model:current-page="page"
          :page-size="perPage"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="loadMembers"
        />
      </div>
    </el-card>

    <!-- Member Form Dialog -->
    <MemberForm
      v-model:visible="showFormDialog"
      :member-id="editingMemberId"
      @success="handleFormSuccess"
    />

    <!-- Member Import Dialog -->
    <MemberImport
      v-model="showImportDialogVisible"
      @success="handleImportSuccess"
    />

    <!-- Member Export Dialog -->
    <MemberExport
      v-model="showExportDialogVisible"
      :filter="currentFilter"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { Plus, Upload, Download } from '@element-plus/icons-vue'
import { getMemberList, getLevelLabel, getLevelColor, type Member, type MemberLevel, type MemberFilter } from '@/api/member'
import MemberForm from '@/components/user/MemberForm.vue'
import MemberImport from '@/components/user/MemberImport.vue'
import MemberExport from '@/components/user/MemberExport.vue'

const router = useRouter()
const defaultAvatar = 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'

const members = ref<Member[]>([])
const loading = ref(false)
const memberId = ref('')  // 会员ID精确搜索
const keyword = ref('')
const levelFilter = ref<MemberLevel | ''>('')
const page = ref(1)
const perPage = ref(20)
const total = ref(0)

// Form dialog state
const showFormDialog = ref(false)
const editingMemberId = ref<string | undefined>(undefined)

// Import dialog state
const showImportDialogVisible = ref(false)

// Export dialog state
const showExportDialogVisible = ref(false)

// Current filter for export
const currentFilter = computed<MemberFilter>(() => ({
  member_id: memberId.value || undefined,
  keyword: keyword.value || undefined,
  level: levelFilter.value || undefined
}))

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

async function loadMembers() {
  loading.value = true
  try {
    const result = await getMemberList({
      member_id: memberId.value || undefined,  // 会员ID精确搜索
      keyword: keyword.value || undefined,
      level: levelFilter.value || undefined,
      page: page.value,
      per_page: perPage.value
    })
    members.value = result.data || []
    total.value = result.total || 0
  } catch (error) {
    console.error('Failed to load members:', error)
    members.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function search() {
  page.value = 1
  loadMembers()
}

function resetSearch() {
  memberId.value = ''
  keyword.value = ''
  levelFilter.value = ''
  page.value = 1
  loadMembers()
}

function viewMember(member: Member) {
  router.push(`/user/member/${member.id}`)
}

function showCreateDialog() {
  editingMemberId.value = undefined
  showFormDialog.value = true
}

function editMember(member: Member) {
  editingMemberId.value = member.id
  showFormDialog.value = true
}

function handleFormSuccess() {
  loadMembers()
}

function showImportDialog() {
  showImportDialogVisible.value = true
}

function showExportDialog() {
  showExportDialogVisible.value = true
}

function handleImportSuccess() {
  loadMembers()
}

onMounted(() => {
  loadMembers()
})
</script>

<style scoped>
.member-list {
  padding: 20px;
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

.member-id {
  color: #909399;
  font-size: 12px;
  font-family: monospace;
}

.text-muted {
  color: #c0c4cc;
}

.money {
  color: #f56c6c;
  font-weight: 500;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
