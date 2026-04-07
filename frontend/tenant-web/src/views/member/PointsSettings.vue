<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getPointsSettings, updatePointsSettings, type PointsSettings } from '@/api/points'

const loading = ref(false)
const saving = ref(false)

const form = reactive<PointsSettings>({
  id: 'default',
  name: '积分',
  description: '',
  reward_enabled: false,
  reward_ratio: 0,
  reward_trigger: 'confirmed',
  deduct_enabled: false,
  deduct_rate: 0,
  deduct_min_order: 0,
  deduct_max_ratio: 0,
  convert_to_balance: false,
  convert_rate: 0
})

const fetchSettings = async () => {
  loading.value = true
  try {
    const res = await getPointsSettings()
    const data = (res as any).data || res
    Object.assign(form, data)
  } catch {
    ElMessage.error('加载积分配置失败')
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  saving.value = true
  try {
    await updatePointsSettings(form)
    ElMessage.success('积分配置保存成功')
  } catch {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(fetchSettings)
</script>

<template>
  <div class="points-settings" v-loading="loading">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span class="title">积分配置</span>
          <el-button type="primary" :loading="saving" @click="handleSave">保存设置</el-button>
        </div>
      </template>

      <el-form :model="form" label-width="140px" label-position="right">
        <!-- 基本信息 -->
        <el-divider content-position="left">基本信息</el-divider>
        <el-form-item label="积分名称">
          <el-input v-model="form.name" placeholder="例如：积分、金币" style="width: 300px" />
        </el-form-item>
        <el-form-item label="积分说明">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="积分规则说明（展示给用户）" style="width: 500px" />
        </el-form-item>

        <!-- 赠送规则 -->
        <el-divider content-position="left">赠送规则</el-divider>
        <el-form-item label="消费赠送">
          <el-switch v-model="form.reward_enabled" active-text="开启" inactive-text="关闭" />
        </el-form-item>
        <template v-if="form.reward_enabled">
          <el-form-item label="赠送比例">
            <el-input-number v-model="form.reward_ratio" :min="0" :max="100" :precision="2" />
            <span class="form-tip">消费1元赠送 {{ form.reward_ratio }} 积分</span>
          </el-form-item>
          <el-form-item label="赠送时机">
            <el-radio-group v-model="form.reward_trigger">
              <el-radio value="confirmed">确认收货后</el-radio>
              <el-radio value="paid">支付成功后</el-radio>
            </el-radio-group>
          </el-form-item>
        </template>

        <!-- 抵扣规则 -->
        <el-divider content-position="left">抵扣规则</el-divider>
        <el-form-item label="积分抵扣">
          <el-switch v-model="form.deduct_enabled" active-text="开启" inactive-text="关闭" />
        </el-form-item>
        <template v-if="form.deduct_enabled">
          <el-form-item label="抵扣比例">
            <el-input-number v-model="form.deduct_rate" :min="0" :precision="2" />
            <span class="form-tip">{{ form.deduct_rate }} 积分 = 1元</span>
          </el-form-item>
          <el-form-item label="起用门槛">
            <el-input-number v-model="form.deduct_min_order" :min="0" :precision="2" />
            <span class="form-tip">订单满 {{ form.deduct_min_order }}元 可使用积分抵扣</span>
          </el-form-item>
          <el-form-item label="最高抵扣">
            <el-input-number v-model="form.deduct_max_ratio" :min="0" :max="100" :precision="1" />
            <span class="form-tip">最多可抵扣订单金额的 {{ form.deduct_max_ratio }}%</span>
          </el-form-item>
        </template>

        <!-- 转余额 -->
        <el-divider content-position="left">积分兑换</el-divider>
        <el-form-item label="积分转余额">
          <el-switch v-model="form.convert_to_balance" active-text="开启" inactive-text="关闭" />
        </el-form-item>
        <template v-if="form.convert_to_balance">
          <el-form-item label="兑换比例">
            <el-input-number v-model="form.convert_rate" :min="0" :precision="2" />
            <span class="form-tip">{{ form.convert_rate }} 积分 = 1元余额</span>
          </el-form-item>
        </template>
      </el-form>
    </el-card>
  </div>
</template>

<style scoped>
.points-settings {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.card-header .title {
  font-size: 16px;
  font-weight: 600;
}
.form-tip {
  margin-left: 12px;
  color: #909399;
  font-size: 13px;
}
</style>
