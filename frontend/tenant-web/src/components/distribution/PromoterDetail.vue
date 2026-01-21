<template>
  <div class="promoter-detail">
    <!-- 基本信息 -->
    <el-descriptions :column="2" border>
      <el-descriptions-item label="推广员ID">{{ promoter.id }}</el-descriptions-item>
      <el-descriptions-item label="状态">
        <el-tag :type="getPromoterStatusType(promoter.status)" size="small">
          {{ getPromoterStatusLabel(promoter.status) }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="姓名">{{ promoter.name || promoter.member_name || '-' }}</el-descriptions-item>
      <el-descriptions-item label="手机号">{{ promoter.phone || promoter.member_phone || '-' }}</el-descriptions-item>
      <el-descriptions-item label="等级">
        <el-tag type="primary" size="small">{{ promoter.level_name || promoter.level || '-' }}</el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="上级推广员">{{ promoter.parent_name || '-' }}</el-descriptions-item>
      <el-descriptions-item label="加入时间">{{ promoter.created_at }}</el-descriptions-item>
      <el-descriptions-item label="更新时间">{{ promoter.updated_at }}</el-descriptions-item>
    </el-descriptions>

    <!-- 佣金统计 -->
    <div class="section">
      <h4>佣金统计</h4>
      <el-row :gutter="20">
        <el-col :span="6">
          <div class="stat-card">
            <div class="stat-value">¥{{ formatMoney(commissionStats?.total_commission) }}</div>
            <div class="stat-label">累计佣金</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card">
            <div class="stat-value pending">¥{{ formatMoney(commissionStats?.pending_commission) }}</div>
            <div class="stat-label">待结算</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card">
            <div class="stat-value success">¥{{ formatMoney(commissionStats?.settled_commission) }}</div>
            <div class="stat-label">已结算</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card">
            <div class="stat-value">¥{{ formatMoney(commissionStats?.withdrawn_commission) }}</div>
            <div class="stat-label">已提现</div>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 团队统计 -->
    <div class="section">
      <h4>团队统计</h4>
      <el-row :gutter="20">
        <el-col :span="8">
          <div class="stat-card">
            <div class="stat-value">{{ teamStats?.level1_count || 0 }}</div>
            <div class="stat-label">一级团队</div>
          </div>
        </el-col>
        <el-col :span="8">
          <div class="stat-card">
            <div class="stat-value">{{ teamStats?.level2_count || 0 }}</div>
            <div class="stat-label">二级团队</div>
          </div>
        </el-col>
        <el-col :span="8">
          <div class="stat-card">
            <div class="stat-value">{{ teamStats?.total_count || 0 }}</div>
            <div class="stat-label">总团队人数</div>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 业绩统计 -->
    <div class="section">
      <h4>业绩统计</h4>
      <el-row :gutter="20">
        <el-col :span="8">
          <div class="stat-card">
            <div class="stat-value">¥{{ formatMoney(promoter.total_sales) }}</div>
            <div class="stat-label">累计销售额</div>
          </div>
        </el-col>
        <el-col :span="8">
          <div class="stat-card">
            <div class="stat-value">{{ promoter.order_count || 0 }}</div>
            <div class="stat-label">推广订单数</div>
          </div>
        </el-col>
        <el-col :span="8">
          <div class="stat-card">
            <div class="stat-value">{{ promoter.customer_count || 0 }}</div>
            <div class="stat-label">客户数</div>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 清退信息 -->
    <div v-if="promoter.status === 'disabled' && promoter.disable_reason" class="section">
      <h4>清退信息</h4>
      <el-alert type="error" :closable="false">
        <template #title>清退原因：{{ promoter.disable_reason }}</template>
      </el-alert>
    </div>

    <!-- 审核信息 -->
    <div v-if="promoter.status === 'pending' && promoter.audit_remark" class="section">
      <h4>审核备注</h4>
      <el-alert type="warning" :closable="false">
        <template #title>{{ promoter.audit_remark }}</template>
      </el-alert>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  type Promoter,
  type CommissionStats,
  type TeamStats,
  getPromoterStatusLabel,
  getPromoterStatusType
} from '@/api/distribution'

defineProps<{
  promoter: Promoter
  commissionStats?: CommissionStats
  teamStats?: TeamStats
}>()

function formatMoney(value?: number | string): string {
  // Handle Decimal objects returned as strings from backend
  const num = typeof value === 'string' ? parseFloat(value) : (value || 0)
  return (isNaN(num) ? 0 : num).toFixed(2)
}
</script>

<style scoped>
.promoter-detail {
  padding: 10px 0;
}

.section {
  margin-top: 24px;
}

.section h4 {
  margin-bottom: 16px;
  color: #303133;
  font-size: 14px;
  font-weight: 500;
}

.stat-card {
  background: #f5f7fa;
  border-radius: 8px;
  padding: 16px;
  text-align: center;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
}

.stat-value.pending {
  color: #e6a23c;
}

.stat-value.success {
  color: #67c23a;
}

.stat-label {
  font-size: 13px;
  color: #909399;
  margin-top: 8px;
}
</style>
