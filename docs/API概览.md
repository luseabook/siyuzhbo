# API接口概览

## 一、平台管理端 (Admin Backend)

**Base URL**: `http://localhost:8080/api/v1`

### 1.1 认证接口

| 接口 | 方法 | 说明 |
|------|------|------|
| /public/login | POST | 管理员登录 |
| /public/refresh-token | POST | 刷新Token |
| /admin/logout | POST | 退出登录 |
| /admin/me | GET | 获取当前用户 |

### 1.2 管理员管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /admin/users | GET | 管理员列表 |
| /admin/users | POST | 创建管理员 |
| /admin/users/:id | GET | 获取管理员 |
| /admin/users/:id | PUT | 更新管理员 |
| /admin/users/:id | DELETE | 删除管理员 |
| /admin/users/:id/change-password | POST | 修改密码 |
| /admin/users/:id/roles | POST | 分配角色 |

### 1.3 角色权限

| 接口 | 方法 | 说明 |
|------|------|------|
| /admin/roles | GET | 角色列表 |
| /admin/roles | POST | 创建角色 |
| /admin/roles/:id | GET | 获取角色 |
| /admin/roles/:id | PUT | 更新角色 |
| /admin/roles/:id | DELETE | 删除角色 |
| /admin/roles/:id/permissions | GET | 获取角色权限 |
| /admin/roles/:id/permissions | PUT | 更新角色权限 |
| /admin/permissions | GET | 权限列表 |
| /admin/permissions/tree | GET | 权限树 |

### 1.4 租户管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /admin/tenants | GET | 租户列表 |
| /admin/tenants | POST | 创建租户 |
| /admin/tenants/overview | GET | 租户概览 |
| /admin/tenants/monitor | GET | 监控数据 |
| /admin/tenants/:id | GET | 获取租户 |
| /admin/tenants/:id | PUT | 更新租户 |
| /admin/tenants/:id | DELETE | 删除租户 |
| /admin/tenants/:id/approve | POST | 审核通过 |
| /admin/tenants/:id/disable | POST | 禁用租户 |
| /admin/tenants/:id/enable | POST | 启用租户 |
| /admin/tenants/:id/quota | GET | 获取配额 |
| /admin/tenants/:id/quota | PUT | 更新配额 |
| /admin/tenants/:id/quota-usage | GET | 配额使用 |

### 1.5 租户运营人员

| 接口 | 方法 | 说明 |
|------|------|------|
| /admin/tenants/:tenant_id/operators | GET | 运营人员列表 |
| /admin/tenants/:tenant_id/operators | POST | 创建运营人员 |
| /admin/tenants/:tenant_id/operators/:id | GET | 获取运营人员 |
| /admin/tenants/:tenant_id/operators/:id | PUT | 更新运营人员 |
| /admin/tenants/:tenant_id/operators/:id | DELETE | 删除运营人员 |
| /admin/tenants/:tenant_id/operators/:id/reset-password | POST | 重置密码 |

### 1.6 流量管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /admin/traffic/overview | GET | 流量概览 |
| /admin/traffic/purchase | POST | 购买流量 |
| /admin/traffic/allocate | POST | 分配流量 |
| /admin/traffic/adjust | POST | 调整流量 |
| /admin/traffic/consume | POST | 消费记录 |
| /admin/traffic/tenant/:tenant_id | GET | 租户流量 |
| /admin/traffic/tenant/:tenant_id/consumptions | GET | 消费明细 |

### 1.7 预付费管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /admin/prepaid/recharge | POST | 充值 |
| /admin/prepaid/tenant/:tenant_id | GET | 余额查询 |
| /admin/prepaid/tenant/:tenant_id/alert | GET | 余额告警 |
| /admin/prepaid/tenant/:tenant_id/logs | GET | 充值记录 |

### 1.8 密钥管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /admin/keys | GET | 密钥列表 |
| /admin/keys | POST | 存储密钥 |
| /admin/keys/:id | GET | 获取密钥 |
| /admin/keys/:id | PUT | 更新密钥 |
| /admin/keys/:id | DELETE | 删除密钥 |
| /admin/keys/aliyun-live | GET | 阿里云直播配置 |
| /admin/keys/aliyun-live | PUT | 更新直播配置 |

### 1.9 日志管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /admin/logs/operation | GET | 操作日志 |
| /admin/logs/login | GET | 登录日志 |

### 1.10 系统配置管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /admin/system-config | GET | 配置列表（分页） |
| /admin/system-config | POST | 创建配置 |
| /admin/system-config/categories | GET | 获取所有配置分类 |
| /admin/system-config/category/:category | GET | 按分类获取配置 |
| /admin/system-config/export | GET | 导出配置 |
| /admin/system-config/import | POST | 导入配置 |
| /admin/system-config/validate | POST | 验证配置值 |
| /admin/system-config/initialize | POST | 初始化默认配置 |
| /admin/system-config/:id | PUT | 更新配置 |
| /admin/system-config/:id | DELETE | 删除配置 |
| /admin/system-config/:id/history | GET | 获取配置变更历史 |
| /admin/system-config/:id/rollback/:historyId | POST | 回滚配置 |

### 1.11 内部配置API（供租户端调用）

| 接口 | 方法 | 说明 |
|------|------|------|
| /internal/config/oss | GET | 获取OSS配置 |
| /internal/config/sms | GET | 获取短信配置 |
| /internal/config/payment | GET | 获取支付配置 |

---

## 二、租户端 (Tenant Backend)

**Base URL**: `http://localhost:8081/api/v1`

### 2.1 运营人员认证

| 接口 | 方法 | 说明 |
|------|------|------|
| /public/operator/login | POST | 运营人员登录 |
| /operator/me | GET | 获取当前用户 |
| /operator/change-password | POST | 修改密码 |

### 2.2 Dashboard

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/dashboard/overview | GET | 概览数据 |
| /operator/dashboard/chart/:type | GET | 图表数据 |
| /operator/dashboard/sales-trend | GET | 销售趋势 |
| /operator/dashboard/order-trend | GET | 订单趋势 |
| /operator/dashboard/user-growth | GET | 用户增长 |
| /operator/dashboard/product-rank | GET | 商品排行 |

### 2.3 商品管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/products | GET | 商品列表 |
| /operator/products | POST | 创建商品 |
| /operator/products/:id | GET | 获取商品 |
| /operator/products/:id | PUT | 更新商品 |
| /operator/products/:id | DELETE | 删除商品 |
| /operator/products/:id/online | POST | 上架 |
| /operator/products/:id/offline | POST | 下架 |
| /operator/products/:id/stock | PUT | 更新库存 |
| /operator/products/batch/status | POST | 批量状态 |
| /operator/products/batch/labels | POST | 批量标签 |
| /operator/products/generate-skus | POST | 生成SKU |

### 2.4 分类/品牌/标签/规格

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/categories | GET/POST | 分类管理 |
| /operator/categories/:id | GET/PUT/DELETE | 分类操作 |
| /operator/brands | GET/POST | 品牌管理 |
| /operator/brands/:id | GET/PUT/DELETE | 品牌操作 |
| /operator/product-labels | GET/POST | 标签管理 |
| /operator/product-labels/:id | GET/PUT/DELETE | 标签操作 |
| /operator/spec-templates | GET/POST | 规格模板 |
| /operator/spec-templates/:id | GET/PUT/DELETE | 规格操作 |

### 2.5 订单管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/orders | GET | 订单列表 |
| /operator/orders/statistics | GET | 订单统计 |
| /operator/orders/export/excel | POST | 导出Excel |
| /operator/orders/batch/ship | POST | 批量发货 |
| /operator/orders/:id | GET | 订单详情 |
| /operator/orders/:id/ship | POST | 发货 |
| /operator/orders/:id/split-ship | POST | 拆单发货 |
| /operator/orders/:id/complete | POST | 完成订单 |
| /operator/orders/:id/cancel | POST | 取消订单 |
| /operator/orders/:id/receiver | PUT | 修改收货 |
| /operator/orders/:id/remark | PUT | 修改备注 |
| /operator/orders/:id/logs | GET | 状态日志 |
| /operator/orders/:id/print | GET | 打印数据 |

### 2.6 退款管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/refunds | GET | 退款列表 |
| /operator/refunds/statistics | GET | 退款统计 |
| /operator/refunds/:id | GET | 退款详情 |
| /operator/refunds/:id/review | POST | 审核退款 |
| /operator/refunds/:id/confirm-return | POST | 确认退货 |

### 2.7 售后管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/after-sales | GET | 售后列表 |
| /operator/after-sales/statistics | GET | 售后统计 |
| /operator/after-sales/:id | GET | 售后详情 |
| /operator/after-sales/:id/process | POST | 处理售后 |
| /operator/after-sales/:id/confirm-return | POST | 确认退货 |
| /operator/after-sales/:id/ship-exchange | POST | 换货发货 |

### 2.8 直播间管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/rooms | GET | 直播间列表 |
| /operator/rooms | POST | 创建直播间 |
| /operator/rooms/:id | GET | 获取直播间 |
| /operator/rooms/:id | PUT | 更新直播间 |
| /operator/rooms/:id | DELETE | 删除直播间 |
| /operator/rooms/:id/copy | POST | 复制直播间 |
| /operator/rooms/:id/start | POST | 开始直播 |
| /operator/rooms/:id/end | POST | 结束直播 |
| /operator/rooms/:id/features | PUT | 功能配置 |
| /operator/rooms/:id/push-url | GET/POST | 推流地址 |
| /operator/rooms/:id/stream/status | GET | 流状态 |

### 2.9 直播间商品

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/rooms/:id/products | GET | 商品列表 |
| /operator/rooms/:id/products | POST | 添加商品 |
| /operator/rooms/:id/products/batch | POST | 批量添加 |
| /operator/rooms/:id/products/sort | PUT | 排序 |
| /operator/rooms/:id/products/:pid | DELETE | 移除商品 |
| /operator/rooms/:id/products/:pid/explain | POST | 开始讲解 |
| /operator/rooms/:id/products/:pid/explain | DELETE | 停止讲解 |

### 2.10 直播中控

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/screen/:roomId | GET | 中控数据 |
| /operator/screen/:roomId/realtime | GET | 实时数据 |
| /operator/screen/:roomId/statistics | GET | 统计数据 |
| /operator/screen/:roomId/danmaku | GET | 弹幕列表 |
| /operator/screen/:roomId/message | POST | 发送消息 |
| /operator/screen/:roomId/products | GET/POST | 商品管理 |
| /operator/screen/:roomId/robots | GET/POST | 机器人管理 |

### 2.11 回放管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/playbacks | GET | 回放列表 |
| /operator/playbacks | POST | 创建回放 |
| /operator/playbacks/:id | GET | 获取回放 |
| /operator/playbacks/:id | PUT | 更新回放 |
| /operator/playbacks/:id | DELETE | 删除回放 |
| /operator/playbacks/:id/visibility | POST | 设置可见性 |

### 2.12 机器人管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/robots | GET | 机器人列表 |
| /operator/robots | POST | 创建机器人 |
| /operator/robots/import | POST | 导入机器人 |
| /operator/robots/:id | GET | 获取机器人 |
| /operator/robots/:id | PUT | 更新机器人 |
| /operator/robots/:id | DELETE | 删除机器人 |

### 2.13 会员管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/members | GET | 会员列表 |
| /operator/members | POST | 创建会员 |
| /operator/members/import | POST | 导入会员 |
| /operator/members/statistics | GET | 会员统计 |
| /operator/members/:id | GET | 获取会员 |
| /operator/members/:id | PUT | 更新会员 |
| /operator/members/:id | DELETE | 删除会员 |
| /operator/members/:id/calculate-level | POST | 计算等级 |

### 2.14 用户标签

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/user-tags | GET | 标签列表 |
| /operator/user-tags | POST | 创建标签 |
| /operator/user-tags/:id | GET/PUT/DELETE | 标签操作 |
| /operator/user-tags/member | POST | 添加会员标签 |
| /operator/user-tags/members/batch | POST | 批量添加 |
| /operator/auto-tag-rules | GET/POST | 自动打标规则 |

### 2.15 用户分组

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/user-groups | GET | 分组列表 |
| /operator/user-groups | POST | 创建分组 |
| /operator/user-groups/:id | GET/PUT/DELETE | 分组操作 |
| /operator/user-groups/:id/members | GET/POST | 成员管理 |
| /operator/user-groups/:id/sync | POST | 同步动态分组 |
| /operator/user-groups/:id/messages | POST | 群发消息 |

### 2.16 分销管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/commissions | GET | 佣金列表 |
| /operator/commissions/statistics | GET | 佣金统计 |
| /operator/commissions/:id/settle | POST | 结算佣金 |
| /operator/promoter-levels | GET/POST | 等级管理 |
| /operator/promoter-levels/:id | GET/PUT/DELETE | 等级操作 |
| /operator/withdraws | GET | 提现列表 |
| /operator/withdraws/:id/approve | POST | 审核通过 |
| /operator/withdraws/:id/reject | POST | 审核拒绝 |
| /operator/withdraws/:id/pay | POST | 标记已打款 |

### 2.17 观看奖励

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/watch-rewards | GET | 奖励列表 |
| /operator/watch-rewards | POST | 创建奖励 |
| /operator/watch-rewards/:id | GET/PUT/DELETE | 奖励操作 |
| /operator/watch-rewards/:id/activate | POST | 激活 |
| /operator/watch-rewards/:id/pause | POST | 暂停 |
| /operator/watch-rewards/:id/end | POST | 结束 |
| /operator/watch-rewards/:id/statistics | GET | 统计 |
| /operator/watch-rewards/:id/records | GET | 记录 |

### 2.18 消息管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/site-messages | GET/POST | 站内信 |
| /operator/site-messages/:id/send | POST | 发送 |
| /operator/subscribe-templates | GET/PUT | 订阅模板 |
| /operator/sms/config | GET/PUT | 短信配置 |
| /operator/sms/templates | GET/POST | 短信模板 |

### 2.19 运费管理

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/freight/templates | GET/POST | 运费模板 |
| /operator/freight/templates/:id | GET/PUT/DELETE | 模板操作 |
| /operator/freight/calculate | POST | 计算运费 |
| /operator/freight/express | GET/POST | 快递公司 |
| /operator/freight/express/:id/enable | POST | 启用 |
| /operator/freight/express/:id/disable | POST | 禁用 |

### 2.20 营销活动

| 接口 | 方法 | 说明 |
|------|------|------|
| /operator/seckill/activities | GET/POST | 秒杀活动 |
| /operator/seckill/activities/:id | GET | 活动详情 |
| /operator/seckill/activities/:id/status | PUT | 更新状态 |
| /operator/groupon/activities | GET/POST | 拼团活动 |
| /operator/groupon/activities/:id | GET | 活动详情 |

---

## 三、用户端API

**Base URL**: `http://localhost:8081/api/v1`

### 3.1 认证

| 接口 | 方法 | 说明 |
|------|------|------|
| /auth/login | POST | 手机登录 |
| /auth/wx-login | POST | 微信登录 |
| /auth/send-code | POST | 发送验证码 |

### 3.2 商品

| 接口 | 方法 | 说明 |
|------|------|------|
| /user/shop/products | GET | 商品列表 |
| /user/shop/products/:id | GET | 商品详情 |
| /user/shop/categories | GET | 分类列表 |
| /user/shop/brands | GET | 品牌列表 |

### 3.3 购物车

| 接口 | 方法 | 说明 |
|------|------|------|
| /user/shop/cart | GET | 购物车列表 |
| /user/shop/cart | POST | 添加商品 |
| /user/shop/cart/:id | PUT | 更新数量 |
| /user/shop/cart/:id | DELETE | 删除商品 |
| /user/shop/cart/select-all | POST | 全选 |

### 3.4 订单

| 接口 | 方法 | 说明 |
|------|------|------|
| /user/orders | GET | 订单列表 |
| /user/orders | POST | 创建订单 |
| /user/orders/:id | GET | 订单详情 |
| /user/orders/:id/pay | POST | 发起支付 |
| /user/orders/:id/confirm | POST | 确认收货 |
| /user/orders/:id/refund | POST | 申请退款 |

### 3.5 地址

| 接口 | 方法 | 说明 |
|------|------|------|
| /user/addresses | GET | 地址列表 |
| /user/addresses | POST | 添加地址 |
| /user/addresses/:id | PUT | 更新地址 |
| /user/addresses/:id | DELETE | 删除地址 |

### 3.6 直播

| 接口 | 方法 | 说明 |
|------|------|------|
| /user/live/rooms | GET | 直播列表 |
| /user/live/rooms/:id | GET | 直播详情 |
| /user/live/rooms/:id/enter | POST | 进入直播间 |
| /user/live/rooms/:id/like | POST | 点赞 |
| /user/live/rooms/:id/products | GET | 直播商品 |
| /user/live/rooms/:id/comments | GET/POST | 评论 |
| /user/live/playbacks | GET | 回放列表 |
| /user/live/playbacks/:id | GET | 回放详情 |

### 3.7 分销

| 接口 | 方法 | 说明 |
|------|------|------|
| /user/promoter/info | GET | 推广员信息 |
| /user/promoter/commission | GET | 佣金列表 |
| /user/promoter/team | GET | 团队列表 |
| /user/promoter/withdraw | POST | 申请提现 |

### 3.8 优惠券

| 接口 | 方法 | 说明 |
|------|------|------|
| /user/coupons | GET | 优惠券列表 |
| /user/coupons/:id/receive | POST | 领取优惠券 |

### 3.9 收藏

| 接口 | 方法 | 说明 |
|------|------|------|
| /user/collections | GET | 收藏列表 |
| /user/collections | POST | 添加收藏 |
| /user/collections/:id | DELETE | 取消收藏 |

---

## 四、WebSocket接口

### 4.1 直播中控

```
ws://localhost:8081/ws/screen/:roomId
```

### 4.2 弹幕

```
ws://localhost:8081/ws/danmaku/:roomId
```

### 4.3 用户端直播

```
ws://localhost:8081/ws/live/:roomId?token=xxx
```
