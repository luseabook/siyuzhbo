# 代码审计待完善项与第一批实施计划

> 事实来源：本文件只基于当前代码、路由、迁移脚本和前端调用整理，不以旧文档描述作为项目状态依据。

## 第一批闭环

| 优先级 | 状态 | 范围 | 代码证据 | 本轮处理 |
| --- | --- | --- | --- | --- |
| P0 | done | H5 优惠券链路 | `frontend/h5-web/src/api/coupon.ts` 曾调用旧领券路径；`frontend/h5-web/src/pages/users/coupon/list.vue` 接口失败后回填开发样例券 | 已修正 H5 API 路由和响应映射，接口失败只显示空态/提示 |
| P0 | done | 运营端优惠券记录 | `tenant-backend/internal/tenant/handler/coupon_handler.go` 的 `GetRecords` 曾返回空列表占位 | 已实现真实领取/使用记录查询，保持 `{list,total}` 结构 |
| P1 | done | 统计导出 | `tenant-backend/internal/tenant/handler/statistic_enhanced_handler.go` 的产品导出曾返回空 `header/export`；销售/用户统计页曾只有占位提示 | 已返回真实商品排行导出数据，租户端商品/销售/用户统计页下载当前数据 CSV |
| P1 | done | 小程序评价图片 | `frontend/miniprogram/packageOrder/pages/detail/index.js` 提交评价前曾缺少图片上传闭环 | 已复用现有 `/api/v1/upload/image` 用户上传接口，提交上传后的 URL |
| P1 | done | 管理端流量页 | `frontend/admin-web/src/views/traffic/*` 和资源流量页接口失败后曾回填演示数据 | 已移除演示数据回退，失败时显示空态和错误提示 |

## 后续批次

| 优先级 | 状态 | 范围 | 代码证据 | 后续方向 |
| --- | --- | --- | --- | --- |
| P0 | deferred | 短信验证码安全 | `tenant-backend/internal/tenant/service/user_auth_service.go` 的 `PhoneLogin` 只校验 code 非空；`user_auth_handler.go` 的 `SendCode` 仍是 TODO | 设计验证码存储、过期、频控和短信服务适配，先本地可测再接真实供应商 |
| P0 | deferred | 佣金退款回滚 | `tenant-backend/internal/tenant/repository/commission_repository.go` 的 `RollbackByOrderID`、`HasWithdrawnCommission` 是空实现 | 明确佣金状态机和提现关联后补齐资金安全逻辑 |
| P1 | deferred | 下单运费一致性 | `tenant-backend/internal/tenant/service/order_service.go` 仅简化处理运费模板，未按收货地址完整计算 | 将用户侧试算逻辑和下单服务端计算对齐 |
| P1 | deferred | CRMEB 兼容接口 | `tenant-backend/internal/tenant/handler/crmeb_adapter.go` 的购物车、订单、优惠券、直播接口仍返回空或错误占位 | 按实际客户端使用频率分批接入现有服务 |
| P1 | deferred | WebSocket 多实例 | `tenant-backend/internal/tenant/router/router.go` 中 RedisHub 集群模式仍注释 | 抽象 HubInterface 后再启用 Redis Pub/Sub |
| P1 | deferred | 支付/客诉外部通知 | 支付回调签名、微信客诉通知、客服入口仍有配置化或 TODO 占位 | 需要测试凭据和回调环境，避免硬编码外部配置 |
| P2 | deferred | 直播/RTC/设置体验 | H5/租户端多处“开发中”、模拟流、设置开关占位 | 作为体验完善批次逐项收敛 |

## 本轮验收标准

- H5 我的优惠券接口失败时不再出现固定 mock 券。
- 领券中心调用 `/coupons/center`，领取调用 `/coupons/:id/receive`，订单可用券调用 `/coupons/available?amount=`。
- 运营端优惠券记录返回真实领取/使用行，分页字段稳定。
- 商品、销售、用户统计导出生成带表头的 CSV 或导出数据。
- 小程序评价提交前把本地图片上传成 URL，上传失败不提交评价。
- 管理端流量页面在 API 失败时显示空态和错误提示，不展示 mock 数据。

## 本轮落地记录

- 新增优惠券 API 回归测试，覆盖 H5 路由映射和字段归一化。
- 新增产品统计导出单元测试，覆盖 `filename/filekey/header/export` 输出。
- 新增租户端 CSV 工具测试，覆盖表头、空数据和转义。
- 新增小程序上传服务与订单评价页测试，覆盖上传成功和上传失败中止提交。
- 新增管理端流量页静态回归测试，防止失败态重新回填演示数据。
