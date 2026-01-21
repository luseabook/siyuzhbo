<template>
  <div class="shop-settings">
    <el-tabs v-model="activeTab">
      <!-- 基本信息 -->
      <el-tab-pane label="基本信息" name="basic">
        <el-card>
          <el-form :model="form" label-width="120px" v-loading="loading">
            <el-form-item label="店铺名称">
              <el-input v-model="form.shop_name" placeholder="请输入店铺名称" />
            </el-form-item>
            <el-form-item label="店铺Logo">
              <div class="logo-upload">
                <el-input v-model="form.shop_logo" placeholder="Logo URL" style="width: 300px" />
                <el-image v-if="form.shop_logo" :src="form.shop_logo" style="width: 60px; height: 60px; margin-left: 10px" fit="contain" />
              </div>
            </el-form-item>
            <el-form-item label="店铺描述">
              <el-input v-model="form.shop_description" type="textarea" :rows="3" placeholder="请输入店铺描述" />
            </el-form-item>
            <el-form-item label="联系电话">
              <el-input v-model="form.contact_phone" placeholder="请输入联系电话" />
            </el-form-item>
            <el-form-item label="联系邮箱">
              <el-input v-model="form.contact_email" placeholder="请输入联系邮箱" />
            </el-form-item>
            <el-form-item label="联系地址">
              <el-input v-model="form.contact_address" placeholder="请输入联系地址" />
            </el-form-item>
            <el-form-item label="营业时间">
              <el-input v-model="form.business_hours" placeholder="如：09:00-22:00" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveConfig" :loading="saving">保存</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>

      <!-- 首页Banner -->
      <el-tab-pane label="首页Banner" name="banner">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>轮播图配置</span>
              <el-button type="primary" size="small" @click="addBanner">添加Banner</el-button>
            </div>
          </template>
          <div class="banner-list" v-loading="loading">
            <div v-if="banners.length === 0" class="empty-tip">
              暂无Banner，点击上方按钮添加
            </div>
            <draggable v-else v-model="banners" item-key="id" handle=".drag-handle" @end="onBannerSort">
              <template #item="{ element, index }">
                <div class="banner-item">
                  <div class="drag-handle">
                    <el-icon><Rank /></el-icon>
                  </div>
                  <div class="banner-preview">
                    <el-image :src="element.image" fit="cover" style="width: 200px; height: 80px">
                      <template #error>
                        <div class="image-placeholder">暂无图片</div>
                      </template>
                    </el-image>
                  </div>
                  <div class="banner-form">
                    <el-form-item label="图片地址">
                      <el-input v-model="element.image" placeholder="请输入图片URL" size="small" />
                    </el-form-item>
                    <el-form-item label="跳转链接">
                      <el-input v-model="element.link" placeholder="可选，点击跳转的页面路径" size="small" />
                    </el-form-item>
                  </div>
                  <div class="banner-actions">
                    <el-button type="danger" size="small" @click="removeBanner(index)">删除</el-button>
                  </div>
                </div>
              </template>
            </draggable>
            <el-form-item style="margin-top: 20px">
              <el-button type="primary" @click="saveConfig" :loading="saving">保存Banner配置</el-button>
            </el-form-item>
          </div>
        </el-card>
      </el-tab-pane>

      <!-- 订单设置 -->
      <el-tab-pane label="订单设置" name="order">
        <el-card>
          <el-form :model="form" label-width="180px" v-loading="loading">
            <el-form-item label="订单自动取消时间">
              <el-input-number v-model="form.order_auto_cancel_minutes" :min="1" :max="1440" />
              <span class="form-tip">分钟（未支付订单自动取消）</span>
            </el-form-item>
            <el-form-item label="订单自动确认收货">
              <el-input-number v-model="form.order_auto_receive_days" :min="1" :max="30" />
              <span class="form-tip">天（发货后自动确认收货）</span>
            </el-form-item>
            <el-form-item label="订单自动完成">
              <el-input-number v-model="form.order_auto_complete_days" :min="1" :max="30" />
              <span class="form-tip">天（确认收货后自动完成）</span>
            </el-form-item>
            <el-form-item label="退款自动同意">
              <el-input-number v-model="form.refund_auto_agree_days" :min="1" :max="30" />
              <span class="form-tip">天（商家未处理自动同意）</span>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveConfig" :loading="saving">保存</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>

      <!-- 退货地址 -->
      <el-tab-pane label="退货地址" name="refund">
        <el-card>
          <el-form :model="form" label-width="120px" v-loading="loading">
            <el-form-item label="收货人">
              <el-input v-model="form.refund_return_name" placeholder="请输入退货收货人" />
            </el-form-item>
            <el-form-item label="联系电话">
              <el-input v-model="form.refund_return_phone" placeholder="请输入退货联系电话" />
            </el-form-item>
            <el-form-item label="退货地址">
              <el-input v-model="form.refund_return_address" type="textarea" :rows="2" placeholder="请输入退货地址" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveConfig" :loading="saving">保存</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Rank } from '@element-plus/icons-vue'
import draggable from 'vuedraggable'
import request from '@/api/request'

interface BannerItem {
  id: string
  image: string
  link: string
}

interface ShopConfig {
  shop_name: string
  shop_logo: string
  shop_description: string
  contact_phone: string
  contact_email: string
  contact_address: string
  business_hours: string
  order_auto_cancel_minutes: number
  order_auto_receive_days: number
  order_auto_complete_days: number
  refund_auto_agree_days: number
  refund_return_name: string
  refund_return_phone: string
  refund_return_address: string
  settings: {
    banners?: BannerItem[]
  }
}

const activeTab = ref('basic')
const loading = ref(false)
const saving = ref(false)

const form = ref<ShopConfig>({
  shop_name: '',
  shop_logo: '',
  shop_description: '',
  contact_phone: '',
  contact_email: '',
  contact_address: '',
  business_hours: '',
  order_auto_cancel_minutes: 30,
  order_auto_receive_days: 15,
  order_auto_complete_days: 7,
  refund_auto_agree_days: 7,
  refund_return_name: '',
  refund_return_phone: '',
  refund_return_address: '',
  settings: {}
})

const banners = ref<BannerItem[]>([])

const fetchConfig = async () => {
  loading.value = true
  try {
    const res = await request.get<ShopConfig>('/operator/shop/config')
    if (res) {
      form.value = { ...form.value, ...res }
      banners.value = res.settings?.banners || []
    }
  } catch (e) {
    console.error('Failed to fetch shop config:', e)
  } finally {
    loading.value = false
  }
}

const saveConfig = async () => {
  saving.value = true
  try {
    // 将 banners 合并到 settings
    const data = {
      ...form.value,
      settings: {
        ...form.value.settings,
        banners: banners.value
      }
    }
    await request.put('/operator/shop/config', data)
    ElMessage.success('保存成功')
  } catch (e: any) {
    ElMessage.error(e.message || '保存失败')
  } finally {
    saving.value = false
  }
}

const addBanner = () => {
  banners.value.push({
    id: Date.now().toString(),
    image: '',
    link: ''
  })
}

const removeBanner = (index: number) => {
  banners.value.splice(index, 1)
}

const onBannerSort = () => {
  // 拖拽排序后自动更新顺序
}

onMounted(() => {
  fetchConfig()
})
</script>

<style scoped>
.shop-settings {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.logo-upload {
  display: flex;
  align-items: center;
}

.form-tip {
  margin-left: 10px;
  color: #909399;
  font-size: 12px;
}

.banner-list {
  min-height: 100px;
}

.empty-tip {
  text-align: center;
  color: #909399;
  padding: 40px 0;
}

.banner-item {
  display: flex;
  align-items: center;
  padding: 15px;
  margin-bottom: 10px;
  background: #f5f7fa;
  border-radius: 8px;
  gap: 15px;
}

.drag-handle {
  cursor: move;
  color: #909399;
  font-size: 20px;
}

.banner-preview {
  flex-shrink: 0;
}

.image-placeholder {
  width: 200px;
  height: 80px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #e9ecef;
  color: #909399;
  font-size: 12px;
}

.banner-form {
  flex: 1;
}

.banner-form .el-form-item {
  margin-bottom: 10px;
}

.banner-actions {
  flex-shrink: 0;
}
</style>
