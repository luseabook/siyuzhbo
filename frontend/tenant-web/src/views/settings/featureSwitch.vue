<template>
  <div class="feature-switch-config">
    <!-- 审核模式卡片 -->
    <el-card class="review-mode-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span class="title">
            <el-icon><Warning /></el-icon>
            审核模式
          </span>
          <el-tag :type="config.review_mode ? 'danger' : 'success'" size="small">
            {{ config.review_mode ? '已开启' : '已关闭' }}
          </el-tag>
        </div>
      </template>
      <div class="review-mode-content">
        <div class="description">
          <p>开启审核模式后，小程序将自动隐藏以下功能入口，以便通过应用商店审核：</p>
          <ul>
            <li>直播相关功能（直播入口、直播列表、直播间）</li>
            <li>分销推广功能（分销中心、推广海报）</li>
          </ul>
          <p class="tip">
            <el-icon><InfoFilled /></el-icon>
            审核通过后，请关闭审核模式以恢复所有功能
          </p>
        </div>
        <div class="switch-wrapper">
          <el-switch
            v-model="config.review_mode"
            :loading="loading"
            size="large"
            active-text="开启"
            inactive-text="关闭"
            @change="handleReviewModeChange"
          />
        </div>
      </div>
    </el-card>

    <!-- 功能模块开关 -->
    <el-card class="feature-modules-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span class="title">
            <el-icon><Setting /></el-icon>
            功能模块开关
          </span>
          <span class="subtitle">单独控制各功能模块的显示/隐藏</span>
        </div>
      </template>

      <div class="feature-modules">
        <!-- 直播功能 -->
        <div class="feature-group">
          <div class="group-title">
            <el-icon><VideoCamera /></el-icon>
            直播功能
          </div>
          <div class="feature-items">
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">直播功能</span>
                <span class="desc">控制直播入口、直播列表、直播间等功能的显示</span>
              </div>
              <el-switch
                v-model="config.enable_live"
                :loading="loading"
                :disabled="config.review_mode"
                @change="(val: boolean) => handleFeatureChange('enable_live', val)"
              />
            </div>
          </div>
        </div>

        <!-- 营销功能 -->
        <div class="feature-group">
          <div class="group-title">
            <el-icon><Promotion /></el-icon>
            营销功能
          </div>
          <div class="feature-items">
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">分销推广</span>
                <span class="desc">控制分销中心、推广海报、佣金等功能的显示</span>
              </div>
              <el-switch
                v-model="config.enable_distribution"
                :loading="loading"
                :disabled="config.review_mode"
                @change="(val: boolean) => handleFeatureChange('enable_distribution', val)"
              />
            </div>
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">优惠券</span>
                <span class="desc">控制优惠券领取、使用等功能的显示</span>
              </div>
              <el-switch
                v-model="config.enable_coupon"
                :loading="loading"
                @change="(val: boolean) => handleFeatureChange('enable_coupon', val)"
              />
            </div>
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">红包功能</span>
                <span class="desc">控制红包领取、红包雨等功能的显示</span>
              </div>
              <el-switch
                v-model="config.enable_red_packet"
                :loading="loading"
                @change="(val: boolean) => handleFeatureChange('enable_red_packet', val)"
              />
            </div>
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">秒杀活动</span>
                <span class="desc">控制秒杀活动入口和商品的显示</span>
              </div>
              <el-switch
                v-model="config.enable_seckill"
                :loading="loading"
                @change="(val: boolean) => handleFeatureChange('enable_seckill', val)"
              />
            </div>
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">拼团活动</span>
                <span class="desc">控制拼团活动入口和商品的显示</span>
              </div>
              <el-switch
                v-model="config.enable_combination"
                :loading="loading"
                @change="(val: boolean) => handleFeatureChange('enable_combination', val)"
              />
            </div>
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">砍价活动</span>
                <span class="desc">控制砍价活动入口和商品的显示</span>
                <span class="not-implemented">（功能开发中）</span>
              </div>
              <el-switch
                v-model="config.enable_bargain"
                :loading="loading"
                disabled
              />
            </div>
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">促销活动</span>
                <span class="desc">控制满减、满折、满赠等促销活动的显示</span>
              </div>
              <el-switch
                v-model="config.enable_promotion"
                :loading="loading"
                @change="(val: boolean) => handleFeatureChange('enable_promotion', val)"
              />
            </div>
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">新人专享</span>
                <span class="desc">控制新人专享活动入口的显示</span>
                <span class="not-implemented">（功能开发中）</span>
              </div>
              <el-switch
                v-model="config.enable_newcomer"
                :loading="loading"
                disabled
              />
            </div>
          </div>
        </div>

        <!-- 积分功能 -->
        <div class="feature-group">
          <div class="group-title">
            <el-icon><Medal /></el-icon>
            积分功能
          </div>
          <div class="feature-items">
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">积分商城</span>
                <span class="desc">控制积分商城入口和积分兑换功能的显示</span>
                <span class="not-implemented">（功能开发中）</span>
              </div>
              <el-switch
                v-model="config.enable_integral"
                :loading="loading"
                disabled
              />
            </div>
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">抽奖活动</span>
                <span class="desc">控制抽奖活动入口的显示</span>
                <span class="not-implemented">（功能开发中）</span>
              </div>
              <el-switch
                v-model="config.enable_lottery"
                :loading="loading"
                disabled
              />
            </div>
          </div>
        </div>

        <!-- 客服功能 -->
        <div class="feature-group">
          <div class="group-title">
            <el-icon><Service /></el-icon>
            客服功能
          </div>
          <div class="feature-items">
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">在线客服</span>
                <span class="desc">控制在线客服入口的显示</span>
                <span class="not-implemented">（功能开发中）</span>
              </div>
              <el-switch
                v-model="config.enable_customer_service"
                :loading="loading"
                disabled
              />
            </div>
            <div class="feature-item">
              <div class="feature-info">
                <span class="name">意见反馈</span>
                <span class="desc">控制意见反馈入口的显示</span>
              </div>
              <el-switch
                v-model="config.enable_feedback"
                :loading="loading"
                @change="(val: boolean) => handleFeatureChange('enable_feedback', val)"
              />
            </div>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>


<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Warning,
  InfoFilled,
  Setting,
  VideoCamera,
  Promotion,
  Medal,
  Service
} from '@element-plus/icons-vue'
import {
  getFeatureSwitchConfig,
  updateFeatureSwitchConfig,
  type FeatureSwitch,
  type UpdateFeatureSwitchRequest
} from '@/api/featureSwitch'

const loading = ref(false)

const config = reactive<FeatureSwitch>({
  id: '',
  tenant_id: '',
  review_mode: false,
  enable_live: true,
  enable_distribution: true,
  enable_coupon: true,
  enable_red_packet: true,
  enable_seckill: true,
  enable_combination: true,
  enable_bargain: true,
  enable_integral: true,
  enable_lottery: true,
  enable_promotion: true,
  enable_newcomer: true,
  enable_customer_service: true,
  enable_feedback: true,
  created_at: '',
  updated_at: ''
})

// Load config on mount
onMounted(async () => {
  await loadConfig()
})

async function loadConfig() {
  loading.value = true
  try {
    const res = await getFeatureSwitchConfig()
    if (res.config) {
      Object.assign(config, res.config)
    }
  } catch (error) {
    console.error('Failed to load feature switch config:', error)
    ElMessage.error('加载功能开关配置失败')
  } finally {
    loading.value = false
  }
}

// Handle review mode change with confirmation
async function handleReviewModeChange(value: boolean) {
  const action = value ? '开启' : '关闭'
  const message = value
    ? '开启审核模式后，小程序将自动隐藏直播和分销功能。确定要开启吗？'
    : '关闭审核模式后，小程序将恢复显示所有功能。确定要关闭吗？'

  try {
    await ElMessageBox.confirm(message, `${action}审核模式`, {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await updateConfig({ review_mode: value })
    ElMessage.success(`审核模式已${action}`)
  } catch (error) {
    // User cancelled or error occurred, revert the switch
    config.review_mode = !value
    if (error !== 'cancel') {
      console.error('Failed to update review mode:', error)
    }
  }
}

// Handle individual feature change
async function handleFeatureChange(key: keyof UpdateFeatureSwitchRequest, value: boolean) {
  try {
    await updateConfig({ [key]: value })
    ElMessage.success('功能开关已更新')
  } catch (error) {
    // Revert the switch on error
    (config as Record<string, unknown>)[key] = !value
    console.error('Failed to update feature switch:', error)
  }
}

// Update config API call
async function updateConfig(data: UpdateFeatureSwitchRequest) {
  loading.value = true
  try {
    const res = await updateFeatureSwitchConfig(data)
    if (res.config) {
      Object.assign(config, res.config)
    }
  } finally {
    loading.value = false
  }
}
</script>


<style scoped>
.feature-switch-config {
  padding: 20px;
}

.review-mode-card {
  margin-bottom: 20px;
}

.review-mode-card :deep(.el-card__header) {
  background: linear-gradient(135deg, #fff6f6 0%, #fff 100%);
  border-bottom: 1px solid #fde2e2;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.card-header .title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.card-header .subtitle {
  font-size: 12px;
  color: #909399;
}

.review-mode-content {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}

.review-mode-content .description {
  flex: 1;
}

.review-mode-content .description p {
  margin: 0 0 12px 0;
  color: #606266;
  line-height: 1.6;
}

.review-mode-content .description ul {
  margin: 0 0 12px 0;
  padding-left: 20px;
  color: #909399;
}

.review-mode-content .description ul li {
  margin-bottom: 4px;
}

.review-mode-content .description .tip {
  display: flex;
  align-items: center;
  gap: 4px;
  color: #e6a23c;
  font-size: 13px;
}

.switch-wrapper {
  margin-left: 40px;
  padding-top: 10px;
}

.feature-modules-card :deep(.el-card__header) {
  background: linear-gradient(135deg, #f0f9ff 0%, #fff 100%);
  border-bottom: 1px solid #d9ecff;
}

.feature-modules {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.feature-group {
  border: 1px solid #ebeef5;
  border-radius: 8px;
  overflow: hidden;
}

.group-title {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: #f5f7fa;
  font-size: 14px;
  font-weight: 600;
  color: #303133;
  border-bottom: 1px solid #ebeef5;
}

.feature-items {
  padding: 8px 0;
}

.feature-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  transition: background-color 0.2s;
}

.feature-item:hover {
  background-color: #f5f7fa;
}

.feature-item:not(:last-child) {
  border-bottom: 1px solid #f0f0f0;
}

.feature-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.feature-info .name {
  font-size: 14px;
  font-weight: 500;
  color: #303133;
}

.feature-info .desc {
  font-size: 12px;
  color: #909399;
}

.feature-info .not-implemented {
  font-size: 12px;
  color: #e6a23c;
  font-weight: 500;
}
</style>
