<template>
  <el-container class="layout-container">
    <el-aside width="220px" class="aside">
      <div class="logo">
        <span class="logo-text">运营后台</span>
      </div>
      <el-scrollbar class="menu-scrollbar">
        <el-menu
          :default-active="route.path"
          router
          background-color="#ffffff"
          text-color="#555555"
          active-text-color="#111111"
          class="sidebar-menu"
        >
          <el-menu-item index="/dashboard">
            <el-icon><HomeFilled /></el-icon>
            <template #title>首页工作台</template>
          </el-menu-item>
          <el-sub-menu index="product">
            <template #title>
              <el-icon><Goods /></el-icon>
              <span>商品管理</span>
            </template>
            <el-menu-item index="/product/list">商品列表</el-menu-item>
            <el-menu-item index="/product/category">商品分类</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="order">
            <template #title>
              <el-icon><Document /></el-icon>
              <span>订单管理</span>
            </template>
            <el-menu-item index="/order/list">订单列表</el-menu-item>
            <el-menu-item index="/order/aftersale">售后管理</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="complaint">
            <template #title>
              <el-icon><Warning /></el-icon>
              <span>客诉管理</span>
              <el-badge 
                v-if="complaintStore.pendingCount > 0" 
                :value="complaintStore.pendingCount" 
                :max="99"
                class="menu-badge"
              />
            </template>
            <el-menu-item index="/complaint">
              <span>投诉列表</span>
              <el-badge 
                v-if="complaintStore.pendingCount > 0" 
                :value="complaintStore.pendingCount" 
                :max="99"
                class="submenu-badge"
              />
            </el-menu-item>
            <el-menu-item index="/complaint/dashboard">客诉统计</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="live">
            <template #title>
              <el-icon><VideoCamera /></el-icon>
              <span>直播管理</span>
            </template>
            <el-menu-item index="/live/list">直播间列表</el-menu-item>
            <el-menu-item index="/live/robot">机器人库</el-menu-item>
            <el-menu-item index="/live/reward">观看奖励</el-menu-item>
            <el-menu-item index="/live/red-packet">红包管理</el-menu-item>
            <el-menu-item index="/live/coupon">优惠券管理</el-menu-item>
            <el-menu-item index="/live/playback">录播管理</el-menu-item>
            <el-menu-item index="/live/push-logs">推流日志</el-menu-item>
            <el-menu-item index="/live/push-data">流量统计</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="user">
            <template #title>
              <el-icon><User /></el-icon>
              <span>用户管理</span>
            </template>
            <el-menu-item index="/user/member">会员列表</el-menu-item>
            <el-menu-item index="/user/tag">标签管理</el-menu-item>
            <el-menu-item index="/member/points-settings">积分配置</el-menu-item>
            <el-menu-item index="/member/points-detail">积分明细</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="distribution">
            <template #title>
              <el-icon><Share /></el-icon>
              <span>分销管理</span>
            </template>
            <el-menu-item index="/distribution/overview">分销统计</el-menu-item>
            <el-menu-item index="/distribution/config">分销配置</el-menu-item>
            <el-menu-item index="/distribution/promoter">推广员列表</el-menu-item>
            <el-menu-item index="/distribution/spread-customer">推广客户</el-menu-item>
            <el-menu-item index="/distribution/level">推广员等级</el-menu-item>
            <!-- <el-menu-item index="/distribution/commission-policy">分佣政策</el-menu-item> -->
            <el-menu-item index="/distribution/order">推广订单</el-menu-item>
            <el-menu-item index="/distribution/commission">佣金记录</el-menu-item>
            <el-menu-item index="/distribution/withdraw">分销提现</el-menu-item>
            <el-menu-item index="/distribution/rebind-log">换绑日志</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="finance">
            <template #title>
              <el-icon><Wallet /></el-icon>
              <span>财务管理</span>
            </template>
            <el-menu-item index="/finance/capital-flow">资金流水</el-menu-item>
            <el-menu-item index="/finance/commission">佣金管理</el-menu-item>
            <el-menu-item index="/finance/withdraw">提现管理</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="marketing">
            <template #title>
              <el-icon><Present /></el-icon>
              <span>营销中心</span>
            </template>
            <el-menu-item index="/marketing/center">营销总览</el-menu-item>
            <el-menu-item index="/marketing/coupon">优惠券管理</el-menu-item>
            <el-menu-item index="/marketing/promotion">促销活动</el-menu-item>
            <el-menu-item index="/marketing/seckill">秒杀活动</el-menu-item>
            <el-menu-item index="/marketing/combination">拼团活动</el-menu-item>
            <el-menu-item index="/marketing/sign-in">签到有礼</el-menu-item>
            <el-menu-item index="/marketing/points-mall">积分商城</el-menu-item>
            <el-menu-item index="/marketing/task-center">任务中心</el-menu-item>
            <el-menu-item index="/marketing/bargain">砍价活动</el-menu-item>
            <el-menu-item index="/marketing/presale">预售活动</el-menu-item>
            <el-menu-item index="/marketing/lottery">转盘抽奖</el-menu-item>
            <el-menu-item index="/marketing/newcomer">新人专享</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="logistics">
            <template #title>
              <el-icon><Van /></el-icon>
              <span>物流管理</span>
            </template>
            <el-menu-item index="/logistics/express">快递公司</el-menu-item>
            <el-menu-item index="/logistics/freight">运费模板</el-menu-item>
            <el-menu-item index="/logistics/waybill">电子面单</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="store">
            <template #title>
              <el-icon><OfficeBuilding /></el-icon>
              <span>门店管理</span>
            </template>
            <el-menu-item index="/store/list">门店列表</el-menu-item>
            <el-menu-item index="/store/clerks">店员管理</el-menu-item>
            <el-menu-item index="/store/verifications">核销记录</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="statistic">
            <template #title>
              <el-icon><DataLine /></el-icon>
              <span>数据统计</span>
            </template>
            <el-menu-item index="/statistic/product">商品统计</el-menu-item>
            <el-menu-item index="/statistic/transaction">交易统计</el-menu-item>
            <el-menu-item index="/statistic/order">订单统计</el-menu-item>
            <el-menu-item index="/statistic/sales">销售统计</el-menu-item>
            <el-menu-item index="/statistic/user">用户统计</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="diy">
            <template #title>
              <el-icon><Brush /></el-icon>
              <span>店铺装修</span>
            </template>
            <el-sub-menu index="diy-pages">
              <template #title>页面装修</template>
              <el-menu-item index="/diy/templates">首页</el-menu-item>
              <el-menu-item index="/diy/category">商品分类</el-menu-item>
              <el-menu-item index="/diy/user-center">个人中心</el-menu-item>
              <el-menu-item index="/diy/product-detail">商品详情</el-menu-item>
            </el-sub-menu>
            <el-menu-item index="/diy/theme">主题风格</el-menu-item>
            <el-menu-item index="/diy/floating-menu">悬浮菜单</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="settings">
            <template #title>
              <el-icon><Setting /></el-icon>
              <span>系统管理</span>
            </template>
            <el-menu-item index="/settings/shop">店铺设置</el-menu-item>
            <el-menu-item index="/settings/miniprogram">
              <el-icon><Iphone /></el-icon>
              小程序配置
            </el-menu-item>
            <el-menu-item index="/settings/payment">支付配置</el-menu-item>
            <el-menu-item index="/settings/trade">交易设置</el-menu-item>
            <el-menu-item index="/settings/sms">短信通道配置</el-menu-item>
            <el-menu-item index="/settings/feature-switch">功能开关</el-menu-item>
            <el-menu-item index="/settings/operator">操作员管理</el-menu-item>
            <el-menu-item index="/settings/role">角色权限</el-menu-item>
            <el-menu-item index="/settings/form">万能表单</el-menu-item>
            <el-menu-item index="/settings/attachment">素材管理</el-menu-item>
            <el-menu-item index="/settings/operation-log">操作日志</el-menu-item>
          </el-sub-menu>
        </el-menu>
      </el-scrollbar>
    </el-aside>
    <el-container>
      <el-header class="header">
        <div class="header-left">
          <span class="page-title">{{ pageTitle }}</span>
        </div>
        <div class="header-right">
          <!-- 客诉通知图标 -->
          <NotificationIcon ref="notificationIconRef" />
          
          <el-dropdown trigger="click">
            <span class="user-dropdown">
              <el-avatar :size="32" class="user-avatar">
                <el-icon><UserFilled /></el-icon>
              </el-avatar>
              <span class="user-name">{{ userStore.operatorName || '运营人员' }}</span>
              <el-icon class="arrow-icon"><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="showChangePassword">
                  <el-icon><Key /></el-icon>
                  修改密码
                </el-dropdown-item>
                <el-dropdown-item divided @click="logout">
                  <el-icon><SwitchButton /></el-icon>
                  退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      <el-main class="main">
        <router-view />
      </el-main>
    </el-container>

    <!-- 修改密码对话框 -->
    <el-dialog v-model="passwordDialogVisible" title="修改密码" width="400px">
      <el-form ref="passwordFormRef" :model="passwordForm" :rules="passwordRules" label-width="80px">
        <el-form-item label="原密码" prop="oldPassword">
          <el-input v-model="passwordForm.oldPassword" type="password" show-password placeholder="请输入原密码" />
        </el-form-item>
        <el-form-item label="新密码" prop="newPassword">
          <el-input v-model="passwordForm.newPassword" type="password" show-password placeholder="请输入新密码（至少6位）" />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input v-model="passwordForm.confirmPassword" type="password" show-password placeholder="请再次输入新密码" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="passwordDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="passwordLoading" @click="handleChangePassword">确定</el-button>
      </template>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { computed, ref, reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/store/user'
import { authApi } from '@/api/auth'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { SwitchButton, UserFilled, Key, Brush, Present, Warning, Iphone, OfficeBuilding } from '@element-plus/icons-vue'
import { useComplaintStore } from '@/store/complaint'
import { NotificationIcon } from '@/components/complaint'
import { onMounted } from 'vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const complaintStore = useComplaintStore()
const notificationIconRef = ref()

// 初始化时获取投诉统计数据（用于菜单角标）
onMounted(async () => {
  try {
    await complaintStore.fetchStatistics()
    await complaintStore.refreshUnreadCount()
  } catch (error) {
    // 静默失败，不影响页面加载
    console.error('获取投诉统计失败:', error)
  }
})

// 修改密码相关
const passwordDialogVisible = ref(false)
const passwordLoading = ref(false)
const passwordFormRef = ref<FormInstance>()
const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const validateConfirmPassword = (_rule: any, value: string, callback: any) => {
  if (value !== passwordForm.newPassword) {
    callback(new Error('两次输入的密码不一致'))
  } else {
    callback()
  }
}

const passwordRules: FormRules = {
  oldPassword: [
    { required: true, message: '请输入原密码', trigger: 'blur' }
  ],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    { validator: validateConfirmPassword, trigger: 'blur' }
  ]
}

const pageTitle = computed(() => {
  const titles: Record<string, string> = {
    '/dashboard': '首页工作台',
    '/product/list': '商品列表',
    '/product/category': '商品分类',
    '/order/list': '订单列表',
    '/order/aftersale': '售后管理',
    '/live/list': '直播间列表',
    '/live/robot': '机器人库',
    '/live/reward': '观看奖励',
    '/live/red-packet': '红包管理',
    '/live/coupon': '优惠券管理',
    '/live/playback': '录播管理',
    '/live/push-logs': '推流日志',
    '/live/push-data': '流量统计',
    '/user/member': '会员列表',
    '/distribution/overview': '分销统计',
    '/distribution/config': '分销配置',
    '/distribution/promoter': '推广员列表',
    '/distribution/level': '推广员等级',
    '/distribution/order': '推广订单',
    '/distribution/commission': '佣金记录',
    '/distribution/withdraw': '分销提现',
    '/distribution/spread-customer': '推广客户',
    '/distribution/commission-policy': '分佣政策',
    '/distribution/rebind-log': '换绑日志',
    '/finance/capital-flow': '资金流水',
    '/finance/commission': '佣金管理',
    '/finance/withdraw': '提现管理',
    '/logistics/express': '快递公司',
    '/logistics/freight': '运费模板',
    '/marketing/coupon': '优惠券管理',
    '/marketing/promotion': '促销活动',
    '/marketing/seckill': '秒杀活动',
    '/marketing/combination': '拼团活动',
    '/statistic/product': '商品统计',
    '/statistic/transaction': '交易统计',
    '/statistic/order': '订单统计',
    '/statistic/sales': '销售统计',
    '/statistic/user': '用户统计',
    '/settings/shop': '店铺设置',
    '/settings/miniprogram': '小程序配置',
    '/settings/payment': '支付配置',
    '/settings/feature-switch': '功能开关',
    '/settings/operator': '操作员管理',
    '/settings/role': '角色权限',
    '/diy': '店铺装修',
    '/diy/templates': '首页装修',
    '/diy/theme': '主题风格',
    '/diy/category': '商品分类装修',
    '/diy/user-center': '个人中心装修',
    '/diy/product-detail': '商品详情装修',
    '/diy/floating-menu': '悬浮菜单',
    '/complaint': '投诉列表',
    '/complaint/dashboard': '客诉统计',
    '/member/points-settings': '积分配置',
    '/member/points-detail': '积分明细',
    '/settings/trade': '交易设置',
    '/settings/sms': '短信通道配置',
    '/marketing/center': '营销中心',
    '/marketing/sign-in': '签到有礼',
    '/marketing/points-mall': '积分商城',
    '/marketing/task-center': '任务中心',
    '/store/list': '门店管理',
    '/store/clerks': '店员管理',
    '/store/verifications': '核销记录',
    '/marketing/bargain': '砍价活动',
    '/marketing/presale': '预售活动',
    '/marketing/lottery': '转盘抽奖',
    '/logistics/waybill': '电子面单',
    '/settings/form': '万能表单',
    '/settings/attachment': '素材管理',
    '/settings/operation-log': '操作日志',
    '/marketing/newcomer': '新人专享'
  }
  return titles[route.path] || ''
})

function showChangePassword() {
  passwordForm.oldPassword = ''
  passwordForm.newPassword = ''
  passwordForm.confirmPassword = ''
  passwordDialogVisible.value = true
}

async function handleChangePassword() {
  if (!passwordFormRef.value) return
  
  await passwordFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    passwordLoading.value = true
    try {
      await authApi.changePassword({
        old_password: passwordForm.oldPassword,
        new_password: passwordForm.newPassword
      })
      ElMessage.success('密码修改成功，请重新登录')
      passwordDialogVisible.value = false
      // 修改密码后退出登录
      userStore.logout()
      router.push('/login')
    } catch (error: any) {
      ElMessage.error(error.message || '密码修改失败')
    } finally {
      passwordLoading.value = false
    }
  })
}

function logout() {
  userStore.logout()
  router.push('/login')
}
</script>

<style lang="scss" scoped>
.layout-container {
  height: 100vh;
  display: flex;

  .aside {
    background-color: #ffffff;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    border-right: 1px solid var(--el-border-color);
    box-shadow: none;
    z-index: 10;
  }

  .logo {
    height: 60px;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: #ffffff;
    border-bottom: 1px solid var(--el-border-color-light);
    flex-shrink: 0;

    .logo-text {
      color: #111111;
      font-size: 16px;
      font-weight: 700;
      letter-spacing: 2px;
      position: relative;
      display: inline-block;

      &::after {
        content: '';
        position: absolute;
        bottom: -4px;
        left: 0;
        width: 100%;
        height: 2px;
        background-color: var(--accent-color);
        transform: scaleX(0.3);
        transform-origin: left;
        transition: transform 0.4s cubic-bezier(0.16, 1, 0.3, 1);
      }

      &:hover::after {
        transform: scaleX(1);
      }
    }
  }

  .menu-scrollbar {
    flex: 1;
    overflow: hidden;

    :deep(.el-scrollbar__wrap) {
      overflow-x: hidden;
    }
  }

  .sidebar-menu {
    border-right: none;
    padding: 12px 0;

    // Capsule Style Menu Item
    .el-menu-item,
    :deep(.el-sub-menu__title) {
      height: 46px;
      line-height: 46px;
      margin: 4px 12px;
      border-radius: 8px;
      color: var(--el-text-color-regular);
      font-weight: 500;
      transition: all 0.35s cubic-bezier(0.16, 1, 0.3, 1) !important;

      .el-icon {
        font-size: 17px;
        margin-right: 10px;
        color: var(--el-text-color-secondary);
        transition: color 0.35s cubic-bezier(0.16, 1, 0.3, 1);
        vertical-align: middle;
      }

      &:hover {
        background-color: var(--el-border-color-lighter) !important;
        color: #111111 !important;
        transform: translateX(2px);

        .el-icon {
          color: #111111;
        }
      }
    }

    .el-menu-item {
      &.is-active {
        background-color: var(--accent-color-light) !important;
        color: var(--accent-color) !important;
        font-weight: 600;

        .el-icon {
          color: var(--accent-color);
        }

        &::before {
          content: '';
          position: absolute;
          left: 0;
          top: 13px;
          height: 20px;
          width: 3px;
          border-radius: 0 4px 4px 0;
          background-color: var(--accent-color);
        }
      }
    }

    :deep(.el-sub-menu) {
      .el-menu {
        background-color: #ffffff !important;
        padding: 2px 0;
      }

      .el-menu-item {
        margin: 2px 12px 2px 24px;
        padding-left: 20px !important;
        height: 40px;
        line-height: 40px;
        font-size: 13px;
        color: var(--el-text-color-secondary);

        &.is-active {
          background-color: var(--accent-color-light) !important;
          color: var(--accent-color) !important;
          font-weight: 600;
        }
      }
    }

    // Badge styling
    .menu-badge {
      margin-left: 8px;
      
      :deep(.el-badge__content) {
        background-color: #111111;
        color: #ffffff;
        border: none;
        font-size: 9px;
        height: 15px;
        line-height: 15px;
        padding: 0 4px;
      }
    }

    .submenu-badge {
      margin-left: auto;
      
      :deep(.el-badge__content) {
        background-color: #f56c6c;
        border: none;
        font-size: 10px;
        height: 16px;
        line-height: 16px;
        padding: 0 5px;
      }
    }
  }

  .header {
    background-color: #fff;
    border-bottom: 1px solid #e6e6e6;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 20px;
    box-shadow: 0 1px 4px rgba(0, 21, 41, 0.08);

    .header-left {
      .page-title {
        font-size: 16px;
        font-weight: 500;
        color: #303133;
      }
    }

    .header-right {
      display: flex;
      align-items: center;

      .user-dropdown {
        display: flex;
        align-items: center;
        cursor: pointer;
        padding: 8px 12px;
        border-radius: 4px;
        transition: background-color 0.3s;

        &:hover {
          background-color: #f5f7fa;
        }

        .user-avatar {
          background-color: #409eff;
          margin-right: 8px;
        }

        .user-name {
          color: #606266;
          font-size: 14px;
          margin-right: 4px;
        }

        .arrow-icon {
          color: #909399;
          font-size: 12px;
        }
      }
    }
  }

  .main {
    background-color: #f0f2f5;
    padding: 20px;
    overflow-y: auto;
  }
}
</style>
