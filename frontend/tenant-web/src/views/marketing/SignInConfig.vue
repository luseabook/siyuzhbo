<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { getSignInConfig, updateSignInConfig, listSignInRecords, type SignInConfig } from '@/api/marketing'

const activeTab = ref('config')
const loading = ref(false)
const saving = ref(false)

// 签到配置
const form = reactive<SignInConfig>({
  is_enabled: false,
  reward_type: 'points',
  daily_reward: 1,
  continuous_bonus: '[]',
  auto_reset_days: 0
})

// 连续签到奖励列表
const bonusList = ref<{ day: number; reward: number }[]>([])

const parseBonusList = () => {
  try {
    bonusList.value = JSON.parse(form.continuous_bonus || '[]')
  } catch {
    bonusList.value = []
  }
}

const addBonus = () => {
  bonusList.value.push({ day: 7, reward: 10 })
}

const removeBonus = (index: number) => {
  bonusList.value.splice(index, 1)
}

const fetchConfig = async () => {
  loading.value = true
  try {
    const res = await getSignInConfig()
    const data = (res as any).data || res
    Object.assign(form, data)
    parseBonusList()
  } catch {
    ElMessage.error('加载签到配置失败')
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  saving.value = true
  form.continuous_bonus = JSON.stringify(bonusList.value)
  try {
    await updateSignInConfig(form)
    ElMessage.success('签到配置保存成功')
  } catch {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

// 签到记录
const records = ref<any[]>([])
const recordTotal = ref(0)
const recordPage = ref(1)
const dateFilter = ref('')

const fetchRecords = async () => {
  loading.value = true
  try {
    const res = await listSignInRecords({ page: recordPage.value, page_size: 20, date: dateFilter.value })
    const data = (res as any).data || res
    records.value = data.items || []
    recordTotal.value = data.total || 0
  } catch {
    ElMessage.error('加载签到记录失败')
  } finally {
    loading.value = false
  }
}

const handleRecordPageChange = (p: number) => {
  recordPage.value = p
  fetchRecords()
}

const handleTabChange = (tab: string) => {
  if (tab === 'records') fetchRecords()
}

onMounted(fetchConfig)
</script>

<template>
  <div class="sign-in-config">
    <el-card shadow="never">
      <el-tabs v-model="activeTab" @tab-change="handleTabChange">
        <!-- 签到配置 -->
        <el-tab-pane label="签到配置" name="config">
          <div v-loading="loading">
            <el-form :model="form" label-width="140px" style="max-width: 700px">
              <el-form-item label="签到功能">
                <el-switch v-model="form.is_enabled" active-text="开启" inactive-text="关闭" />
              </el-form-item>
              <el-form-item label="奖励类型">
                <el-radio-group v-model="form.reward_type">
                  <el-radio value="points">积分</el-radio>
                  <el-radio value="coupon">优惠券</el-radio>
                </el-radio-group>
              </el-form-item>
              <el-form-item label="每日签到奖励">
                <el-input-number v-model="form.daily_reward" :min="0" />
                <span style="margin-left: 8px; color: #909399">{{ form.reward_type === 'points' ? '积分' : '张' }}</span>
              </el-form-item>
              <el-form-item label="自动重置天数">
                <el-input-number v-model="form.auto_reset_days" :min="0" />
                <span style="margin-left: 8px; color: #909399">0 = 不重置，连续累计</span>
              </el-form-item>

              <el-divider content-position="left">连续签到额外奖励</el-divider>
              <div v-for="(item, idx) in bonusList" :key="idx" style="display: flex; align-items: center; gap: 12px; margin-bottom: 12px">
                <span>连续签到</span>
                <el-input-number v-model="item.day" :min="2" size="small" style="width: 100px" />
                <span>天，额外奖励</span>
                <el-input-number v-model="item.reward" :min="1" size="small" style="width: 100px" />
                <span>{{ form.reward_type === 'points' ? '积分' : '张' }}</span>
                <el-button type="danger" size="small" link @click="removeBonus(idx)">删除</el-button>
              </div>
              <el-button type="primary" link @click="addBonus">+ 添加连续签到奖励</el-button>

              <el-form-item style="margin-top: 32px">
                <el-button type="primary" :loading="saving" @click="handleSave">保存配置</el-button>
              </el-form-item>
            </el-form>
          </div>
        </el-tab-pane>

        <!-- 签到记录 -->
        <el-tab-pane label="签到记录" name="records">
          <div style="margin-bottom: 16px">
            <el-date-picker v-model="dateFilter" type="date" placeholder="筛选日期" value-format="YYYY-MM-DD" @change="fetchRecords" style="margin-right: 12px" />
          </div>
          <el-table :data="records" v-loading="loading" stripe>
            <el-table-column prop="nickname" label="用户" min-width="120" />
            <el-table-column prop="phone" label="手机号" width="130" />
            <el-table-column prop="sign_date" label="签到日期" width="120" />
            <el-table-column prop="continuous_days" label="连续天数" width="100" />
            <el-table-column label="奖励" width="120">
              <template #default="{ row }">
                <span style="color: #67c23a; font-weight: 600">+{{ row.reward_amount }}</span>
                <span style="margin-left: 4px; color: #909399">{{ row.reward_type === 'points' ? '积分' : '券' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="时间" width="180">
              <template #default="{ row }">
                {{ new Date(row.created_at).toLocaleString('zh-CN') }}
              </template>
            </el-table-column>
          </el-table>
          <div style="display: flex; justify-content: flex-end; margin-top: 16px">
            <el-pagination :current-page="recordPage" :page-size="20" :total="recordTotal" layout="total, prev, pager, next" @current-change="handleRecordPageChange" />
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<style scoped>
.sign-in-config { padding: 20px; }
</style>
