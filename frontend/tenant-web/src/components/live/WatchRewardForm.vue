<template>
  <el-dialog
    :model-value="visible"
    :title="isEdit ? '编辑观看奖励' : '创建观看奖励'"
    width="700px"
    :close-on-click-modal="false"
    @update:model-value="$emit('update:visible', $event)"
    @closed="handleClosed"
  >
    <el-form
      ref="formRef"
      :model="formData"
      :rules="rules"
      label-width="120px"
      @submit.prevent
    >
      <!-- Basic Info -->
      <el-form-item label="奖励名称" prop="name">
        <el-input
          v-model="formData.name"
          placeholder="请输入奖励名称"
          maxlength="50"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="关联直播间" prop="room_id">
        <el-select
          v-model="formData.room_id"
          placeholder="请选择直播间"
          filterable
          style="width: 100%"
          :disabled="isEdit"
        >
          <el-option
            v-for="room in roomList"
            :key="room.id"
            :label="room.name"
            :value="room.id"
          />
        </el-select>
      </el-form-item>

      <el-form-item label="奖励类型" prop="type">
        <el-radio-group v-model="formData.type" :disabled="isEdit">
          <el-radio value="cash">现金红包</el-radio>
          <el-radio value="points">积分</el-radio>
          <el-radio value="coupon">优惠券</el-radio>
        </el-radio-group>
      </el-form-item>

      <!-- Coupon Selector (only show when type is coupon) -->
      <el-form-item v-if="formData.type === 'coupon'" label="选择优惠券" prop="coupon_id" required>
        <el-select
          v-model="formData.coupon_id"
          placeholder="请选择优惠券"
          filterable
          style="width: 100%"
          :loading="loadingCoupons"
          :disabled="isEdit"
        >
          <el-option
            v-for="coupon in couponList"
            :key="coupon.id"
            :label="`${coupon.name} (${coupon.type === 'discount' ? (coupon.value * 10).toFixed(1) + '折' : '¥' + coupon.value})`"
            :value="coupon.id"
          >
            <div class="coupon-option">
              <span class="coupon-name">{{ coupon.name }}</span>
              <span class="coupon-value">
                {{ coupon.type === 'discount' ? (coupon.value * 10).toFixed(1) + '折' : '¥' + coupon.value }}
              </span>
              <span class="coupon-remain">剩余: {{ coupon.remain }}</span>
            </div>
          </el-option>
        </el-select>
        <div v-if="couponList.length === 0 && !loadingCoupons" class="form-tip" style="color: var(--el-color-warning);">
          暂无可用优惠券，请先在营销中心创建优惠券
        </div>
      </el-form-item>

      <!-- Time Range -->
      <el-form-item label="活动时间" prop="time_range">
        <el-date-picker
          v-model="formData.time_range"
          type="datetimerange"
          range-separator="至"
          start-placeholder="开始时间"
          end-placeholder="结束时间"
          format="YYYY-MM-DD HH:mm"
          value-format="YYYY-MM-DDTHH:mm:ss"
          style="width: 100%"
        />
      </el-form-item>

      <!-- Watch Duration -->
      <el-form-item label="观看时长" prop="watch_duration">
        <el-input-number
          v-model="formData.watch_duration"
          :min="1"
          :max="3600"
          :step="30"
          style="width: 200px"
        />
        <span class="form-tip">秒（用户需观看满此时长才能领取奖励）</span>
      </el-form-item>

      <!-- Budget -->
      <el-form-item label="总预算" prop="total_budget">
        <el-input-number
          v-model="formData.total_budget"
          :min="0"
          :precision="2"
          :step="100"
          style="width: 200px"
        />
        <span class="form-tip">{{ formData.type === 'points' ? '积分' : '元' }}</span>
      </el-form-item>

      <el-form-item label="最大参与人数" prop="max_participants">
        <el-input-number
          v-model="formData.max_participants"
          :min="0"
          :step="10"
          style="width: 200px"
        />
        <span class="form-tip">0表示不限制</span>
      </el-form-item>

      <!-- Auto Claim -->
      <el-form-item label="自动领取">
        <el-switch v-model="formData.auto_claim" />
        <span class="form-tip">开启后，满足条件的用户将自动领取奖励</span>
      </el-form-item>

      <el-form-item v-if="formData.auto_claim" label="自动领取延迟" prop="auto_claim_delay">
        <el-input-number
          v-model="formData.auto_claim_delay"
          :min="0"
          :max="3600"
          :step="10"
          style="width: 200px"
        />
        <span class="form-tip">秒（满足条件后延迟多久自动领取）</span>
      </el-form-item>

      <!-- Level Rewards -->
      <el-form-item label="等级奖励" prop="level_rewards" required>
        <div class="level-rewards">
          <div class="level-reward-header">
            <span class="col-level">会员等级</span>
            <span class="col-amount">奖励金额</span>
            <span class="col-action">操作</span>
          </div>
          <div
            v-for="(item, index) in formData.level_rewards"
            :key="index"
            class="level-reward-item"
          >
            <el-select
              v-model="item.level"
              placeholder="选择等级"
              class="col-level"
            >
              <el-option label="普通会员" value="normal" />
              <el-option label="银卡会员" value="silver" />
              <el-option label="金卡会员" value="gold" />
              <el-option label="钻石会员" value="diamond" />
            </el-select>
            <el-input-number
              v-model="item.amount"
              :min="0"
              :precision="2"
              :step="1"
              class="col-amount"
              placeholder="奖励金额"
            />
            <el-button
              type="danger"
              circle
              size="small"
              class="col-action"
              :disabled="formData.level_rewards.length <= 1"
              @click="removeLevelReward(index)"
            >
              <el-icon><Minus /></el-icon>
            </el-button>
          </div>
          <el-button type="primary" link @click="addLevelReward">
            <el-icon><Plus /></el-icon>
            添加等级奖励
          </el-button>
        </div>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="$emit('update:visible', false)">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="handleSubmit">
        {{ isEdit ? '保存' : '创建' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Minus } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'
import {
  createWatchReward,
  updateWatchReward,
  getLiveRooms,
  type WatchReward,
  type LiveRoom,
  type LevelReward,
} from '@/api/live'
import { getCouponList, type Coupon } from '@/api/coupon'

const props = defineProps<{
  visible: boolean
  reward?: WatchReward | null
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}>()

const formRef = ref<FormInstance>()
const submitting = ref(false)
const roomList = ref<LiveRoom[]>([])
const couponList = ref<Coupon[]>([])
const loadingCoupons = ref(false)

const isEdit = computed(() => !!props.reward?.id)

interface FormData {
  name: string
  room_id: string
  type: 'cash' | 'points' | 'coupon'
  coupon_id: string
  time_range: [string, string] | null
  watch_duration: number
  total_budget: number
  max_participants: number
  auto_claim: boolean
  auto_claim_delay: number
  level_rewards: LevelReward[]
}

const defaultFormData = (): FormData => ({
  name: '',
  room_id: '',
  type: 'cash',
  coupon_id: '',
  time_range: null,
  watch_duration: 60,
  total_budget: 100,
  max_participants: 0,
  auto_claim: false,
  auto_claim_delay: 0,
  level_rewards: [{ level: 'normal', amount: 1 }],
})

const formData = reactive<FormData>(defaultFormData())

const rules: FormRules = {
  name: [
    { required: true, message: '请输入奖励名称', trigger: 'blur' },
    { max: 50, message: '名称不能超过50个字符', trigger: 'blur' },
  ],
  room_id: [
    { required: true, message: '请选择直播间', trigger: 'change' },
  ],
  type: [
    { required: true, message: '请选择奖励类型', trigger: 'change' },
  ],
  coupon_id: [
    { required: true, message: '请选择优惠券', trigger: 'change' },
  ],
  time_range: [
    { required: true, message: '请选择活动时间', trigger: 'change' },
  ],
  watch_duration: [
    { required: true, message: '请输入观看时长', trigger: 'blur' },
  ],
  total_budget: [
    { required: true, message: '请输入总预算', trigger: 'blur' },
  ],
}

// Load rooms
async function loadRooms() {
  try {
    const res = await getLiveRooms({ per_page: 100 })
    roomList.value = res.data || []
  } catch (err) {
    console.error('Failed to load rooms:', err)
  }
}

// Load coupons
async function loadCoupons() {
  loadingCoupons.value = true
  try {
    const res = await getCouponList({ status: 'active', page_size: 100 })
    couponList.value = res.list || []
  } catch (err) {
    console.error('Failed to load coupons:', err)
  } finally {
    loadingCoupons.value = false
  }
}

// Add level reward
function addLevelReward() {
  formData.level_rewards.push({ level: 'normal', amount: 1 })
}

// Remove level reward
function removeLevelReward(index: number) {
  if (formData.level_rewards.length > 1) {
    formData.level_rewards.splice(index, 1)
  }
}

// Reset form
function resetForm() {
  Object.assign(formData, defaultFormData())
  formRef.value?.clearValidate()
}

// Handle dialog closed
function handleClosed() {
  resetForm()
}

// Watch for reward changes
watch(
  () => props.reward,
  (reward) => {
    if (reward) {
      formData.name = reward.name
      formData.room_id = reward.room_id
      formData.type = reward.type
      formData.coupon_id = (reward as any).coupon_id || ''
      formData.time_range = [reward.start_time, reward.end_time]
      formData.watch_duration = reward.watch_duration
      formData.total_budget = reward.total_budget
      formData.max_participants = reward.max_participants
      formData.auto_claim = reward.auto_claim
      formData.auto_claim_delay = reward.auto_claim_delay
      formData.level_rewards = reward.level_rewards?.length
        ? [...reward.level_rewards]
        : [{ level: 'normal', amount: 1 }]
    } else {
      resetForm()
    }
  },
  { immediate: true }
)

// Watch for type changes to load coupons
watch(
  () => formData.type,
  (type) => {
    if (type === 'coupon' && couponList.value.length === 0) {
      loadCoupons()
    }
  }
)

// Submit form
async function handleSubmit() {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    return
  }

  // Validate level rewards
  if (formData.level_rewards.length === 0) {
    ElMessage.warning('请至少添加一个等级奖励')
    return
  }

  for (const lr of formData.level_rewards) {
    if (!lr.level || lr.amount <= 0) {
      ElMessage.warning('请完善等级奖励配置')
      return
    }
  }

  if (!formData.time_range || formData.time_range.length !== 2) {
    ElMessage.warning('请选择活动时间')
    return
  }

  // Validate coupon selection
  if (formData.type === 'coupon' && !formData.coupon_id) {
    ElMessage.warning('请选择优惠券')
    return
  }

  submitting.value = true
  try {
    if (isEdit.value && props.reward) {
      await updateWatchReward(props.reward.id, {
        name: formData.name,
        start_time: formData.time_range[0],
        end_time: formData.time_range[1],
        watch_duration: formData.watch_duration,
        total_budget: formData.total_budget,
        max_participants: formData.max_participants,
        auto_claim: formData.auto_claim,
        auto_claim_delay: formData.auto_claim_delay,
        level_rewards: formData.level_rewards,
      })
      ElMessage.success('保存成功')
    } else {
      await createWatchReward({
        name: formData.name,
        room_id: formData.room_id,
        type: formData.type,
        coupon_id: formData.type === 'coupon' ? formData.coupon_id : undefined,
        start_time: formData.time_range[0],
        end_time: formData.time_range[1],
        watch_duration: formData.watch_duration,
        total_budget: formData.total_budget,
        max_participants: formData.max_participants,
        auto_claim: formData.auto_claim,
        auto_claim_delay: formData.auto_claim_delay,
        level_rewards: formData.level_rewards,
      })
      ElMessage.success('创建成功')
    }
    emit('update:visible', false)
    emit('success')
  } catch (err) {
    ElMessage.error(isEdit.value ? '保存失败' : '创建失败')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadRooms()
})
</script>

<style scoped>
.form-tip {
  margin-left: 8px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.level-rewards {
  width: 100%;
}

.level-reward-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
  font-size: 13px;
  font-weight: 500;
  color: var(--el-text-color-secondary);
  border-bottom: 1px solid var(--el-border-color-lighter);
  margin-bottom: 8px;
}

.level-reward-item {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}

.col-level {
  width: 150px;
}

.col-amount {
  width: 150px;
}

.col-action {
  width: 32px;
}

.coupon-option {
  display: flex;
  align-items: center;
  gap: 12px;
}

.coupon-name {
  flex: 1;
}

.coupon-value {
  color: var(--el-color-danger);
  font-weight: 500;
}

.coupon-remain {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
</style>
