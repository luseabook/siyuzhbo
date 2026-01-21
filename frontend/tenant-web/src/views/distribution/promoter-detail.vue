<template>
  <div class="promoter-detail-page" v-loading="loading">
    <!-- 返回按钮 -->
    <div class="page-header">
      <el-button @click="goBack" :icon="ArrowLeft">返回列表</el-button>
      <span class="page-title">推广员详情</span>
    </div>

    <!-- 基本信息卡片 -->
    <el-card class="info-card" shadow="never">
      <div class="promoter-header">
        <div class="avatar-section">
          <el-avatar :size="80" :src="promoter.member_avatar">
            {{ (promoter.name || promoter.member_name || '?')[0] }}
          </el-avatar>
        </div>
        <div class="info-section">
          <div class="info-row">
            <span class="label">姓名：</span>
            <span class="value">{{ promoter.name || promoter.member_name || '-' }}</span>
          </div>
          <div class="info-row">
            <span class="label">手机号：</span>
            <span class="value">{{ promoter.phone || promoter.member_phone || '-' }}</span>
          </div>
          <div class="info-row">
            <span class="label">等级：</span>
            <el-tag type="primary" size="small">{{ promoter.level_name || promoter.level || '-' }}</el-tag>
          </div>
          <div class="info-row">
            <span class="label">状态：</span>
            <el-tag :type="getPromoterStatusType(promoter.status)" size="small">
              {{ getPromoterStatusLabel(promoter.status) }}
            </el-tag>
          </div>
          <div class="info-row">
            <span class="label">加入时间：</span>
            <span class="value">{{ formatTime(promoter.created_at) }}</span>
          </div>
          <div class="info-row policy-row">
            <span class="label">分佣政策：</span>
            <el-select 
              v-model="selectedPolicyId" 
              placeholder="选择分佣政策" 
              style="width: 200px"
              @change="handlePolicyChange"
            >
              <el-option 
                v-for="policy in policyList" 
                :key="policy.id" 
                :label="policy.name + (policy.is_default ? ' (默认)' : '')" 
                :value="policy.id"
              />
            </el-select>
            <el-button type="primary" size="small" @click="associatePolicy" :loading="policyLoading" style="margin-left: 8px">
              关联
            </el-button>
          </div>
        </div>
      </div>
    </el-card>

    <!-- 佣金统计 -->
    <el-card class="stats-card" shadow="never">
      <template #header>
        <span>佣金统计</span>
      </template>
      <el-row :gutter="20">
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-value">¥{{ formatMoney(commissionStats.total_commission) }}</div>
            <div class="stat-label">累计佣金</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-value pending">¥{{ formatMoney(commissionStats.pending_commission) }}</div>
            <div class="stat-label">待结算</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-value success">¥{{ formatMoney(commissionStats.settled_commission) }}</div>
            <div class="stat-label">已结算</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-value">¥{{ formatMoney(commissionStats.withdrawn_commission) }}</div>
            <div class="stat-label">已提现</div>
          </div>
        </el-col>
      </el-row>
    </el-card>

    <!-- 上下级关系 -->
    <el-card class="hierarchy-card" shadow="never">
      <template #header>
        <div class="card-header">
          <span>上下级关系</span>
          <div class="header-actions">
            <el-button type="primary" size="small" @click="showRebindParentDialog">换绑上级</el-button>
            <el-button type="success" size="small" @click="showAddSubordinateDialog">添加下级</el-button>
            <el-button v-if="parentPromoter" type="danger" size="small" @click="handleClearParent">清除上级</el-button>
          </div>
        </div>
      </template>
      
      <!-- 层级树展示 -->
      <div class="hierarchy-tree">
        <!-- 上级 -->
        <div class="tree-level parent-level" v-if="parentPromoter">
          <div class="tree-node parent-node">
            <el-avatar :size="36" :src="parentPromoter.avatar">
              {{ (parentPromoter.name || '?')[0] }}
            </el-avatar>
            <div class="node-info">
              <div class="node-name">{{ parentPromoter.name || '-' }}</div>
              <div class="node-meta">
                <el-tag size="small" type="warning">上级</el-tag>
                <span class="phone">{{ parentPromoter.phone || '-' }}</span>
              </div>
            </div>
          </div>
          <div class="tree-connector"></div>
        </div>

        <!-- 当前推广员 -->
        <div class="tree-level current-level">
          <div class="tree-node current-node">
            <el-avatar :size="48" :src="promoter.member_avatar">
              {{ (promoter.name || promoter.member_name || '?')[0] }}
            </el-avatar>
            <div class="node-info">
              <div class="node-name">{{ promoter.name || promoter.member_name || '-' }}</div>
              <div class="node-meta">
                <el-tag size="small" type="primary">当前</el-tag>
                <span class="phone">{{ promoter.phone || promoter.member_phone || '-' }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- 下级列表 -->
        <div class="tree-level subordinate-level" v-if="subordinates.length > 0">
          <div class="tree-connector-up"></div>
          <div class="subordinate-list">
            <div class="tree-node subordinate-node" v-for="sub in subordinates" :key="sub.id">
              <el-avatar :size="32" :src="sub.avatar">
                {{ (sub.name || '?')[0] }}
              </el-avatar>
              <div class="node-info">
                <div class="node-name">{{ sub.name || '-' }}</div>
                <div class="node-meta">
                  <el-tag size="small" type="success">下级</el-tag>
                  <span class="phone">{{ sub.phone || '-' }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div class="no-subordinates" v-else>
          <el-empty description="暂无下级推广员" :image-size="60" />
        </div>
      </div>
    </el-card>

    <!-- 团队成员 -->
    <el-card class="team-card" shadow="never">
      <template #header>
        <div class="card-header">
          <span>团队成员 (共{{ teamStats.total_count || 0 }}人)</span>
        </div>
      </template>
      <el-row :gutter="20" class="team-stats">
        <el-col :span="8">
          <div class="team-stat-item">
            <div class="team-stat-value">{{ teamStats.level1_count || 0 }}</div>
            <div class="team-stat-label">一级团队</div>
          </div>
        </el-col>
        <el-col :span="8">
          <div class="team-stat-item">
            <div class="team-stat-value">{{ teamStats.level2_count || 0 }}</div>
            <div class="team-stat-label">二级团队</div>
          </div>
        </el-col>
        <el-col :span="8">
          <div class="team-stat-item">
            <div class="team-stat-value">{{ promoter.customer_count || 0 }}</div>
            <div class="team-stat-label">客户数</div>
          </div>
        </el-col>
      </el-row>
    </el-card>

    <!-- 换绑上级弹窗 -->
    <el-dialog v-model="rebindParentDialogVisible" title="换绑上级" width="500px">
      <el-form :model="rebindParentForm" label-width="100px">
        <el-form-item label="选择新上级" required>
          <el-select 
            v-model="rebindParentForm.new_parent_id" 
            placeholder="搜索推广员" 
            clearable 
            filterable 
            remote 
            :remote-method="searchPromoters" 
            style="width: 100%"
          >
            <el-option v-for="item in promoterOptions" :key="item.id" :label="item.nickname || item.name" :value="item.id">
              <div class="promoter-option">
                <el-avatar :src="item.avatar || item.member_avatar" :size="24" />
                <span style="margin-left: 8px">{{ item.nickname || item.name }}</span>
                <span style="color: #999; margin-left: 8px">{{ item.phone || item.member_phone }}</span>
              </div>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="rebindParentForm.remark" type="textarea" :rows="3" placeholder="请输入换绑原因（选填）" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="rebindParentDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="rebindLoading" @click="handleRebindParent">确认换绑</el-button>
      </template>
    </el-dialog>

    <!-- 添加下级弹窗 -->
    <el-dialog v-model="addSubordinateDialogVisible" title="添加下级" width="500px">
      <el-form :model="addSubordinateForm" label-width="100px">
        <el-form-item label="选择推广员" required>
          <el-select 
            v-model="addSubordinateForm.subordinate_id" 
            placeholder="搜索推广员" 
            clearable 
            filterable 
            remote 
            :remote-method="searchPromotersForSubordinate" 
            style="width: 100%"
          >
            <el-option v-for="item in subordinateOptions" :key="item.id" :label="item.nickname || item.name" :value="item.id">
              <div class="promoter-option">
                <el-avatar :src="item.avatar || item.member_avatar" :size="24" />
                <span style="margin-left: 8px">{{ item.nickname || item.name }}</span>
                <span style="color: #999; margin-left: 8px">{{ item.phone || item.member_phone }}</span>
              </div>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="addSubordinateForm.remark" type="textarea" :rows="3" placeholder="请输入备注（选填）" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="addSubordinateDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="addSubordinateLoading" @click="handleAddSubordinate">确认添加</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft } from '@element-plus/icons-vue'
import request from '@/utils/request'
import {
  getPromoterStatusLabel,
  getPromoterStatusType,
  type Promoter
} from '@/api/distribution'

interface CommissionStats {
  total_commission: number
  pending_commission: number
  settled_commission: number
  withdrawn_commission: number
}

interface TeamStats {
  level1_count: number
  level2_count: number
  total_count: number
}

interface CommissionPolicy {
  id: string
  name: string
  description: string
  level1_rate: number
  level2_rate: number
  team_rate: number
  director_rate: number
  is_default: boolean
  status: number
}

interface PromoterNode {
  id: string
  name: string
  phone: string
  avatar: string
  level_name?: string
}

const route = useRoute()
const router = useRouter()

const loading = ref(false)
const promoterId = ref('')
const promoter = ref<Partial<Promoter>>({})
const commissionStats = ref<CommissionStats>({
  total_commission: 0,
  pending_commission: 0,
  settled_commission: 0,
  withdrawn_commission: 0
})
const teamStats = ref<TeamStats>({
  level1_count: 0,
  level2_count: 0,
  total_count: 0
})

// Policy related
const policyList = ref<CommissionPolicy[]>([])
const selectedPolicyId = ref('')
const policyLoading = ref(false)

// Hierarchy related
const parentPromoter = ref<PromoterNode | null>(null)
const subordinates = ref<PromoterNode[]>([])

// Rebind parent dialog
const rebindParentDialogVisible = ref(false)
const rebindLoading = ref(false)
const promoterOptions = ref<any[]>([])
const rebindParentForm = reactive({
  new_parent_id: '',
  remark: ''
})

// Add subordinate dialog
const addSubordinateDialogVisible = ref(false)
const addSubordinateLoading = ref(false)
const subordinateOptions = ref<any[]>([])
const addSubordinateForm = reactive({
  subordinate_id: '',
  remark: ''
})

onMounted(() => {
  promoterId.value = route.params.id as string
  if (promoterId.value) {
    fetchPromoterDetail()
    fetchPolicyList()
    fetchPromoterPolicy()
  }
})

function goBack() {
  router.push('/distribution/promoter')
}

async function fetchPromoterDetail() {
  loading.value = true
  try {
    const res = await request.get(`/distribution/promoters/${promoterId.value}`)
    promoter.value = res.promoter || res.data?.promoter || {}
    commissionStats.value = res.commission_stats || res.data?.commission_stats || {
      total_commission: 0,
      pending_commission: 0,
      settled_commission: 0,
      withdrawn_commission: 0
    }
    teamStats.value = res.team_stats || res.data?.team_stats || {
      level1_count: 0,
      level2_count: 0,
      total_count: 0
    }
    // Fetch hierarchy after getting promoter details
    await fetchHierarchy()
  } catch (error: any) {
    ElMessage.error(error.message || '获取推广员详情失败')
  } finally {
    loading.value = false
  }
}

async function fetchPolicyList() {
  try {
    const res = await request.get('/distribution/commission-policies/all')
    policyList.value = res.data || []
  } catch (error) {
    policyList.value = []
  }
}

async function fetchPromoterPolicy() {
  try {
    const res = await request.get(`/distribution/promoters/${promoterId.value}/policy`)
    if (res.data) {
      selectedPolicyId.value = res.data.id
    }
  } catch (error) {
    selectedPolicyId.value = ''
  }
}

async function fetchHierarchy() {
  try {
    // Fetch parent promoter
    const parentId = promoter.value.parent_id || (promoter.value as any).parent_promoter_id
    if (parentId) {
      try {
        const parentRes = await request.get(`/distribution/promoters/${parentId}`)
        const p = parentRes.promoter || parentRes.data?.promoter
        if (p) {
          parentPromoter.value = {
            id: p.id,
            name: p.name || p.member_name,
            phone: p.phone || p.member_phone,
            avatar: p.member_avatar || p.avatar,
            level_name: p.level_name
          }
        }
      } catch (e) {
        parentPromoter.value = null
      }
    } else {
      parentPromoter.value = null
    }

    // Fetch subordinates (team members with this promoter as parent)
    try {
      const subRes = await request.get('/distribution/promoters', {
        params: { parent_id: promoterId.value, page: 1, page_size: 50 }
      })
      const items = subRes.items || subRes.data?.list || []
      subordinates.value = items.map((item: any) => ({
        id: item.id,
        name: item.name || item.member_name,
        phone: item.phone || item.member_phone,
        avatar: item.member_avatar || item.avatar,
        level_name: item.level_name
      }))
    } catch (e) {
      subordinates.value = []
    }
  } catch (error) {
    parentPromoter.value = null
    subordinates.value = []
  }
}

function handlePolicyChange(policyId: string) {
  selectedPolicyId.value = policyId
}

async function associatePolicy() {
  if (!selectedPolicyId.value) {
    ElMessage.warning('请选择分佣政策')
    return
  }

  policyLoading.value = true
  try {
    await request.post(`/distribution/promoters/${promoterId.value}/policy`, {
      policy_id: selectedPolicyId.value
    })
    ElMessage.success('关联成功')
    fetchPromoterPolicy()
  } catch (error: any) {
    ElMessage.error(error.message || '关联失败')
  } finally {
    policyLoading.value = false
  }
}

async function searchPromoters(query: string) {
  if (!query) {
    promoterOptions.value = []
    return
  }
  try {
    const res = await request.get('/distribution/promoters', {
      params: { keyword: query, page: 1, page_size: 20, status: 'active' }
    })
    // Filter out current promoter
    const items = res.items || res.data?.list || []
    promoterOptions.value = items.filter((item: any) => item.id !== promoterId.value)
  } catch (error) {
    promoterOptions.value = []
  }
}

async function searchPromotersForSubordinate(query: string) {
  if (!query) {
    subordinateOptions.value = []
    return
  }
  try {
    const res = await request.get('/distribution/promoters', {
      params: { keyword: query, page: 1, page_size: 20, status: 'active' }
    })
    // Filter out current promoter and existing subordinates
    const items = res.items || res.data?.list || []
    const existingIds = new Set([promoterId.value, ...subordinates.value.map(s => s.id)])
    subordinateOptions.value = items.filter((item: any) => !existingIds.has(item.id))
  } catch (error) {
    subordinateOptions.value = []
  }
}

function showRebindParentDialog() {
  rebindParentForm.new_parent_id = ''
  rebindParentForm.remark = ''
  promoterOptions.value = []
  rebindParentDialogVisible.value = true
}

async function handleRebindParent() {
  if (!rebindParentForm.new_parent_id) {
    ElMessage.warning('请选择新上级')
    return
  }

  rebindLoading.value = true
  try {
    await request.put(`/distribution/promoters/${promoterId.value}/parent`, {
      new_parent_id: rebindParentForm.new_parent_id,
      remark: rebindParentForm.remark
    })
    ElMessage.success('换绑上级成功')
    rebindParentDialogVisible.value = false
    fetchPromoterDetail()
  } catch (error: any) {
    ElMessage.error(error.message || '换绑失败')
  } finally {
    rebindLoading.value = false
  }
}

async function handleClearParent() {
  try {
    await ElMessageBox.confirm('确定要清除该推广员的上级关系吗？', '提示', {
      type: 'warning'
    })
    await request.delete(`/distribution/promoters/${promoterId.value}/parent`)
    ElMessage.success('清除上级成功')
    fetchPromoterDetail()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '清除失败')
    }
  }
}

function showAddSubordinateDialog() {
  addSubordinateForm.subordinate_id = ''
  addSubordinateForm.remark = ''
  subordinateOptions.value = []
  addSubordinateDialogVisible.value = true
}

async function handleAddSubordinate() {
  if (!addSubordinateForm.subordinate_id) {
    ElMessage.warning('请选择推广员')
    return
  }

  addSubordinateLoading.value = true
  try {
    // Set current promoter as the parent of the selected subordinate
    await request.put(`/distribution/promoters/${addSubordinateForm.subordinate_id}/parent`, {
      new_parent_id: promoterId.value,
      remark: addSubordinateForm.remark
    })
    ElMessage.success('添加下级成功')
    addSubordinateDialogVisible.value = false
    fetchHierarchy()
  } catch (error: any) {
    ElMessage.error(error.message || '添加失败')
  } finally {
    addSubordinateLoading.value = false
  }
}

function formatMoney(value?: number | string): string {
  // Handle Decimal objects returned as strings from backend
  const num = typeof value === 'string' ? parseFloat(value) : (value || 0)
  return (isNaN(num) ? 0 : num).toFixed(2)
}

function formatTime(time?: string): string {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}
</script>

<style lang="scss" scoped>
.promoter-detail-page {
  padding: 20px;

  .page-header {
    display: flex;
    align-items: center;
    margin-bottom: 20px;

    .page-title {
      margin-left: 16px;
      font-size: 18px;
      font-weight: 500;
    }
  }

  .info-card {
    margin-bottom: 20px;

    .promoter-header {
      display: flex;
      gap: 24px;

      .avatar-section {
        flex-shrink: 0;
      }

      .info-section {
        flex: 1;

        .info-row {
          display: flex;
          align-items: center;
          margin-bottom: 12px;

          .label {
            width: 80px;
            color: #909399;
          }

          .value {
            color: #303133;
          }

          &.policy-row {
            margin-top: 16px;
          }
        }
      }
    }
  }

  .stats-card {
    margin-bottom: 20px;

    .stat-item {
      text-align: center;
      padding: 16px;
      background: #f5f7fa;
      border-radius: 8px;

      .stat-value {
        font-size: 24px;
        font-weight: 600;
        color: #303133;

        &.pending {
          color: #e6a23c;
        }

        &.success {
          color: #67c23a;
        }
      }

      .stat-label {
        font-size: 13px;
        color: #909399;
        margin-top: 8px;
      }
    }
  }

  .hierarchy-card {
    margin-bottom: 20px;

    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;

      .header-actions {
        display: flex;
        gap: 8px;
      }
    }

    .hierarchy-tree {
      padding: 20px;

      .tree-level {
        display: flex;
        flex-direction: column;
        align-items: center;

        &.parent-level {
          margin-bottom: 20px;
        }

        &.current-level {
          margin-bottom: 20px;
        }

        &.subordinate-level {
          margin-top: 20px;
        }
      }

      .tree-node {
        display: flex;
        align-items: center;
        padding: 12px 20px;
        background: #f5f7fa;
        border-radius: 8px;
        gap: 12px;

        &.current-node {
          background: #ecf5ff;
          border: 1px solid #409eff;
        }

        &.parent-node {
          background: #fdf6ec;
          border: 1px solid #e6a23c;
        }

        &.subordinate-node {
          background: #f0f9eb;
          border: 1px solid #67c23a;
          margin: 8px;
        }

        .node-info {
          .node-name {
            font-weight: 500;
            color: #303133;
          }

          .node-meta {
            display: flex;
            align-items: center;
            gap: 8px;
            margin-top: 4px;

            .phone {
              font-size: 12px;
              color: #909399;
            }
          }
        }
      }

      .tree-connector {
        width: 2px;
        height: 20px;
        background: #dcdfe6;
      }

      .tree-connector-up {
        width: 2px;
        height: 20px;
        background: #dcdfe6;
        margin-bottom: 10px;
      }

      .subordinate-list {
        display: flex;
        flex-wrap: wrap;
        justify-content: center;
        gap: 8px;
      }

      .no-subordinates {
        padding: 20px;
      }
    }
  }

  .team-card {
    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
    }

    .team-stats {
      .team-stat-item {
        text-align: center;
        padding: 16px;
        background: #f5f7fa;
        border-radius: 8px;

        .team-stat-value {
          font-size: 28px;
          font-weight: 600;
          color: #409eff;
        }

        .team-stat-label {
          font-size: 13px;
          color: #909399;
          margin-top: 8px;
        }
      }
    }
  }

  .promoter-option {
    display: flex;
    align-items: center;
  }
}
</style>
