<template>
  <div class="user-center-setting">
    <el-card>
      <template #header>
        <div class="card-header">
          <el-button @click="goBack"><el-icon><ArrowLeft /></el-icon> 返回</el-button>
          <span class="title">个人中心装修</span>
          <el-button type="primary" @click="handleSave" :loading="saving">保存设置</el-button>
        </div>
      </template>

      <div class="setting-content">
        <!-- 左侧配置 -->
        <div class="config-panel">
          <el-tabs v-model="activeTab">
            <el-tab-pane label="头部设置" name="header">
              <el-form label-width="100px">
                <el-form-item label="背景样式">
                  <el-radio-group v-model="config.header.bgType">
                    <el-radio value="color">纯色</el-radio>
                    <el-radio value="gradient">渐变</el-radio>
                    <el-radio value="image">图片</el-radio>
                  </el-radio-group>
                </el-form-item>

                <el-form-item label="背景颜色" v-if="config.header.bgType === 'color'">
                  <el-color-picker v-model="config.header.bgColor" />
                </el-form-item>

                <el-form-item label="渐变色" v-if="config.header.bgType === 'gradient'">
                  <div class="gradient-colors">
                    <el-color-picker v-model="config.header.gradientStart" />
                    <span>→</span>
                    <el-color-picker v-model="config.header.gradientEnd" />
                  </div>
                </el-form-item>

                <el-form-item label="背景图片" v-if="config.header.bgType === 'image'">
                  <el-input v-model="config.header.bgImage" placeholder="输入图片URL" />
                </el-form-item>

                <el-form-item label="头部高度">
                  <el-slider v-model="config.header.height" :min="150" :max="300" :step="10" />
                </el-form-item>
              </el-form>
            </el-tab-pane>

            <el-tab-pane label="订单入口" name="order">
              <el-form label-width="100px">
                <el-form-item label="显示订单入口">
                  <el-switch v-model="config.order.show" />
                </el-form-item>

                <template v-if="config.order.show">
                  <el-form-item label="入口样式">
                    <el-radio-group v-model="config.order.style">
                      <el-radio value="icon">图标模式</el-radio>
                      <el-radio value="card">卡片模式</el-radio>
                    </el-radio-group>
                  </el-form-item>

                  <el-form-item label="显示项目">
                    <el-checkbox-group v-model="config.order.items">
                      <el-checkbox value="pending_payment">待付款</el-checkbox>
                      <el-checkbox value="pending_shipment">待发货</el-checkbox>
                      <el-checkbox value="pending_receipt">待收货</el-checkbox>
                      <el-checkbox value="pending_review">待评价</el-checkbox>
                      <el-checkbox value="after_sale">售后</el-checkbox>
                    </el-checkbox-group>
                  </el-form-item>
                </template>
              </el-form>
            </el-tab-pane>

            <el-tab-pane label="功能菜单" name="menu">
              <div class="menu-config">
                <div v-for="(item, index) in config.menus" :key="index" class="menu-item-config">
                  <el-form label-width="80px" inline>
                    <el-form-item label="图标">
                      <el-select v-model="item.icon" style="width: 120px">
                        <el-option
                          v-for="icon in menuIcons"
                          :key="icon.value"
                          :label="icon.label"
                          :value="icon.value"
                        >
                          <span>{{ icon.emoji }} {{ icon.label }}</span>
                        </el-option>
                      </el-select>
                    </el-form-item>
                    <el-form-item label="名称">
                      <el-input v-model="item.name" style="width: 100px" />
                    </el-form-item>
                    <el-form-item label="链接">
                      <el-input v-model="item.link" style="width: 180px" placeholder="页面路径" />
                    </el-form-item>
                    <el-button type="danger" link @click="removeMenu(index)">
                      <el-icon><Delete /></el-icon>
                    </el-button>
                  </el-form>
                </div>
                <el-button type="primary" link @click="addMenu">
                  <el-icon><Plus /></el-icon> 添加菜单
                </el-button>
              </div>
            </el-tab-pane>

            <el-tab-pane label="会员信息" name="member">
              <el-form label-width="120px">
                <el-form-item label="显示会员等级">
                  <el-switch v-model="config.member.showLevel" />
                </el-form-item>
                <el-form-item label="显示积分">
                  <el-switch v-model="config.member.showPoints" />
                </el-form-item>
                <el-form-item label="显示余额">
                  <el-switch v-model="config.member.showBalance" />
                </el-form-item>
                <el-form-item label="显示优惠券">
                  <el-switch v-model="config.member.showCoupon" />
                </el-form-item>
                <el-form-item label="显示收藏">
                  <el-switch v-model="config.member.showCollect" />
                </el-form-item>
                <el-form-item label="显示足迹">
                  <el-switch v-model="config.member.showHistory" />
                </el-form-item>
              </el-form>
            </el-tab-pane>
          </el-tabs>
        </div>

        <!-- 右侧预览 -->
        <div class="preview-panel">
          <div class="phone-frame">
            <div class="phone-header">
              <div class="status-bar">9:41</div>
            </div>
            <div class="phone-content">
              <!-- 用户头部 -->
              <div class="user-header" :style="headerStyle">
                <div class="user-info">
                  <div class="avatar">
                    <img src="https://via.placeholder.com/80" alt="avatar" />
                  </div>
                  <div class="info">
                    <div class="nickname">用户昵称</div>
                    <div class="level" v-if="config.member.showLevel">
                      <span class="level-tag">VIP会员</span>
                    </div>
                  </div>
                  <div class="settings">⚙️</div>
                </div>

                <!-- 会员数据 -->
                <div class="member-stats" v-if="showMemberStats">
                  <div class="stat-item" v-if="config.member.showBalance">
                    <div class="value">128.00</div>
                    <div class="label">余额</div>
                  </div>
                  <div class="stat-item" v-if="config.member.showPoints">
                    <div class="value">2680</div>
                    <div class="label">积分</div>
                  </div>
                  <div class="stat-item" v-if="config.member.showCoupon">
                    <div class="value">5</div>
                    <div class="label">优惠券</div>
                  </div>
                  <div class="stat-item" v-if="config.member.showCollect">
                    <div class="value">12</div>
                    <div class="label">收藏</div>
                  </div>
                </div>
              </div>

              <!-- 订单入口 -->
              <div class="order-section" v-if="config.order.show">
                <div class="section-header">
                  <span>我的订单</span>
                  <span class="more">全部订单 ›</span>
                </div>
                <div class="order-icons" :class="config.order.style">
                  <div class="order-item" v-if="config.order.items.includes('pending_payment')">
                    <span class="icon">💰</span>
                    <span class="text">待付款</span>
                  </div>
                  <div class="order-item" v-if="config.order.items.includes('pending_shipment')">
                    <span class="icon">📦</span>
                    <span class="text">待发货</span>
                  </div>
                  <div class="order-item" v-if="config.order.items.includes('pending_receipt')">
                    <span class="icon">🚚</span>
                    <span class="text">待收货</span>
                  </div>
                  <div class="order-item" v-if="config.order.items.includes('pending_review')">
                    <span class="icon">⭐</span>
                    <span class="text">待评价</span>
                  </div>
                  <div class="order-item" v-if="config.order.items.includes('after_sale')">
                    <span class="icon">🔄</span>
                    <span class="text">售后</span>
                  </div>
                </div>
              </div>

              <!-- 功能菜单 -->
              <div class="menu-section">
                <div class="menu-list">
                  <div class="menu-item" v-for="(item, index) in config.menus" :key="index">
                    <span class="menu-icon">{{ getMenuEmoji(item.icon) }}</span>
                    <span class="menu-name">{{ item.name }}</span>
                    <span class="menu-arrow">›</span>
                  </div>
                </div>
              </div>
            </div>
            <div class="phone-footer">
              <div class="tab-bar">
                <div class="tab-item">🏠 首页</div>
                <div class="tab-item">📦 分类</div>
                <div class="tab-item">🛒 购物车</div>
                <div class="tab-item active">👤 我的</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Delete, Plus } from '@element-plus/icons-vue'
import { getUserCenterConfig, saveUserCenterConfig } from '@/api/diy'

const router = useRouter()
const saving = ref(false)
const activeTab = ref('header')

const menuIcons = [
  { value: 'address', emoji: '📍', label: '地址' },
  { value: 'coupon', emoji: '🎫', label: '优惠券' },
  { value: 'collect', emoji: '⭐', label: '收藏' },
  { value: 'history', emoji: '👣', label: '足迹' },
  { value: 'service', emoji: '💬', label: '客服' },
  { value: 'help', emoji: '❓', label: '帮助' },
  { value: 'about', emoji: 'ℹ️', label: '关于' },
  { value: 'setting', emoji: '⚙️', label: '设置' },
  { value: 'share', emoji: '📤', label: '分享' },
  { value: 'invite', emoji: '👥', label: '邀请' }
]

const config = ref({
  header: {
    bgType: 'gradient' as 'color' | 'gradient' | 'image',
    bgColor: '#e93323',
    gradientStart: '#e93323',
    gradientEnd: '#ff6b35',
    bgImage: '',
    height: 200
  },
  order: {
    show: true,
    style: 'icon' as 'icon' | 'card',
    items: ['pending_payment', 'pending_shipment', 'pending_receipt', 'pending_review', 'after_sale']
  },
  menus: [
    { icon: 'address', name: '收货地址', link: '/pages/users/address/list' },
    { icon: 'coupon', name: '优惠券', link: '/pages/users/coupon/list' },
    { icon: 'collect', name: '我的收藏', link: '/pages/users/collect/list' },
    { icon: 'history', name: '浏览记录', link: '/pages/users/history/list' },
    { icon: 'service', name: '联系客服', link: '' },
    { icon: 'help', name: '帮助中心', link: '/pages/users/help/list' },
    { icon: 'about', name: '关于我们', link: '/pages/users/about' }
  ],
  member: {
    showLevel: true,
    showPoints: true,
    showBalance: true,
    showCoupon: true,
    showCollect: true,
    showHistory: false
  }
})

const headerStyle = computed(() => {
  const h = config.value.header
  if (h.bgType === 'gradient') {
    return {
      background: `linear-gradient(135deg, ${h.gradientStart} 0%, ${h.gradientEnd} 100%)`,
      height: h.height + 'px'
    }
  } else if (h.bgType === 'image' && h.bgImage) {
    return {
      backgroundImage: `url(${h.bgImage})`,
      backgroundSize: 'cover',
      height: h.height + 'px'
    }
  }
  return {
    background: h.bgColor,
    height: h.height + 'px'
  }
})

const showMemberStats = computed(() => {
  const m = config.value.member
  return m.showBalance || m.showPoints || m.showCoupon || m.showCollect
})

function getMenuEmoji(icon: string) {
  return menuIcons.find(i => i.value === icon)?.emoji || '📌'
}

function addMenu() {
  config.value.menus.push({
    icon: 'help',
    name: '新菜单',
    link: ''
  })
}

function removeMenu(index: number) {
  config.value.menus.splice(index, 1)
}

function goBack() {
  router.back()
}

async function loadConfig() {
  try {
    const res = await getUserCenterConfig()
    if (res && res.data) {
      config.value = { ...config.value, ...res.data }
    }
  } catch (e) {
    console.log('使用默认个人中心配置')
  }
}

async function handleSave() {
  saving.value = true
  try {
    await saveUserCenterConfig(config.value)
    ElMessage.success('保存成功')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '保存失败')
  } finally {
    saving.value = false
  }
}

loadConfig()
</script>

<style scoped lang="scss">
.user-center-setting {
  padding: 20px;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 20px;

  .title {
    flex: 1;
    font-size: 16px;
    font-weight: 600;
  }
}

.setting-content {
  display: flex;
  gap: 40px;
}

.config-panel {
  flex: 1;
  max-width: 600px;
}

.gradient-colors {
  display: flex;
  align-items: center;
  gap: 12px;
}

.menu-config {
  .menu-item-config {
    background: #fafafa;
    padding: 12px;
    border-radius: 8px;
    margin-bottom: 12px;
  }
}

.preview-panel {
  flex-shrink: 0;
}

.phone-frame {
  width: 375px;
  height: 700px;
  background: #f5f5f5;
  border-radius: 40px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.15);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.phone-header {
  background: transparent;
  position: absolute;
  width: 100%;
  z-index: 10;

  .status-bar {
    text-align: center;
    padding: 8px;
    font-size: 12px;
    color: #fff;
  }
}

.phone-content {
  flex: 1;
  overflow-y: auto;
  position: relative;
}

.user-header {
  padding: 60px 20px 20px;
  color: #fff;

  .user-info {
    display: flex;
    align-items: center;
    margin-bottom: 20px;
  }

  .avatar {
    width: 60px;
    height: 60px;
    border-radius: 50%;
    overflow: hidden;
    border: 2px solid rgba(255, 255, 255, 0.5);

    img {
      width: 100%;
      height: 100%;
    }
  }

  .info {
    flex: 1;
    margin-left: 16px;
  }

  .nickname {
    font-size: 18px;
    font-weight: 600;
    margin-bottom: 4px;
  }

  .level-tag {
    background: rgba(255, 255, 255, 0.2);
    padding: 2px 8px;
    border-radius: 10px;
    font-size: 12px;
  }

  .settings {
    font-size: 20px;
  }

  .member-stats {
    display: flex;
    justify-content: space-around;
    background: rgba(255, 255, 255, 0.15);
    border-radius: 12px;
    padding: 16px;
  }

  .stat-item {
    text-align: center;

    .value {
      font-size: 18px;
      font-weight: 600;
    }

    .label {
      font-size: 12px;
      opacity: 0.8;
      margin-top: 4px;
    }
  }
}

.order-section {
  background: #fff;
  margin: 12px;
  border-radius: 12px;
  padding: 16px;

  .section-header {
    display: flex;
    justify-content: space-between;
    margin-bottom: 16px;
    font-size: 15px;
    font-weight: 500;

    .more {
      font-size: 13px;
      color: #999;
    }
  }

  .order-icons {
    display: flex;
    justify-content: space-around;

    &.card {
      flex-wrap: wrap;
      gap: 12px;

      .order-item {
        width: calc(50% - 6px);
        background: #f9f9f9;
        padding: 12px;
        border-radius: 8px;
      }
    }
  }

  .order-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;

    .icon {
      font-size: 24px;
    }

    .text {
      font-size: 12px;
      color: #666;
    }
  }
}

.menu-section {
  background: #fff;
  margin: 12px;
  border-radius: 12px;

  .menu-item {
    display: flex;
    align-items: center;
    padding: 16px;
    border-bottom: 1px solid #f5f5f5;

    &:last-child {
      border-bottom: none;
    }

    .menu-icon {
      font-size: 20px;
      margin-right: 12px;
    }

    .menu-name {
      flex: 1;
      font-size: 14px;
    }

    .menu-arrow {
      color: #ccc;
    }
  }
}

.phone-footer {
  background: #fff;
  border-top: 1px solid #f0f0f0;

  .tab-bar {
    display: flex;
    justify-content: space-around;
    padding: 10px 0;
    font-size: 11px;
  }

  .tab-item {
    color: #999;

    &.active {
      color: #e93323;
    }
  }
}
</style>
