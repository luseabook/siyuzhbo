<template>
  <div class="product-detail-setting">
    <el-card>
      <template #header>
        <div class="card-header">
          <el-button @click="goBack"><el-icon><ArrowLeft /></el-icon> 返回</el-button>
          <span class="title">商品详情装修</span>
          <el-button type="primary" @click="handleSave" :loading="saving">保存设置</el-button>
        </div>
      </template>

      <div class="setting-content">
        <!-- 左侧配置 -->
        <div class="config-panel">
          <el-tabs v-model="activeTab">
            <el-tab-pane label="基础设置" name="basic">
              <el-form label-width="120px">
                <el-form-item label="轮播图样式">
                  <el-radio-group v-model="config.bannerStyle">
                    <el-radio value="normal">普通</el-radio>
                    <el-radio value="fullscreen">全屏</el-radio>
                  </el-radio-group>
                </el-form-item>

                <el-form-item label="轮播图高度">
                  <el-slider v-model="config.bannerHeight" :min="200" :max="400" :step="20" />
                </el-form-item>

                <el-form-item label="指示器样式">
                  <el-radio-group v-model="config.indicatorStyle">
                    <el-radio value="dot">圆点</el-radio>
                    <el-radio value="number">数字</el-radio>
                    <el-radio value="none">不显示</el-radio>
                  </el-radio-group>
                </el-form-item>

                <el-form-item label="价格样式">
                  <el-radio-group v-model="config.priceStyle">
                    <el-radio value="normal">普通</el-radio>
                    <el-radio value="highlight">高亮背景</el-radio>
                    <el-radio value="gradient">渐变背景</el-radio>
                  </el-radio-group>
                </el-form-item>

                <el-form-item label="显示原价">
                  <el-switch v-model="config.showOriginalPrice" />
                </el-form-item>

                <el-form-item label="显示销量">
                  <el-switch v-model="config.showSales" />
                </el-form-item>

                <el-form-item label="显示库存">
                  <el-switch v-model="config.showStock" />
                </el-form-item>
              </el-form>
            </el-tab-pane>

            <el-tab-pane label="营销信息" name="marketing">
              <el-form label-width="120px">
                <el-form-item label="显示优惠券">
                  <el-switch v-model="config.showCoupon" />
                </el-form-item>

                <el-form-item label="显示满减">
                  <el-switch v-model="config.showPromotion" />
                </el-form-item>

                <el-form-item label="显示会员价">
                  <el-switch v-model="config.showVipPrice" />
                </el-form-item>

                <el-form-item label="显示积分">
                  <el-switch v-model="config.showPoints" />
                </el-form-item>

                <el-form-item label="显示分享赚">
                  <el-switch v-model="config.showShareEarn" />
                </el-form-item>
              </el-form>
            </el-tab-pane>

            <el-tab-pane label="服务保障" name="service">
              <el-form label-width="120px">
                <el-form-item label="显示服务标签">
                  <el-switch v-model="config.showServiceTags" />
                </el-form-item>

                <el-form-item label="服务标签" v-if="config.showServiceTags">
                  <el-checkbox-group v-model="config.serviceTags">
                    <el-checkbox value="genuine">正品保证</el-checkbox>
                    <el-checkbox value="return7">7天退换</el-checkbox>
                    <el-checkbox value="fast">极速发货</el-checkbox>
                    <el-checkbox value="free">运费险</el-checkbox>
                  </el-checkbox-group>
                </el-form-item>

                <el-form-item label="显示店铺信息">
                  <el-switch v-model="config.showShopInfo" />
                </el-form-item>
              </el-form>
            </el-tab-pane>

            <el-tab-pane label="底部操作栏" name="footer">
              <el-form label-width="120px">
                <el-form-item label="显示客服">
                  <el-switch v-model="config.footer.showService" />
                </el-form-item>

                <el-form-item label="显示收藏">
                  <el-switch v-model="config.footer.showCollect" />
                </el-form-item>

                <el-form-item label="显示购物车">
                  <el-switch v-model="config.footer.showCart" />
                </el-form-item>

                <el-form-item label="按钮样式">
                  <el-radio-group v-model="config.footer.buttonStyle">
                    <el-radio value="round">圆角</el-radio>
                    <el-radio value="square">直角</el-radio>
                  </el-radio-group>
                </el-form-item>

                <el-form-item label="加购按钮色">
                  <el-color-picker v-model="config.footer.cartColor" />
                </el-form-item>

                <el-form-item label="购买按钮色">
                  <el-color-picker v-model="config.footer.buyColor" />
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
              <div class="nav-bar">
                <span class="back">‹</span>
                <span>商品详情</span>
                <span class="share">📤</span>
              </div>
            </div>
            <div class="phone-content">
              <!-- 轮播图 -->
              <div
                class="product-banner"
                :class="config.bannerStyle"
                :style="{ height: config.bannerHeight + 'px' }"
              >
                <div class="banner-placeholder">商品图片</div>
                <div class="indicator" :class="config.indicatorStyle" v-if="config.indicatorStyle !== 'none'">
                  <template v-if="config.indicatorStyle === 'dot'">
                    <span class="dot active"></span>
                    <span class="dot"></span>
                    <span class="dot"></span>
                  </template>
                  <template v-else>1/3</template>
                </div>
              </div>

              <!-- 价格区域 -->
              <div class="price-section" :class="config.priceStyle">
                <div class="price-row">
                  <span class="current-price">¥<em>99</em>.00</span>
                  <span class="original-price" v-if="config.showOriginalPrice">¥199.00</span>
                  <span class="vip-price" v-if="config.showVipPrice">会员价 ¥89</span>
                </div>
                <div class="info-row">
                  <span v-if="config.showSales">已售 1280</span>
                  <span v-if="config.showStock">库存 999</span>
                  <span v-if="config.showPoints">购买送 99 积分</span>
                </div>
              </div>

              <!-- 营销信息 -->
              <div class="marketing-section" v-if="config.showCoupon || config.showPromotion || config.showShareEarn">
                <div class="marketing-item" v-if="config.showCoupon">
                  <span class="label">优惠券</span>
                  <span class="value">满100减10 满200减30</span>
                  <span class="arrow">›</span>
                </div>
                <div class="marketing-item" v-if="config.showPromotion">
                  <span class="label">满减</span>
                  <span class="value">满2件打8折</span>
                  <span class="arrow">›</span>
                </div>
                <div class="marketing-item" v-if="config.showShareEarn">
                  <span class="label">分享赚</span>
                  <span class="value">分享可赚 ¥9.9</span>
                  <span class="arrow">›</span>
                </div>
              </div>

              <!-- 商品标题 -->
              <div class="product-title-section">
                <h3 class="title">这是一个商品标题示例，最多显示两行文字</h3>
                <p class="subtitle">商品副标题或简介</p>
              </div>

              <!-- 服务标签 -->
              <div class="service-section" v-if="config.showServiceTags">
                <div class="service-tags">
                  <span v-if="config.serviceTags.includes('genuine')">✓ 正品保证</span>
                  <span v-if="config.serviceTags.includes('return7')">✓ 7天退换</span>
                  <span v-if="config.serviceTags.includes('fast')">✓ 极速发货</span>
                  <span v-if="config.serviceTags.includes('free')">✓ 运费险</span>
                </div>
              </div>

              <!-- 规格选择 -->
              <div class="spec-section">
                <div class="spec-item">
                  <span class="label">规格</span>
                  <span class="value">请选择规格</span>
                  <span class="arrow">›</span>
                </div>
              </div>

              <!-- 店铺信息 -->
              <div class="shop-section" v-if="config.showShopInfo">
                <div class="shop-info">
                  <div class="shop-logo"></div>
                  <div class="shop-detail">
                    <div class="shop-name">店铺名称</div>
                    <div class="shop-desc">商品 128 | 关注 2.5万</div>
                  </div>
                  <button class="enter-btn">进店</button>
                </div>
              </div>
            </div>

            <!-- 底部操作栏 -->
            <div class="phone-footer">
              <div class="action-bar">
                <div class="action-left">
                  <div class="action-item" v-if="config.footer.showService">
                    <span>💬</span>
                    <span>客服</span>
                  </div>
                  <div class="action-item" v-if="config.footer.showCollect">
                    <span>⭐</span>
                    <span>收藏</span>
                  </div>
                  <div class="action-item" v-if="config.footer.showCart">
                    <span>🛒</span>
                    <span>购物车</span>
                  </div>
                </div>
                <div class="action-right">
                  <button
                    class="btn-cart"
                    :class="config.footer.buttonStyle"
                    :style="{ background: config.footer.cartColor }"
                  >加入购物车</button>
                  <button
                    class="btn-buy"
                    :class="config.footer.buttonStyle"
                    :style="{ background: config.footer.buyColor }"
                  >立即购买</button>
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
import { ArrowLeft } from '@element-plus/icons-vue'
import { getProductDetailConfig, saveProductDetailConfig } from '@/api/diy'

const router = useRouter()
const saving = ref(false)
const activeTab = ref('basic')

const config = ref({
  bannerStyle: 'normal' as 'normal' | 'fullscreen',
  bannerHeight: 300,
  indicatorStyle: 'dot' as 'dot' | 'number' | 'none',
  priceStyle: 'normal' as 'normal' | 'highlight' | 'gradient',
  showOriginalPrice: true,
  showSales: true,
  showStock: true,
  showCoupon: true,
  showPromotion: true,
  showVipPrice: true,
  showPoints: true,
  showShareEarn: false,
  showServiceTags: true,
  serviceTags: ['genuine', 'return7', 'fast'],
  showShopInfo: true,
  footer: {
    showService: true,
    showCollect: true,
    showCart: true,
    buttonStyle: 'round' as 'round' | 'square',
    cartColor: '#ff9500',
    buyColor: '#e93323'
  }
})

function goBack() {
  router.back()
}

async function loadConfig() {
  try {
    const res = await getProductDetailConfig()
    if (res && res.data) {
      config.value = { ...config.value, ...res.data }
    }
  } catch (e) {
    console.log('使用默认商品详情配置')
  }
}

async function handleSave() {
  saving.value = true
  try {
    await saveProductDetailConfig(config.value)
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
.product-detail-setting {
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
  height: 750px;
  background: #f5f5f5;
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
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 16px;
    font-size: 16px;

    .back {
      font-size: 24px;
    }
  }
}

.phone-content {
  flex: 1;
  overflow-y: auto;
}

.product-banner {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;

  &.fullscreen {
    margin: -60px -16px 0;
  }

  .indicator {
    position: absolute;
    bottom: 12px;
    left: 50%;
    transform: translateX(-50%);

    &.dot {
      display: flex;
      gap: 6px;

      .dot {
        width: 6px;
        height: 6px;
        border-radius: 50%;
        background: rgba(255, 255, 255, 0.5);

        &.active {
          background: #fff;
          width: 16px;
          border-radius: 3px;
        }
      }
    }

    &.number {
      background: rgba(0, 0, 0, 0.3);
      padding: 4px 10px;
      border-radius: 10px;
      font-size: 12px;
    }
  }
}

.price-section {
  background: #fff;
  padding: 16px;

  &.highlight {
    background: #fff5f5;
  }

  &.gradient {
    background: linear-gradient(135deg, #e93323 0%, #ff6b35 100%);
    color: #fff;

    .current-price, .original-price {
      color: #fff;
    }

    .original-price {
      opacity: 0.7;
    }
  }

  .price-row {
    display: flex;
    align-items: baseline;
    gap: 12px;
  }

  .current-price {
    color: #e93323;
    font-size: 16px;

    em {
      font-size: 28px;
      font-style: normal;
      font-weight: 600;
    }
  }

  .original-price {
    color: #999;
    text-decoration: line-through;
    font-size: 14px;
  }

  .vip-price {
    background: #fef0ef;
    color: #e93323;
    padding: 2px 8px;
    border-radius: 4px;
    font-size: 12px;
  }

  .info-row {
    margin-top: 8px;
    font-size: 12px;
    color: #999;
    display: flex;
    gap: 16px;
  }
}

.marketing-section {
  background: #fff;
  margin-top: 12px;

  .marketing-item {
    display: flex;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid #f5f5f5;

    &:last-child {
      border-bottom: none;
    }

    .label {
      background: #e93323;
      color: #fff;
      padding: 2px 6px;
      border-radius: 4px;
      font-size: 12px;
      margin-right: 12px;
    }

    .value {
      flex: 1;
      font-size: 13px;
      color: #666;
    }

    .arrow {
      color: #ccc;
    }
  }
}

.product-title-section {
  background: #fff;
  padding: 16px;
  margin-top: 12px;

  .title {
    font-size: 16px;
    font-weight: 500;
    line-height: 1.5;
    margin: 0 0 8px;
  }

  .subtitle {
    font-size: 13px;
    color: #999;
    margin: 0;
  }
}

.service-section {
  background: #fff;
  padding: 12px 16px;

  .service-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
    font-size: 12px;
    color: #666;
  }
}

.spec-section {
  background: #fff;
  margin-top: 12px;

  .spec-item {
    display: flex;
    align-items: center;
    padding: 16px;

    .label {
      color: #999;
      margin-right: 16px;
    }

    .value {
      flex: 1;
      color: #333;
    }

    .arrow {
      color: #ccc;
    }
  }
}

.shop-section {
  background: #fff;
  margin-top: 12px;
  padding: 16px;

  .shop-info {
    display: flex;
    align-items: center;
  }

  .shop-logo {
    width: 50px;
    height: 50px;
    border-radius: 50%;
    background: #f0f0f0;
    margin-right: 12px;
  }

  .shop-detail {
    flex: 1;

    .shop-name {
      font-size: 14px;
      font-weight: 500;
    }

    .shop-desc {
      font-size: 12px;
      color: #999;
      margin-top: 4px;
    }
  }

  .enter-btn {
    padding: 6px 16px;
    border: 1px solid #e93323;
    background: #fff;
    color: #e93323;
    border-radius: 16px;
    font-size: 12px;
    cursor: pointer;
  }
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
    margin-right: 16px;

    .action-item {
      display: flex;
      flex-direction: column;
      align-items: center;
      font-size: 10px;
      color: #666;

      span:first-child {
        font-size: 18px;
        margin-bottom: 2px;
      }
    }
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
      color: #fff;
      cursor: pointer;

      &.round {
        &:first-child {
          border-radius: 20px 0 0 20px;
        }
        &:last-child {
          border-radius: 0 20px 20px 0;
        }
      }
    }
  }
}
</style>
