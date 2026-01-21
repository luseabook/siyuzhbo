<template>
  <div class="floating-menu-setting">
    <el-card>
      <template #header>
        <div class="card-header">
          <el-button @click="goBack"><el-icon><ArrowLeft /></el-icon> 返回</el-button>
          <span class="title">悬浮菜单</span>
          <el-button type="primary" @click="handleSave" :loading="saving">保存设置</el-button>
        </div>
      </template>

      <div class="setting-content">
        <!-- 左侧配置 -->
        <div class="config-panel">
          <el-form label-width="100px">
            <!-- 开关 -->
            <el-form-item label="启用悬浮菜单">
              <el-switch v-model="config.enabled" />
            </el-form-item>

            <template v-if="config.enabled">
              <!-- 位置 -->
              <el-form-item label="显示位置">
                <el-radio-group v-model="config.position">
                  <el-radio value="right-bottom">右下角</el-radio>
                  <el-radio value="left-bottom">左下角</el-radio>
                  <el-radio value="right-center">右侧居中</el-radio>
                </el-radio-group>
              </el-form-item>

              <!-- 样式 -->
              <el-form-item label="按钮样式">
                <el-radio-group v-model="config.style">
                  <el-radio value="circle">圆形</el-radio>
                  <el-radio value="square">方形</el-radio>
                </el-radio-group>
              </el-form-item>

              <!-- 主按钮 -->
              <el-divider content-position="left">主按钮设置</el-divider>

              <el-form-item label="按钮图标">
                <div class="icon-selector">
                  <div
                    v-for="icon in iconOptions"
                    :key="icon.value"
                    class="icon-item"
                    :class="{ active: config.mainIcon === icon.value }"
                    @click="config.mainIcon = icon.value"
                  >
                    <span>{{ icon.emoji }}</span>
                  </div>
                </div>
              </el-form-item>

              <el-form-item label="按钮颜色">
                <el-color-picker v-model="config.mainColor" />
              </el-form-item>

              <!-- 菜单项 -->
              <el-divider content-position="left">菜单项设置</el-divider>

              <div class="menu-items">
                <div v-for="(item, index) in config.menuItems" :key="index" class="menu-item-config">
                  <el-form-item label="图标">
                    <el-select v-model="item.icon" placeholder="选择图标">
                      <el-option
                        v-for="icon in menuIconOptions"
                        :key="icon.value"
                        :label="icon.label"
                        :value="icon.value"
                      >
                        <span>{{ icon.emoji }} {{ icon.label }}</span>
                      </el-option>
                    </el-select>
                  </el-form-item>
                  <el-form-item label="名称">
                    <el-input v-model="item.name" placeholder="菜单名称" />
                  </el-form-item>
                  <el-form-item label="链接类型">
                    <el-select v-model="item.linkType" placeholder="选择链接类型">
                      <el-option label="页面" value="page" />
                      <el-option label="客服" value="service" />
                      <el-option label="电话" value="phone" />
                      <el-option label="外部链接" value="url" />
                    </el-select>
                  </el-form-item>
                  <el-form-item label="链接地址" v-if="item.linkType !== 'service'">
                    <el-input v-model="item.linkValue" :placeholder="getLinkPlaceholder(item.linkType)" />
                  </el-form-item>
                  <el-button type="danger" link @click="removeMenuItem(index)">
                    <el-icon><Delete /></el-icon> 删除
                  </el-button>
                </div>
                <el-button type="primary" link @click="addMenuItem" v-if="config.menuItems.length < 5">
                  <el-icon><Plus /></el-icon> 添加菜单项
                </el-button>
              </div>
            </template>
          </el-form>
        </div>

        <!-- 右侧预览 -->
        <div class="preview-panel">
          <div class="phone-frame">
            <div class="phone-header">
              <div class="status-bar">9:41</div>
              <div class="nav-bar">商品详情</div>
            </div>
            <div class="phone-content">
              <div class="content-placeholder">
                <p>页面内容区域</p>
              </div>
              
              <!-- 悬浮按钮预览 -->
              <div
                v-if="config.enabled"
                class="floating-preview"
                :class="[config.position, config.style, { expanded: previewExpanded }]"
              >
                <div class="main-btn" :style="{ background: config.mainColor }" @click="previewExpanded = !previewExpanded">
                  <span>{{ getIconEmoji(config.mainIcon) }}</span>
                </div>
                <transition-group name="menu-fade">
                  <div
                    v-for="(item, index) in config.menuItems"
                    v-show="previewExpanded"
                    :key="index"
                    class="menu-btn"
                    :style="{ transitionDelay: index * 0.05 + 's' }"
                  >
                    <span class="menu-icon">{{ getMenuIconEmoji(item.icon) }}</span>
                    <span class="menu-name">{{ item.name }}</span>
                  </div>
                </transition-group>
              </div>
            </div>
            <div class="phone-footer">
              <div class="action-bar">
                <div class="action-left">
                  <span>🏠</span>
                  <span>💬</span>
                  <span>🛒</span>
                </div>
                <div class="action-right">
                  <button class="btn-cart">加入购物车</button>
                  <button class="btn-buy">立即购买</button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Delete, Plus } from '@element-plus/icons-vue'
import { getFloatingMenuConfig, saveFloatingMenuConfig } from '@/api/diy'

const router = useRouter()
const saving = ref(false)
const previewExpanded = ref(true)

const iconOptions = [
  { value: 'menu', emoji: '☰' },
  { value: 'plus', emoji: '➕' },
  { value: 'service', emoji: '💬' },
  { value: 'more', emoji: '⋯' }
]

const menuIconOptions = [
  { value: 'service', emoji: '💬', label: '客服' },
  { value: 'phone', emoji: '📞', label: '电话' },
  { value: 'cart', emoji: '🛒', label: '购物车' },
  { value: 'home', emoji: '🏠', label: '首页' },
  { value: 'user', emoji: '👤', label: '我的' },
  { value: 'coupon', emoji: '🎫', label: '优惠券' },
  { value: 'share', emoji: '📤', label: '分享' },
  { value: 'collect', emoji: '⭐', label: '收藏' }
]

interface MenuItem {
  icon: string
  name: string
  linkType: 'page' | 'service' | 'phone' | 'url'
  linkValue: string
}

const config = ref({
  enabled: true,
  position: 'right-bottom' as 'right-bottom' | 'left-bottom' | 'right-center',
  style: 'circle' as 'circle' | 'square',
  mainIcon: 'menu',
  mainColor: '#e93323',
  menuItems: [
    { icon: 'service', name: '客服', linkType: 'service', linkValue: '' },
    { icon: 'phone', name: '电话', linkType: 'phone', linkValue: '400-123-4567' },
    { icon: 'home', name: '首页', linkType: 'page', linkValue: '/pages/index/index' }
  ] as MenuItem[]
})

function getIconEmoji(icon: string) {
  return iconOptions.find(i => i.value === icon)?.emoji || '☰'
}

function getMenuIconEmoji(icon: string) {
  return menuIconOptions.find(i => i.value === icon)?.emoji || '📌'
}

function getLinkPlaceholder(type: string) {
  switch (type) {
    case 'page': return '页面路径，如 /pages/index/index'
    case 'phone': return '电话号码'
    case 'url': return 'https://...'
    default: return ''
  }
}

function addMenuItem() {
  config.value.menuItems.push({
    icon: 'home',
    name: '新菜单',
    linkType: 'page',
    linkValue: ''
  })
}

function removeMenuItem(index: number) {
  config.value.menuItems.splice(index, 1)
}

function goBack() {
  router.back()
}

async function loadConfig() {
  try {
    const res = await getFloatingMenuConfig()
    if (res && res.data) {
      config.value = { ...config.value, ...res.data }
    }
  } catch (e) {
    console.log('使用默认悬浮菜单配置')
  }
}

async function handleSave() {
  saving.value = true
  try {
    await saveFloatingMenuConfig(config.value)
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
.floating-menu-setting {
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
  max-width: 500px;
}

.icon-selector {
  display: flex;
  gap: 12px;
}

.icon-item {
  width: 48px;
  height: 48px;
  border: 2px solid #e8e8e8;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  cursor: pointer;
  transition: all 0.2s;

  &:hover {
    border-color: #1890ff;
  }

  &.active {
    border-color: #1890ff;
    background: #e6f7ff;
  }
}

.menu-items {
  .menu-item-config {
    background: #fafafa;
    padding: 16px;
    border-radius: 8px;
    margin-bottom: 16px;
  }
}

.preview-panel {
  flex-shrink: 0;
}

.phone-frame {
  width: 375px;
  height: 700px;
  background: #fff;
  border-radius: 40px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.15);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.phone-header {
  background: linear-gradient(135deg, #e93323 0%, #ff6b35 100%);
  color: #fff;

  .status-bar {
    text-align: center;
    padding: 8px;
    font-size: 12px;
  }

  .nav-bar {
    padding: 12px 16px;
    text-align: center;
    font-size: 16px;
    font-weight: 500;
  }
}

.phone-content {
  flex: 1;
  background: #f5f5f5;
  position: relative;
  overflow: hidden;

  .content-placeholder {
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #999;
  }
}

.floating-preview {
  position: absolute;
  display: flex;
  flex-direction: column-reverse;
  gap: 12px;
  z-index: 100;

  &.right-bottom {
    right: 20px;
    bottom: 20px;
  }

  &.left-bottom {
    left: 20px;
    bottom: 20px;
  }

  &.right-center {
    right: 20px;
    top: 50%;
    transform: translateY(-50%);
  }

  .main-btn {
    width: 50px;
    height: 50px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 24px;
    color: #fff;
    cursor: pointer;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
    transition: transform 0.3s;

    &:hover {
      transform: scale(1.1);
    }
  }

  &.square .main-btn {
    border-radius: 12px;
  }

  .menu-btn {
    display: flex;
    align-items: center;
    gap: 8px;
    background: #fff;
    padding: 10px 16px;
    border-radius: 24px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
    font-size: 14px;
    white-space: nowrap;

    .menu-icon {
      font-size: 18px;
    }
  }

  &.square .menu-btn {
    border-radius: 8px;
  }
}

.menu-fade-enter-active,
.menu-fade-leave-active {
  transition: all 0.3s ease;
}

.menu-fade-enter-from,
.menu-fade-leave-to {
  opacity: 0;
  transform: translateY(20px);
}

.phone-footer {
  background: #fff;
  border-top: 1px solid #f0f0f0;

  .action-bar {
    display: flex;
    align-items: center;
    padding: 10px 16px;
  }

  .action-left {
    display: flex;
    gap: 20px;
    font-size: 20px;
    margin-right: 16px;
  }

  .action-right {
    flex: 1;
    display: flex;
    gap: 0;

    button {
      flex: 1;
      padding: 12px;
      border: none;
      font-size: 14px;
      cursor: pointer;
    }

    .btn-cart {
      background: #ff9500;
      color: #fff;
      border-radius: 20px 0 0 20px;
    }

    .btn-buy {
      background: #e93323;
      color: #fff;
      border-radius: 0 20px 20px 0;
    }
  }
}
</style>
