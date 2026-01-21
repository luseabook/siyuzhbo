<template>
  <div class="category-setting">
    <el-card>
      <template #header>
        <div class="card-header">
          <el-button @click="goBack"><el-icon><ArrowLeft /></el-icon> 返回</el-button>
          <span class="title">商品分类装修</span>
          <el-button type="primary" @click="handleSave" :loading="saving">保存设置</el-button>
        </div>
      </template>

      <div class="setting-content">
        <!-- 左侧配置 -->
        <div class="config-panel">
          <el-form label-width="100px">
            <!-- 分类样式 -->
            <el-form-item label="分类样式">
              <el-radio-group v-model="config.style" @change="onStyleChange">
                <el-radio-button value="left-right">左右布局</el-radio-button>
                <el-radio-button value="top-bottom">上下布局</el-radio-button>
                <el-radio-button value="grid">宫格布局</el-radio-button>
              </el-radio-group>
            </el-form-item>

            <!-- 左右布局配置 -->
            <template v-if="config.style === 'left-right'">
              <el-form-item label="左侧宽度">
                <el-slider v-model="config.leftWidth" :min="80" :max="150" :step="10" />
              </el-form-item>
              <el-form-item label="左侧背景">
                <el-color-picker v-model="config.leftBgColor" />
              </el-form-item>
              <el-form-item label="选中样式">
                <el-radio-group v-model="config.activeStyle">
                  <el-radio value="line">左侧线条</el-radio>
                  <el-radio value="bg">背景高亮</el-radio>
                  <el-radio value="bold">文字加粗</el-radio>
                </el-radio-group>
              </el-form-item>
            </template>

            <!-- 上下布局配置 -->
            <template v-if="config.style === 'top-bottom'">
              <el-form-item label="一级分类">
                <el-radio-group v-model="config.topStyle">
                  <el-radio value="scroll">横向滚动</el-radio>
                  <el-radio value="fixed">固定显示</el-radio>
                </el-radio-group>
              </el-form-item>
              <el-form-item label="分类数量" v-if="config.topStyle === 'fixed'">
                <el-slider v-model="config.topCount" :min="3" :max="6" :step="1" />
              </el-form-item>
            </template>

            <!-- 宫格布局配置 -->
            <template v-if="config.style === 'grid'">
              <el-form-item label="每行数量">
                <el-radio-group v-model="config.gridColumns">
                  <el-radio :value="3">3列</el-radio>
                  <el-radio :value="4">4列</el-radio>
                  <el-radio :value="5">5列</el-radio>
                </el-radio-group>
              </el-form-item>
            </template>

            <el-divider content-position="left">分类图标</el-divider>

            <el-form-item label="显示图标">
              <el-switch v-model="config.showIcon" />
            </el-form-item>

            <el-form-item label="图标形状" v-if="config.showIcon">
              <el-radio-group v-model="config.iconShape">
                <el-radio value="circle">圆形</el-radio>
                <el-radio value="square">方形</el-radio>
                <el-radio value="rounded">圆角</el-radio>
              </el-radio-group>
            </el-form-item>

            <el-form-item label="图标大小" v-if="config.showIcon">
              <el-slider v-model="config.iconSize" :min="40" :max="80" :step="4" />
            </el-form-item>

            <el-divider content-position="left">商品列表</el-divider>

            <el-form-item label="商品布局">
              <el-radio-group v-model="config.productLayout">
                <el-radio value="two">两列</el-radio>
                <el-radio value="three">三列</el-radio>
                <el-radio value="list">列表</el-radio>
              </el-radio-group>
            </el-form-item>

            <el-form-item label="显示销量">
              <el-switch v-model="config.showSales" />
            </el-form-item>

            <el-form-item label="显示购物车">
              <el-switch v-model="config.showCart" />
            </el-form-item>
          </el-form>
        </div>

        <!-- 右侧预览 -->
        <div class="preview-panel">
          <div class="phone-frame">
            <div class="phone-header">
              <div class="status-bar">9:41</div>
              <div class="nav-bar">
                <div class="search-bar">🔍 搜索商品</div>
              </div>
            </div>
            <div class="phone-content">
              <!-- 左右布局 -->
              <template v-if="config.style === 'left-right'">
                <div class="category-left-right">
                  <div class="left-menu" :style="{ width: config.leftWidth + 'px', background: config.leftBgColor }">
                    <div
                      v-for="(cat, index) in mockCategories"
                      :key="cat.id"
                      class="menu-item"
                      :class="{ active: index === 0, [config.activeStyle]: index === 0 }"
                    >
                      {{ cat.name }}
                    </div>
                  </div>
                  <div class="right-content">
                    <div class="sub-categories" v-if="config.showIcon">
                      <div
                        v-for="sub in mockSubCategories"
                        :key="sub.id"
                        class="sub-item"
                      >
                        <div
                          class="sub-icon"
                          :class="config.iconShape"
                          :style="{ width: config.iconSize + 'px', height: config.iconSize + 'px' }"
                        ></div>
                        <span>{{ sub.name }}</span>
                      </div>
                    </div>
                    <div class="product-list" :class="config.productLayout">
                      <div v-for="i in 4" :key="i" class="product-item">
                        <div class="product-image"></div>
                        <div class="product-info">
                          <div class="name">商品名称</div>
                          <div class="price">¥99.00</div>
                          <div class="sales" v-if="config.showSales">已售 128</div>
                        </div>
                        <div class="cart-btn" v-if="config.showCart">🛒</div>
                      </div>
                    </div>
                  </div>
                </div>
              </template>

              <!-- 上下布局 -->
              <template v-if="config.style === 'top-bottom'">
                <div class="category-top-bottom">
                  <div class="top-tabs" :class="config.topStyle">
                    <div
                      v-for="(cat, index) in mockCategories.slice(0, config.topStyle === 'fixed' ? config.topCount : 10)"
                      :key="cat.id"
                      class="tab-item"
                      :class="{ active: index === 0 }"
                    >
                      {{ cat.name }}
                    </div>
                  </div>
                  <div class="bottom-content">
                    <div class="sub-grid" v-if="config.showIcon">
                      <div v-for="sub in mockSubCategories" :key="sub.id" class="sub-item">
                        <div
                          class="sub-icon"
                          :class="config.iconShape"
                          :style="{ width: config.iconSize + 'px', height: config.iconSize + 'px' }"
                        ></div>
                        <span>{{ sub.name }}</span>
                      </div>
                    </div>
                  </div>
                </div>
              </template>

              <!-- 宫格布局 -->
              <template v-if="config.style === 'grid'">
                <div class="category-grid" :style="{ gridTemplateColumns: `repeat(${config.gridColumns}, 1fr)` }">
                  <div v-for="cat in mockCategories" :key="cat.id" class="grid-item">
                    <div
                      class="grid-icon"
                      :class="config.iconShape"
                      :style="{ width: config.iconSize + 'px', height: config.iconSize + 'px' }"
                    ></div>
                    <span>{{ cat.name }}</span>
                  </div>
                </div>
              </template>
            </div>
            <div class="phone-footer">
              <div class="tab-bar">
                <div class="tab-item">🏠 首页</div>
                <div class="tab-item active">📦 分类</div>
                <div class="tab-item">🛒 购物车</div>
                <div class="tab-item">👤 我的</div>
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
import { ArrowLeft } from '@element-plus/icons-vue'
import { getCategoryConfig, saveCategoryConfig } from '@/api/diy'

const router = useRouter()
const saving = ref(false)

const mockCategories = [
  { id: 1, name: '女装' },
  { id: 2, name: '男装' },
  { id: 3, name: '鞋靴' },
  { id: 4, name: '箱包' },
  { id: 5, name: '美妆' },
  { id: 6, name: '食品' },
  { id: 7, name: '家电' },
  { id: 8, name: '数码' }
]

const mockSubCategories = [
  { id: 1, name: '连衣裙' },
  { id: 2, name: 'T恤' },
  { id: 3, name: '衬衫' },
  { id: 4, name: '外套' },
  { id: 5, name: '裤子' },
  { id: 6, name: '半身裙' }
]

const config = ref({
  style: 'left-right' as 'left-right' | 'top-bottom' | 'grid',
  leftWidth: 100,
  leftBgColor: '#f5f5f5',
  activeStyle: 'line' as 'line' | 'bg' | 'bold',
  topStyle: 'scroll' as 'scroll' | 'fixed',
  topCount: 5,
  gridColumns: 4,
  showIcon: true,
  iconShape: 'circle' as 'circle' | 'square' | 'rounded',
  iconSize: 56,
  productLayout: 'two' as 'two' | 'three' | 'list',
  showSales: true,
  showCart: true
})

function onStyleChange() {
  // 切换样式时的处理
}

function goBack() {
  router.back()
}

async function loadConfig() {
  try {
    const res = await getCategoryConfig()
    if (res && res.data) {
      config.value = { ...config.value, ...res.data }
    }
  } catch (e) {
    console.log('使用默认分类配置')
  }
}

async function handleSave() {
  saving.value = true
  try {
    await saveCategoryConfig(config.value)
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
.category-setting {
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
  background: #fff;

  .status-bar {
    text-align: center;
    padding: 8px;
    font-size: 12px;
  }

  .nav-bar {
    padding: 8px 16px;
  }

  .search-bar {
    background: #f5f5f5;
    padding: 10px 16px;
    border-radius: 20px;
    font-size: 14px;
    color: #999;
  }
}

.phone-content {
  flex: 1;
  overflow: hidden;
}

/* 左右布局 */
.category-left-right {
  display: flex;
  height: 100%;

  .left-menu {
    overflow-y: auto;

    .menu-item {
      padding: 16px 12px;
      font-size: 14px;
      text-align: center;
      position: relative;

      &.active {
        background: #fff;
        color: #e93323;
      }

      &.line::before {
        content: '';
        position: absolute;
        left: 0;
        top: 50%;
        transform: translateY(-50%);
        width: 3px;
        height: 20px;
        background: #e93323;
        border-radius: 0 2px 2px 0;
      }

      &.bg {
        background: #fff;
      }

      &.bold {
        font-weight: 600;
      }
    }
  }

  .right-content {
    flex: 1;
    background: #fff;
    padding: 12px;
    overflow-y: auto;
  }

  .sub-categories {
    display: flex;
    flex-wrap: wrap;
    gap: 16px;
    margin-bottom: 16px;
  }

  .sub-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    font-size: 12px;
  }

  .sub-icon {
    background: #f0f0f0;

    &.circle {
      border-radius: 50%;
    }

    &.square {
      border-radius: 0;
    }

    &.rounded {
      border-radius: 12px;
    }
  }

  .product-list {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;

    &.two .product-item {
      width: calc(50% - 6px);
    }

    &.three .product-item {
      width: calc(33.33% - 8px);
    }

    &.list .product-item {
      width: 100%;
      flex-direction: row;

      .product-image {
        width: 80px;
        height: 80px;
      }
    }
  }

  .product-item {
    background: #fff;
    border-radius: 8px;
    overflow: hidden;
    position: relative;

    .product-image {
      width: 100%;
      height: 100px;
      background: #f5f5f5;
    }

    .product-info {
      padding: 8px;
    }

    .name {
      font-size: 12px;
      margin-bottom: 4px;
    }

    .price {
      color: #e93323;
      font-size: 14px;
      font-weight: 600;
    }

    .sales {
      font-size: 10px;
      color: #999;
    }

    .cart-btn {
      position: absolute;
      right: 8px;
      bottom: 8px;
      font-size: 16px;
    }
  }
}

/* 上下布局 */
.category-top-bottom {
  height: 100%;
  display: flex;
  flex-direction: column;

  .top-tabs {
    display: flex;
    background: #fff;
    padding: 12px;
    gap: 16px;

    &.scroll {
      overflow-x: auto;
      white-space: nowrap;
    }

    &.fixed {
      justify-content: space-around;
    }

    .tab-item {
      padding: 8px 16px;
      font-size: 14px;
      border-radius: 16px;

      &.active {
        background: #e93323;
        color: #fff;
      }
    }
  }

  .bottom-content {
    flex: 1;
    background: #f5f5f5;
    padding: 12px;
  }

  .sub-grid {
    display: flex;
    flex-wrap: wrap;
    gap: 16px;
    background: #fff;
    padding: 16px;
    border-radius: 12px;
  }

  .sub-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    font-size: 12px;
  }

  .sub-icon {
    background: #f0f0f0;

    &.circle { border-radius: 50%; }
    &.square { border-radius: 0; }
    &.rounded { border-radius: 12px; }
  }
}

/* 宫格布局 */
.category-grid {
  display: grid;
  gap: 16px;
  padding: 16px;
  background: #fff;

  .grid-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    font-size: 12px;
  }

  .grid-icon {
    background: #f0f0f0;

    &.circle { border-radius: 50%; }
    &.square { border-radius: 0; }
    &.rounded { border-radius: 12px; }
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
