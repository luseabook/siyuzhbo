<template>
  <div class="distribution-config">
    <el-tabs v-model="activeTab" type="border-card">
      <!-- 配置设置 Tab -->
      <el-tab-pane label="配置设置" name="config">
        <el-card v-loading="loading" shadow="never">
          <template #header>
            <div class="card-header">
              <span>分销配置</span>
              <el-button type="primary" @click="handleSave" :loading="saving">保存配置</el-button>
            </div>
          </template>

          <el-form :model="form" label-width="140px" class="config-form">
            <!-- 分销开关 -->
            <el-divider content-position="left">基础设置</el-divider>
            
            <el-form-item label="分销功能">
              <el-switch
                v-model="form.enabled"
                active-text="开启"
                inactive-text="关闭"
              />
              <div class="form-tip">开启后，用户可以申请成为推广员并获得佣金</div>
            </el-form-item>

            <!-- 分销模式 -->
            <el-form-item label="分销模式">
              <el-radio-group v-model="form.mode" :disabled="!form.enabled">
                <el-radio value="one_level">一级分销</el-radio>
                <el-radio value="two_level">二级分销</el-radio>
              </el-radio-group>
              <div class="form-tip">
                <template v-if="form.mode === 'one_level'">
                  一级分销：推广员只能获得直接推广订单的佣金
                </template>
                <template v-else>
                  二级分销：推广员可获得直接推广和下级推广订单的佣金
                </template>
              </div>
            </el-form-item>

            <!-- 绑定规则 -->
            <el-divider content-position="left">绑定规则</el-divider>

            <el-form-item label="绑定方式">
              <el-radio-group v-model="form.binding_rule" :disabled="!form.enabled">
                <el-radio value="first_order">首次下单绑定</el-radio>
                <el-radio value="first_click">首次点击绑定</el-radio>
              </el-radio-group>
              <div class="form-tip">
                <template v-if="form.binding_rule === 'first_order'">
                  首次下单绑定：用户通过推广链接首次下单时，绑定为推广员的客户
                </template>
                <template v-else>
                  首次点击绑定：用户首次点击推广链接时，即绑定为推广员的客户
                </template>
              </div>
            </el-form-item>

            <el-form-item label="自购返佣">
              <el-switch
                v-model="form.self_purchase"
                active-text="开启"
                inactive-text="关闭"
                :disabled="!form.enabled"
              />
              <div class="form-tip">开启后，推广员购买商品也可获得佣金</div>
            </el-form-item>

            <!-- 审核设置 -->
            <el-divider content-position="left">审核设置</el-divider>

            <el-form-item label="推广员审核">
              <el-switch
                v-model="form.need_audit"
                active-text="需要审核"
                inactive-text="自动通过"
                :disabled="!form.enabled"
              />
              <div class="form-tip">
                <template v-if="form.need_audit">
                  用户申请成为推广员后，需要管理员审核通过
                </template>
                <template v-else>
                  用户申请成为推广员后，自动通过审核
                </template>
              </div>
            </el-form-item>

            <!-- 佣金比例设置 -->
            <el-divider content-position="left">佣金比例设置</el-divider>

            <el-form-item label="个人销售提成">
              <el-input-number
                v-model="form.personal_commission_rate"
                :min="0"
                :max="100"
                :precision="1"
                :step="0.5"
                :disabled="!form.enabled"
              />
              <span class="unit">%</span>
              <div class="form-tip">员工销售时获得的个人提成比例（如员工A销售，获得此比例的佣金）</div>
            </el-form-item>

            <el-form-item label="团队提成比例">
              <el-input-number
                v-model="form.team_commission_rate"
                :min="0"
                :max="100"
                :precision="1"
                :step="0.5"
                :disabled="!form.enabled || form.mode === 'one_level'"
              />
              <span class="unit">%</span>
              <div class="form-tip">上级（总监）获得下级销售的提成比例（如员工A销售，总监B获得此比例的佣金）</div>
            </el-form-item>

            <!-- 推广海报配置 -->
            <el-divider content-position="left">推广海报</el-divider>

            <el-form-item label="海报背景图">
              <div class="poster-upload">
                <div 
                  class="poster-uploader"
                  :class="{ disabled: !form.enabled }"
                  @click="form.enabled && openImagePicker()"
                >
                  <div v-if="form.poster_image" class="poster-preview">
                    <img :src="form.poster_image" alt="海报背景" />
                    <div class="poster-mask">
                      <el-icon><Picture /></el-icon>
                      <span>选择图片</span>
                    </div>
                  </div>
                  <div v-else class="poster-placeholder">
                    <el-icon><Picture /></el-icon>
                    <span>选择海报背景</span>
                  </div>
                </div>
                <div class="poster-tip">
                  <p>建议尺寸：750 x 1334 像素</p>
                  <p>支持格式：JPG、PNG</p>
                  <p>文件大小：不超过 5MB</p>
                  <el-button 
                    v-if="form.poster_image" 
                    type="danger" 
                    text 
                    size="small"
                    style="margin-top: 8px;"
                    @click="form.poster_image = ''"
                  >
                    清除图片
                  </el-button>
                </div>
              </div>
            </el-form-item>

            <!-- 图片选择器 -->
            <ImagePicker
              v-model:visible="imagePickerVisible"
              category="banner"
              @select="handleImageSelect"
            />

            <el-form-item label="二维码位置" v-if="form.poster_image">
              <div class="qrcode-position">
                <el-form-item label="X坐标" label-width="60px" style="margin-bottom: 10px;">
                  <el-input-number
                    v-model="qrcodeX"
                    :min="0"
                    :max="750"
                    :disabled="!form.enabled"
                  />
                  <span class="unit">px</span>
                </el-form-item>
                <el-form-item label="Y坐标" label-width="60px" style="margin-bottom: 0;">
                  <el-input-number
                    v-model="qrcodeY"
                    :min="0"
                    :max="1334"
                    :disabled="!form.enabled"
                  />
                  <span class="unit">px</span>
                </el-form-item>
              </div>
              <div class="form-tip">设置二维码在海报上的位置（左上角坐标）</div>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>

      <!-- 使用说明 Tab -->
      <el-tab-pane label="使用说明" name="guide">
        <div class="guide-content">
          <!-- 什么是分销 -->
          <el-card shadow="never" class="guide-card">
            <template #header>
              <div class="guide-header">
                <el-icon class="guide-icon" color="#409eff"><InfoFilled /></el-icon>
                <span>什么是分销？</span>
              </div>
            </template>
            <div class="guide-text">
              <p>分销是一种<strong>让用户帮你卖货赚佣金</strong>的营销方式。</p>
              <p>简单来说：</p>
              <ul>
                <li>用户A成为你的推广员</li>
                <li>用户A把商品分享给朋友B</li>
                <li>朋友B通过分享链接购买了商品</li>
                <li>用户A获得这笔订单的佣金奖励</li>
              </ul>
              <p>这样，你的商品就能通过用户的社交关系网络传播出去，实现<strong>低成本获客</strong>。</p>
            </div>
          </el-card>

          <!-- 分销模式说明 -->
          <el-card shadow="never" class="guide-card">
            <template #header>
              <div class="guide-header">
                <el-icon class="guide-icon" color="#67c23a"><Share /></el-icon>
                <span>分销模式说明</span>
              </div>
            </template>
            <div class="guide-text">
              <h4>一级分销</h4>
              <div class="example-box">
                <p>推广员只能获得<strong>自己直接推广</strong>的订单佣金。</p>
                <div class="flow-chart">
                  <div class="flow-item">员工A</div>
                  <div class="flow-arrow">推广 →</div>
                  <div class="flow-item">客户下单</div>
                  <div class="flow-arrow">→</div>
                  <div class="flow-item highlight">员工A获得佣金</div>
                </div>
              </div>

              <h4>二级分销（推荐）</h4>
              <div class="example-box">
                <p>推广员不仅能获得自己推广的订单佣金，还能获得<strong>下级推广员</strong>带来的订单佣金。</p>
                <div class="flow-chart-vertical">
                  <div class="level-row">
                    <span class="level-label">总监B（上级）</span>
                    <span class="level-desc">→ 获得团队提成（如5%）</span>
                  </div>
                  <div class="level-line">↑ 上下级关系</div>
                  <div class="level-row">
                    <span class="level-label">员工A（下级）</span>
                    <span class="level-desc">→ 获得个人提成（如10%）</span>
                  </div>
                  <div class="level-line">↓ 推广</div>
                  <div class="level-row">
                    <span class="level-label">客户下单100元</span>
                    <span class="level-desc"></span>
                  </div>
                </div>
                <div class="result-box">
                  <p><strong>结果：</strong></p>
                  <p>• 员工A获得：100 × 10% = <span class="money">10元</span></p>
                  <p>• 总监B获得：100 × 5% = <span class="money">5元</span></p>
                </div>
              </div>

              <el-alert type="info" :closable="false" show-icon>
                <template #title>
                  <strong>注意：</strong>如果总监B自己直接销售，他只获得个人提成（10%），不会获得团队提成。
                </template>
              </el-alert>
            </div>
          </el-card>

          <!-- 佣金比例设置 -->
          <el-card shadow="never" class="guide-card">
            <template #header>
              <div class="guide-header">
                <el-icon class="guide-icon" color="#e6a23c"><Money /></el-icon>
                <span>佣金比例怎么设置？</span>
              </div>
            </template>
            <div class="guide-text">
              <h4>个人销售提成</h4>
              <p>推广员<strong>自己推广成交</strong>时获得的佣金比例。</p>
              <div class="example-box small">
                <p>例如：设置10%，商品售价100元，推广员获得10元佣金</p>
              </div>

              <h4>团队提成比例</h4>
              <p>推广员的<strong>下级成交</strong>时，上级获得的佣金比例。</p>
              <div class="example-box small">
                <p>例如：设置5%，下级推广成交100元，上级获得5元佣金</p>
              </div>

              <el-alert type="warning" :closable="false" show-icon style="margin-top: 16px;">
                <template #title>
                  <strong>建议：</strong>个人提成 + 团队提成 不要超过商品利润，否则会亏损！
                </template>
              </el-alert>
            </div>
          </el-card>

          <!-- 绑定规则说明 -->
          <el-card shadow="never" class="guide-card">
            <template #header>
              <div class="guide-header">
                <el-icon class="guide-icon" color="#909399"><Link /></el-icon>
                <span>绑定规则是什么意思？</span>
              </div>
            </template>
            <div class="guide-text">
              <p>绑定规则决定了<strong>客户什么时候成为推广员的下线</strong>。</p>
              
              <h4>首次点击绑定</h4>
              <div class="example-box small">
                <p>客户第一次点击推广链接时，就绑定为该推广员的客户。</p>
                <p class="tip">优点：绑定快，推广员更容易获得客户</p>
                <p class="tip">缺点：可能绑定了不会购买的用户</p>
              </div>

              <h4>首次下单绑定（推荐）</h4>
              <div class="example-box small">
                <p>客户通过推广链接<strong>首次下单</strong>时，才绑定为该推广员的客户。</p>
                <p class="tip">优点：绑定的都是真实购买用户</p>
                <p class="tip">缺点：如果客户先点了A的链接，后来通过B的链接下单，归属于B</p>
              </div>
            </div>
          </el-card>

          <!-- 自购返佣说明 -->
          <el-card shadow="never" class="guide-card">
            <template #header>
              <div class="guide-header">
                <el-icon class="guide-icon" color="#f56c6c"><ShoppingCart /></el-icon>
                <span>自购返佣是什么？</span>
              </div>
            </template>
            <div class="guide-text">
              <p>开启后，推广员<strong>自己购买商品</strong>也能获得佣金。</p>
              <div class="example-box small">
                <p>例如：员工A是推广员，个人提成10%</p>
                <p>员工A自己买了100元的商品</p>
                <p>员工A获得：100 × 10% = <span class="money">10元</span> 佣金</p>
              </div>
              <el-alert type="info" :closable="false" show-icon>
                <template #title>
                  适合场景：鼓励员工自用产品，或者给员工变相打折
                </template>
              </el-alert>
            </div>
          </el-card>

          <!-- 分销关系怎么绑定 -->
          <el-card shadow="never" class="guide-card">
            <template #header>
              <div class="guide-header">
                <el-icon class="guide-icon" color="#9b59b6"><Connection /></el-icon>
                <span>分销关系怎么绑定？</span>
              </div>
            </template>
            <div class="guide-text">
              <h4>客户绑定（客户 → 推广员）</h4>
              <p>客户通过推广员的分享链接进入，根据「绑定规则」自动绑定：</p>
              <div class="example-box">
                <div class="bind-flow">
                  <div class="bind-step">
                    <div class="step-num">1</div>
                    <div class="step-content">推广员A生成专属推广链接/海报</div>
                  </div>
                  <div class="bind-arrow">↓</div>
                  <div class="bind-step">
                    <div class="step-num">2</div>
                    <div class="step-content">客户B点击链接进入小程序</div>
                  </div>
                  <div class="bind-arrow">↓</div>
                  <div class="bind-step">
                    <div class="step-num">3</div>
                    <div class="step-content">
                      <span v-if="form.binding_rule === 'first_click'">立即绑定为A的客户（首次点击绑定）</span>
                      <span v-else>客户B下单后绑定为A的客户（首次下单绑定）</span>
                    </div>
                  </div>
                </div>
              </div>

              <h4>上下级关系（推广员 → 推广员）</h4>
              <p>推广员之间的上下级关系有以下几种建立方式：</p>
              
              <div class="example-box">
                <p><strong>方式一：自动绑定（推荐）</strong></p>
                <div class="bind-flow">
                  <div class="bind-step">
                    <div class="step-num">1</div>
                    <div class="step-content">推广员A分享链接给用户B</div>
                  </div>
                  <div class="bind-arrow">↓</div>
                  <div class="bind-step">
                    <div class="step-num">2</div>
                    <div class="step-content">用户B点击链接后申请成为推广员</div>
                  </div>
                  <div class="bind-arrow">↓</div>
                  <div class="bind-step">
                    <div class="step-num">3</div>
                    <div class="step-content">B自动成为A的下级推广员</div>
                  </div>
                </div>
              </div>

              <div class="example-box">
                <p><strong>方式二：后台手动设置</strong></p>
                <p>在「推广员管理」中，选择推广员后可以手动设置其上级</p>
                <p class="tip">适用场景：导入已有团队结构、调整组织架构</p>
              </div>

              <div class="example-box">
                <p><strong>方式三：换绑功能</strong></p>
                <p>后台支持修改推广员的上下级关系，也支持批量换绑客户归属</p>
                <p class="tip">适用场景：员工离职交接、团队调整</p>
              </div>

              <el-alert type="success" :closable="false" show-icon style="margin-top: 16px;">
                <template #title>
                  <strong>简单理解：</strong>客户通过谁的链接进来，就绑定到谁名下。推广员之间的上下级关系同理。
                </template>
              </el-alert>
            </div>
          </el-card>

          <!-- 推广员等级说明 -->
          <el-card shadow="never" class="guide-card">
            <template #header>
              <div class="guide-header">
                <el-icon class="guide-icon" color="#409eff"><Medal /></el-icon>
                <span>推广员等级有什么用？</span>
              </div>
            </template>
            <div class="guide-text">
              <p>推广员等级可以让<strong>不同等级的推广员获得不同的佣金比例</strong>。</p>
              
              <div class="example-box">
                <p><strong>举例：</strong></p>
                <table class="simple-table">
                  <tr>
                    <th>等级</th>
                    <th>个人提成上浮</th>
                    <th>实际提成</th>
                  </tr>
                  <tr>
                    <td>普通推广员</td>
                    <td>0%</td>
                    <td>10%（基础）</td>
                  </tr>
                  <tr>
                    <td>金牌推广员</td>
                    <td>+20%</td>
                    <td>12%</td>
                  </tr>
                  <tr>
                    <td>钻石推广员</td>
                    <td>+50%</td>
                    <td>15%</td>
                  </tr>
                </table>
              </div>

              <el-alert type="success" :closable="false" show-icon style="margin-top: 16px;">
                <template #title>
                  <strong>简单场景不需要设置等级！</strong>如果所有推广员佣金比例一样，直接用基础配置即可。
                </template>
              </el-alert>
            </div>
          </el-card>

          <!-- 分销配置与推广员等级的区别 -->
          <el-card shadow="never" class="guide-card">
            <template #header>
              <div class="guide-header">
                <el-icon class="guide-icon" color="#e6a23c"><Warning /></el-icon>
                <span>分销配置与推广员等级的区别（重要）</span>
              </div>
            </template>
            <div class="guide-text">
              <el-alert type="warning" :closable="false" style="margin-bottom: 16px;">
                <template #title>
                  很多人会混淆这两个概念，它们是<strong>完全不同的东西</strong>！
                </template>
              </el-alert>

              <h4>分销配置中的"一级/二级"</h4>
              <div class="example-box">
                <p>指的是<strong>分销层级</strong>（推广关系的层数）</p>
                <ul style="margin: 8px 0; padding-left: 20px;">
                  <li><strong>一级分销：</strong>只有直接推广关系（A推广B，A拿佣金）</li>
                  <li><strong>二级分销：</strong>有两层推广关系（A推广B，B推广C，A和B都能拿佣金）</li>
                </ul>
              </div>

              <h4>推广员等级中的"一级/二级佣金"</h4>
              <div class="example-box">
                <p>指的是<strong>佣金上浮比例</strong></p>
                <ul style="margin: 8px 0; padding-left: 20px;">
                  <li><strong>一级佣金：</strong>直接推广订单的佣金上浮比例</li>
                  <li><strong>二级佣金：</strong>下级推广订单的佣金上浮比例</li>
                </ul>
              </div>

              <h4>它们的关系是叠加的</h4>
              <div class="example-box" style="background: #fef0f0;">
                <p><strong>公式：</strong></p>
                <p style="font-size: 16px; color: #f56c6c; font-weight: 600; text-align: center; margin: 12px 0;">
                  最终佣金 = 基础佣金比例 × (1 + 等级上浮比例)
                </p>
              </div>

              <h4>完整计算示例</h4>
              <div class="example-box">
                <p><strong>假设配置：</strong></p>
                <p>• 分销配置：个人提成 10%，团队提成 5%</p>
                <p>• 金牌推广员等级：一级佣金上浮 20%，二级佣金上浮 10%</p>
                <p style="margin-top: 12px;"><strong>场景：员工A（金牌推广员）推广成交100元</strong></p>
                <div class="result-box" style="margin-top: 8px;">
                  <p>基础佣金：100 × 10% = 10元</p>
                  <p>等级上浮：10 × 20% = 2元</p>
                  <p><strong>员工A实际获得：<span class="money">12元</span></strong></p>
                </div>
                <p style="margin-top: 12px;"><strong>场景：总监B（金牌推广员）获得下级A的团队提成</strong></p>
                <div class="result-box" style="margin-top: 8px;">
                  <p>基础佣金：100 × 5% = 5元</p>
                  <p>等级上浮：5 × 10% = 0.5元</p>
                  <p><strong>总监B实际获得：<span class="money">5.5元</span></strong></p>
                </div>
              </div>

              <el-alert type="success" :closable="false" show-icon style="margin-top: 16px;">
                <template #title>
                  <strong>结论：</strong>简单场景只需要设置「分销配置」即可，不需要设置推广员等级。等级是给想做推广员晋升体系的商家用的。
                </template>
              </el-alert>
            </div>
          </el-card>

          <!-- 常见问题 -->
          <el-card shadow="never" class="guide-card">
            <template #header>
              <div class="guide-header">
                <el-icon class="guide-icon" color="#909399"><QuestionFilled /></el-icon>
                <span>常见问题</span>
              </div>
            </template>
            <div class="guide-text">
              <el-collapse>
                <el-collapse-item title="Q：如何让员工成为推广员？" name="1">
                  <p>方法一：员工在小程序/APP中申请成为推广员</p>
                  <p>方法二：在后台「推广员管理」中手动添加</p>
                </el-collapse-item>
                <el-collapse-item title="Q：如何建立上下级关系？" name="2">
                  <p>方法一：员工A分享推广链接给员工B，B点击后自动成为A的下级</p>
                  <p>方法二：在后台「推广员管理」中手动设置上级</p>
                </el-collapse-item>
                <el-collapse-item title="Q：佣金什么时候到账？" name="3">
                  <p>订单完成（确认收货）后，佣金会进入推广员账户</p>
                  <p>如果订单退款，对应的佣金会被扣除</p>
                </el-collapse-item>
                <el-collapse-item title="Q：推广员如何提现？" name="4">
                  <p>推广员在小程序/APP中申请提现</p>
                  <p>管理员在后台「提现管理」中审核并打款</p>
                </el-collapse-item>
                <el-collapse-item title="Q：一级分销和二级分销怎么选？" name="5">
                  <p><strong>一级分销：</strong>简单直接，适合不需要发展团队的场景</p>
                  <p><strong>二级分销：</strong>可以激励推广员发展下线，适合需要快速裂变的场景</p>
                </el-collapse-item>
              </el-collapse>
            </div>
          </el-card>

          <!-- 快速上手 -->
          <el-card shadow="never" class="guide-card">
            <template #header>
              <div class="guide-header">
                <el-icon class="guide-icon" color="#67c23a"><Finished /></el-icon>
                <span>快速上手（5分钟搞定）</span>
              </div>
            </template>
            <div class="guide-text">
              <el-steps direction="vertical" :active="5">
                <el-step title="开启分销功能" description="在配置设置中打开「分销功能」开关" />
                <el-step title="选择分销模式" description="一般选择「二级分销」，可以发展团队" />
                <el-step title="设置佣金比例" description="个人提成建议5-15%，团队提成建议3-8%" />
                <el-step title="添加推广员" description="在「推广员管理」中添加员工为推广员" />
                <el-step title="设置上下级" description="把员工绑定到对应的上级（总监）名下" />
              </el-steps>
              <el-alert type="success" :closable="false" show-icon style="margin-top: 16px;">
                <template #title>
                  完成以上步骤，分销系统就可以正常运行了！
                </template>
              </el-alert>
            </div>
          </el-card>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { 
  Picture, 
  InfoFilled, 
  Share, 
  Money, 
  Link, 
  ShoppingCart, 
  Medal, 
  QuestionFilled,
  Finished,
  Warning,
  Connection
} from '@element-plus/icons-vue'
import {
  getDistributionConfig,
  updateDistributionConfig,
  type DistributionMode,
  type BindingRule
} from '@/api/distribution'
import ImagePicker from '@/components/common/ImagePicker.vue'

const activeTab = ref('config')

interface FormData {
  enabled: boolean
  mode: DistributionMode
  self_purchase: boolean
  binding_rule: BindingRule
  need_audit: boolean
  poster_image: string
  qrcode_position: { x: number; y: number } | null
  personal_commission_rate: number
  team_commission_rate: number
}

const loading = ref(false)
const saving = ref(false)
const imagePickerVisible = ref(false)

const form = reactive<FormData>({
  enabled: false,
  mode: 'two_level',
  self_purchase: false,
  binding_rule: 'first_order',
  need_audit: true,
  poster_image: '',
  qrcode_position: null,
  personal_commission_rate: 10,
  team_commission_rate: 5
})

// QR code position computed properties
const qrcodeX = computed({
  get: () => form.qrcode_position?.x ?? 0,
  set: (val: number) => {
    if (!form.qrcode_position) {
      form.qrcode_position = { x: val, y: 0 }
    } else {
      form.qrcode_position.x = val
    }
  }
})

const qrcodeY = computed({
  get: () => form.qrcode_position?.y ?? 0,
  set: (val: number) => {
    if (!form.qrcode_position) {
      form.qrcode_position = { x: 0, y: val }
    } else {
      form.qrcode_position.y = val
    }
  }
})

// Load config
async function loadConfig() {
  loading.value = true
  try {
    const res = await getDistributionConfig()
    const config = res.config
    form.enabled = config.enabled
    form.mode = config.mode || 'two_level'
    form.self_purchase = config.self_purchase
    form.binding_rule = config.binding_rule || 'first_order'
    form.need_audit = config.need_audit
    form.poster_image = config.poster_image || ''
    form.qrcode_position = config.qrcode_position || null
    form.personal_commission_rate = config.personal_commission_rate || 10
    form.team_commission_rate = config.team_commission_rate || 5
  } catch (error) {
    console.error('Failed to load distribution config:', error)
  } finally {
    loading.value = false
  }
}

// Save config
async function handleSave() {
  saving.value = true
  try {
    await updateDistributionConfig({
      enabled: form.enabled,
      mode: form.mode,
      self_purchase: form.self_purchase,
      binding_rule: form.binding_rule,
      need_audit: form.need_audit,
      poster_image: form.poster_image || undefined,
      qrcode_position: form.qrcode_position || undefined,
      personal_commission_rate: form.personal_commission_rate,
      team_commission_rate: form.team_commission_rate
    })
    ElMessage.success('配置保存成功')
  } catch (error) {
    console.error('Failed to save distribution config:', error)
  } finally {
    saving.value = false
  }
}

// Poster upload - using ImagePicker
function openImagePicker() {
  imagePickerVisible.value = true
}

function handleImageSelect(url: string) {
  form.poster_image = url
  // Initialize QR code position if not set
  if (!form.qrcode_position) {
    form.qrcode_position = { x: 275, y: 1100 }
  }
  ElMessage.success('海报背景设置成功')
}

onMounted(() => {
  loadConfig()
})
</script>


<style scoped>
.distribution-config {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.config-form {
  max-width: 800px;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.5;
}

.poster-upload {
  display: flex;
  gap: 20px;
}

.poster-uploader {
  width: 200px;
  height: 356px;
  cursor: pointer;
}

.poster-uploader.disabled {
  cursor: not-allowed;
  opacity: 0.6;
}

.poster-preview {
  width: 100%;
  height: 100%;
  position: relative;
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  overflow: hidden;
}

.poster-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.poster-mask {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  color: #fff;
  opacity: 0;
  transition: opacity 0.3s;
}

.poster-preview:hover .poster-mask {
  opacity: 1;
}

.poster-mask .el-icon {
  font-size: 24px;
  margin-bottom: 8px;
}

.poster-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  color: #8c939d;
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  transition: border-color 0.3s;
}

.poster-uploader:not(.disabled):hover .poster-placeholder {
  border-color: #409eff;
}

.poster-placeholder .el-icon {
  font-size: 28px;
  margin-bottom: 8px;
}

.poster-tip {
  font-size: 12px;
  color: #909399;
  line-height: 1.8;
}

.poster-tip p {
  margin: 0;
}

.qrcode-position {
  display: flex;
  flex-direction: column;
}

.unit {
  margin-left: 8px;
  color: #909399;
}

:deep(.el-divider__text) {
  font-weight: 500;
  color: #303133;
}

/* 使用说明样式 */
.guide-content {
  max-width: 900px;
}

.guide-card {
  margin-bottom: 20px;
}

.guide-card :deep(.el-card__header) {
  padding: 12px 20px;
  background: #fafafa;
}

.guide-header {
  display: flex;
  align-items: center;
  font-size: 16px;
  font-weight: 600;
}

.guide-icon {
  font-size: 20px;
  margin-right: 8px;
}

.guide-text {
  line-height: 1.8;
  color: #606266;
}

.guide-text p {
  margin: 8px 0;
}

.guide-text ul {
  margin: 8px 0;
  padding-left: 20px;
}

.guide-text li {
  margin: 4px 0;
}

.guide-text h4 {
  margin: 16px 0 8px;
  color: #303133;
  font-size: 14px;
}

.guide-text strong {
  color: #409eff;
}

.example-box {
  background: #f5f7fa;
  border-radius: 8px;
  padding: 16px;
  margin: 12px 0;
}

.example-box.small {
  padding: 12px 16px;
}

.example-box p {
  margin: 4px 0;
}

.example-box .tip {
  color: #909399;
  font-size: 12px;
}

.flow-chart {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin: 16px 0;
  flex-wrap: wrap;
}

.flow-item {
  background: #fff;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 8px 16px;
  font-size: 13px;
}

.flow-item.highlight {
  background: #ecf5ff;
  border-color: #409eff;
  color: #409eff;
  font-weight: 500;
}

.flow-arrow {
  color: #909399;
  font-size: 12px;
}

.flow-chart-vertical {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  margin: 16px 0;
}

.level-row {
  display: flex;
  align-items: center;
  gap: 12px;
  background: #fff;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 8px 16px;
  min-width: 280px;
}

.level-label {
  font-weight: 500;
  min-width: 120px;
}

.level-desc {
  color: #67c23a;
  font-size: 13px;
}

.level-line {
  color: #909399;
  font-size: 12px;
}

.result-box {
  background: #f0f9eb;
  border: 1px solid #e1f3d8;
  border-radius: 4px;
  padding: 12px 16px;
  margin-top: 12px;
}

.result-box p {
  margin: 4px 0;
}

.money {
  color: #f56c6c;
  font-weight: 600;
}

.simple-table {
  width: 100%;
  border-collapse: collapse;
  margin: 8px 0;
}

.simple-table th,
.simple-table td {
  border: 1px solid #ebeef5;
  padding: 8px 12px;
  text-align: left;
}

.simple-table th {
  background: #fafafa;
  font-weight: 500;
}

:deep(.el-collapse-item__header) {
  font-weight: 500;
}

:deep(.el-collapse-item__content) {
  color: #606266;
  line-height: 1.8;
}

:deep(.el-steps) {
  padding: 0;
}

:deep(.el-step__description) {
  padding-right: 20px;
}

/* 绑定流程样式 */
.bind-flow {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  margin: 12px 0;
}

.bind-step {
  display: flex;
  align-items: center;
  gap: 12px;
  background: #fff;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 10px 16px;
  width: 100%;
  max-width: 400px;
}

.step-num {
  width: 24px;
  height: 24px;
  background: #409eff;
  color: #fff;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 600;
  flex-shrink: 0;
}

.step-content {
  font-size: 13px;
  color: #606266;
}

.bind-arrow {
  color: #909399;
  font-size: 14px;
}
</style>
