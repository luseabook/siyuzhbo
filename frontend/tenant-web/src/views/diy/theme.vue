<template>
  <div class="theme-setting">
    <el-card>
      <template #header>
        <div class="card-header">
          <el-button @click="goBack"><el-icon><ArrowLeft /></el-icon> 返回</el-button>
          <span class="title">主题风格</span>
          <el-button type="primary" @click="handleSave" :loading="saving">保存设置</el-button>
        </div>
      </template>

      <div class="theme-content">
        <!-- 左侧配置 -->
        <div class="config-panel">
          <el-form label-width="100px">
            <!-- 主题色选择 -->
            <el-form-item label="主题色">
              <div class="color-presets">
                <div
                  v-for="color in presetColors"
                  :key="color.value"
                  class="color-item"
                  :class="{ active: themeConfig.primaryColor === color.value }"
                  :style="{ background: color.value }"
                  @click="selectColor(color.value)"
                >
                  <el-icon v-if="themeConfig.primaryColor === color.value"><Check /></el-icon>
                </div>
                <el-color-picker v-model="themeConfig.primaryColor" />
              </div>
            </el-form-item>

            <!-- 渐变色 -->
            <el-form-item label="渐变色">
              <el-color-picker v-model="themeConfig.gradientColor" />
              <span class="color-tip">用于按钮、标签等渐变效果</span>
            </el-form-item>

            <!-- 导航栏样式 -->
            <el-divider content-position="left">导航栏设置</el-divider>
            
            <el-form-item label="导航栏背景">
              <el-radio-group v-model="themeConfig.navStyle">
                <el-radio value="solid">纯色</el-radio>
                <el-radio value="gradient">渐变</el-radio>
                <el-radio value="transparent">透明</el-radio>
              </el-radio-group>
            </el-form-item>

            <el-form-item label="导航栏颜色" v-if="themeConfig.navStyle === 'solid'">
              <el-color-picker v-model="themeConfig.navBgColor" />
            </el-form-item>

            <el-form-item label="文字颜色">
              <el-radio-group v-model="themeConfig.navTextColor">
                <el-radio value="white">白色</el-radio>
                <el-radio value="black">黑色</el-radio>
              </el-radio-group>
            </el-form-item>

            <!-- 底部导航 -->
            <el-divider content-position="left">底部导航设置</el-divider>

            <el-form-item label="选中颜色">
              <el-color-picker v-model="themeConfig.tabBarActiveColor" />
            </el-form-item>

            <el-form-item label="未选中颜色">
              <el-color-picker v-model="themeConfig.tabBarInactiveColor" />
            </el-form-item>

            <!-- 页面背景 -->
            <el-divider content-position="left">页面背景</el-divider>

            <el-form-item label="背景颜色">
              <el-color-picker v-model="themeConfig.pageBgColor" />
            </el-form-item>

            <el-form-item label="卡片圆角">
              <el-slider v-model="themeConfig.cardRadius" :min="0" :max="24" :step="2" />
            </el-form-item>

            <!-- 按钮样式 -->
            <el-divider content-position="left">按钮样式</el-divider>

            <el-form-item label="按钮圆角">
              <el-slider v-model="themeConfig.buttonRadius" :min="0" :max="24" :step="2" />
            </el-form-item>

            <el-form-item label="按钮样式">
              <el-radio-group v-model="themeConfig.buttonStyle">
                <el-radio value="solid">实心</el-radio>
                <el-radio value="outline">描边</el-radio>
                <el-radio value="gradient">渐变</el-radio>
              </el-radio-group>
            </el-form-item>
          </el-form>
        </div>

        <!-- 右侧预览 -->
        <div class="preview-panel">
          <div class="phone-frame">
            <div class="phone-header" :style="navStyle">
              <div class="status-bar">
                <span>9:41</span>
                <div class="status-icons">📶 🔋</div>
              </div>
              <div class="nav-bar" :style="{ color: themeConfig.navTextColor === 'white' ? '#fff' : '#333' }">
                <span>首页</span>
              </div>
            </div>
            <div class="phone-content" :style="{ background: themeConfig.pageBgColor }">
              <!-- 搜索框 -->
              <div class="preview-search" :style="{ borderRadius: themeConfig.cardRadius + 'px' }">
                <span>🔍 搜索商品</span>
              </div>
              
              <!-- 轮播图 -->
              <div class="preview-banner" :style="{ borderRadius: themeConfig.cardRadius + 'px' }">
                <div class="banner-placeholder">轮播图</div>
              </div>

              <!-- 菜单 -->
              <div class="preview-menu" :style="{ borderRadius: themeConfig.cardRadius + 'px' }">
                <div class="menu-item" v-for="i in 4" :key="i">
                  <div class="menu-icon" :style="{ background: themeConfig.primaryColor }"></div>
                  <span>菜单{{ i }}</span>
                </div>
              </div>

              <!-- 按钮示例 -->
              <div class="preview-buttons">
                <button class="btn-primary" :style="buttonStyle">主要按钮</button>
                <button class="btn-secondary" :style="secondaryButtonStyle">次要按钮</button>
              </div>

              <!-- 商品卡片 -->
              <div class="preview-products">
                <div class="product-card" v-for="i in 2" :key="i" :style="{ borderRadius: themeConfig.cardRadius + 'px' }">
                  <div class="product-image"></div>
                  <div class="product-info">
                    <div class="product-name">商品名称示例</div>
                    <div class="product-price" :style="{ color: themeConfig.primaryColor }">¥99.00</div>
                  </div>
                </div>
              </div>
            </div>
            <div class="phone-footer">
              <div class="tab-bar">
                <div class="tab-item active" :style="{ color: themeConfig.tabBarActiveColor }">
                  <span class="tab-icon">🏠</span>
                  <span>首页</span>
                </div>
                <div class="tab-item" :style="{ color: themeConfig.tabBarInactiveColor }">
                  <span class="tab-icon">📦</span>
                  <span>分类</span>
                </div>
                <div class="tab-item" :style="{ color: themeConfig.tabBarInactiveColor }">
                  <span class="tab-icon">🛒</span>
                  <span>购物车</span>
                </div>
                <div class="tab-item" :style="{ color: themeConfig.tabBarInactiveColor }">
                  <span class="tab-icon">👤</span>
                  <span>我的</span>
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
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Check } from '@element-plus/icons-vue'
import { getThemeConfig, saveThemeConfig } from '@/api/diy'

const router = useRouter()
const saving = ref(false)

const presetColors = [
  { name: '热情红', value: '#e93323' },
  { name: '活力橙', value: '#ff6b35' },
  { name: '清新蓝', value: '#1890ff' },
  { name: '自然绿', value: '#52c41a' },
  { name: '优雅紫', value: '#722ed1' },
  { name: '时尚粉', value: '#eb2f96' }
]

const themeConfig = ref({
  primaryColor: '#e93323',
  gradientColor: '#ff6b35',
  navStyle: 'gradient' as 'solid' | 'gradient' | 'transparent',
  navBgColor: '#e93323',
  navTextColor: 'white' as 'white' | 'black',
  tabBarActiveColor: '#e93323',
  tabBarInactiveColor: '#999999',
  pageBgColor: '#f5f5f5',
  cardRadius: 12,
  buttonRadius: 20,
  buttonStyle: 'gradient' as 'solid' | 'outline' | 'gradient'
})

const navStyle = computed(() => {
  if (themeConfig.value.navStyle === 'gradient') {
    return {
      background: `linear-gradient(135deg, ${themeConfig.value.primaryColor} 0%, ${themeConfig.value.gradientColor} 100%)`
    }
  } else if (themeConfig.value.navStyle === 'solid') {
    return { background: themeConfig.value.navBgColor }
  }
  return { background: 'transparent' }
})

const buttonStyle = computed(() => {
  const base = { borderRadius: themeConfig.value.buttonRadius + 'px' }
  if (themeConfig.value.buttonStyle === 'gradient') {
    return {
      ...base,
      background: `linear-gradient(135deg, ${themeConfig.value.primaryColor} 0%, ${themeConfig.value.gradientColor} 100%)`,
      color: '#fff',
      border: 'none'
    }
  } else if (themeConfig.value.buttonStyle === 'solid') {
    return {
      ...base,
      background: themeConfig.value.primaryColor,
      color: '#fff',
      border: 'none'
    }
  }
  return {
    ...base,
    background: '#fff',
    color: themeConfig.value.primaryColor,
    border: `1px solid ${themeConfig.value.primaryColor}`
  }
})

const secondaryButtonStyle = computed(() => ({
  borderRadius: themeConfig.value.buttonRadius + 'px',
  background: '#fff',
  color: themeConfig.value.primaryColor,
  border: `1px solid ${themeConfig.value.primaryColor}`
}))

function selectColor(color: string) {
  themeConfig.value.primaryColor = color
}

function goBack() {
  router.back()
}

async function loadConfig() {
  try {
    const res = await getThemeConfig()
    if (res && res.data) {
      themeConfig.value = { ...themeConfig.value, ...res.data }
    }
  } catch (e) {
    console.log('使用默认主题配置')
  }
}

async function handleSave() {
  saving.value = true
  try {
    await saveThemeConfig(themeConfig.value)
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
.theme-setting {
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

.theme-content {
  display: flex;
  gap: 40px;
}

.config-panel {
  flex: 1;
  max-width: 500px;
}

.color-presets {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  align-items: center;
}

.color-item {
  width: 36px;
  height: 36px;
  border-radius: 8px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  transition: transform 0.2s;

  &:hover {
    transform: scale(1.1);
  }

  &.active {
    box-shadow: 0 0 0 2px #fff, 0 0 0 4px currentColor;
  }
}

.color-tip {
  margin-left: 12px;
  font-size: 12px;
  color: #999;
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
  .status-bar {
    display: flex;
    justify-content: space-between;
    padding: 8px 20px;
    font-size: 12px;
    color: #fff;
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
  padding: 12px;
  overflow-y: auto;
}

.preview-search {
  background: #fff;
  padding: 12px 16px;
  margin-bottom: 12px;
  color: #999;
  font-size: 14px;
}

.preview-banner {
  height: 150px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  margin-bottom: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 16px;
}

.preview-menu {
  display: flex;
  justify-content: space-around;
  background: #fff;
  padding: 16px;
  margin-bottom: 12px;

  .menu-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    font-size: 12px;
    color: #333;
  }

  .menu-icon {
    width: 44px;
    height: 44px;
    border-radius: 12px;
  }
}

.preview-buttons {
  display: flex;
  gap: 12px;
  margin-bottom: 12px;

  button {
    flex: 1;
    padding: 10px;
    font-size: 14px;
    cursor: pointer;
  }
}

.preview-products {
  display: flex;
  gap: 12px;

  .product-card {
    flex: 1;
    background: #fff;
    overflow: hidden;
  }

  .product-image {
    height: 120px;
    background: #f0f0f0;
  }

  .product-info {
    padding: 12px;
  }

  .product-name {
    font-size: 13px;
    color: #333;
    margin-bottom: 8px;
  }

  .product-price {
    font-size: 16px;
    font-weight: 600;
  }
}

.phone-footer {
  background: #fff;
  border-top: 1px solid #f0f0f0;

  .tab-bar {
    display: flex;
    justify-content: space-around;
    padding: 8px 0;
  }

  .tab-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    font-size: 10px;
    gap: 4px;

    .tab-icon {
      font-size: 20px;
    }
  }
}
</style>
