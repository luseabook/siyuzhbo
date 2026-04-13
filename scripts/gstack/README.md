# Gstack Smoke Scripts

这组脚本把本项目最常用的 `gstack browse` 冒烟检查固定下来，适合本地联调、回归验证和上线前 smoke test。

## 脚本清单

- `scripts/gstack/Invoke-ReleaseSmoke.ps1`
- `scripts/gstack/Invoke-AdminWebSmoke.ps1`
- `scripts/gstack/Invoke-TenantWebSmoke.ps1`
- `scripts/gstack/Invoke-H5WebSmoke.ps1`
- `scripts/gstack/Common.ps1`
- `scripts/gstack/Common.Tests.ps1`

## 推荐入口

如果你要把它当成发版门禁来用，优先跑：

```powershell
.\scripts\gstack\Invoke-ReleaseSmoke.ps1
```

这个统一入口会：
- 自动选择 `admin-web`、`tenant-web`、`h5-web`
- 先做基础可达性预检
- 分别调用三个 smoke 脚本
- 汇总生成总报告 `report.md` 和 `report.json`
- 任一目标失败时返回非零退出，适合作为发版前 gate

## 运行前提

先启动本地服务：

```powershell
cd E:\chongou\admin-backend
go run cmd/admin/main.go

cd E:\chongou\tenant-backend
go run cmd/tenant/main.go

cd E:\chongou\frontend\admin-web
npm run dev

cd E:\chongou\frontend\tenant-web
npm run dev

cd E:\chongou\frontend\h5-web
npm run dev:h5
```

注意：
- `admin-web` 默认端口是 `3000`
- `tenant-web` 默认端口是 `3001`
- `h5-web` 当前 `vite.config.ts` 默认端口是 `5174`，不是旧文档里的 `5173`

## 凭据与参数

推荐用环境变量，不要把账号密码写进脚本：

```powershell
$env:GSTACK_ADMIN_USERNAME = 'admin'
$env:GSTACK_ADMIN_PASSWORD = 'your-password'
$env:GSTACK_TENANT_USERNAME = '13800138000'
$env:GSTACK_TENANT_PASSWORD = 'your-password'
$env:GSTACK_H5_TOKEN = 'your-h5-jwt'
$env:GSTACK_H5_GOODS_ID = 'product-id'
```

可选参数：
- `GSTACK_ADMIN_TOKEN`
- `GSTACK_ADMIN_TENANT_ID`
- `GSTACK_TENANT_TOKEN`
- `GSTACK_TENANT_ID`
- `GSTACK_TENANT_ORDER_ID`

## 使用示例

先预览命令，不实际执行：

```powershell
.\scripts\gstack\Invoke-ReleaseSmoke.ps1 -DryRun
.\scripts\gstack\Invoke-AdminWebSmoke.ps1 -DryRun
.\scripts\gstack\Invoke-TenantWebSmoke.ps1 -DryRun
.\scripts\gstack\Invoke-H5WebSmoke.ps1 -DryRun
```

实际执行：

```powershell
.\scripts\gstack\Invoke-ReleaseSmoke.ps1
.\scripts\gstack\Invoke-AdminWebSmoke.ps1
.\scripts\gstack\Invoke-TenantWebSmoke.ps1 -TenantId 'your-tenant-id'
.\scripts\gstack\Invoke-H5WebSmoke.ps1 -GoodsId 'your-product-id'
```

如果你已经拿到 token，也可以跳过 UI 登录：

```powershell
.\scripts\gstack\Invoke-ReleaseSmoke.ps1 -Targets admin-web,tenant-web -DryRun
.\scripts\gstack\Invoke-AdminWebSmoke.ps1 -AdminToken $env:GSTACK_ADMIN_TOKEN
.\scripts\gstack\Invoke-TenantWebSmoke.ps1 -TenantToken $env:GSTACK_TENANT_TOKEN
.\scripts\gstack\Invoke-H5WebSmoke.ps1 -UserToken $env:GSTACK_H5_TOKEN
```

只跑部分目标：

```powershell
.\scripts\gstack\Invoke-ReleaseSmoke.ps1 -Targets admin-web,tenant-web
.\scripts\gstack\Invoke-ReleaseSmoke.ps1 -Targets h5-web
```

## 输出结果

默认输出到：

```text
E:\chongou\.artifacts\gstack\release\<timestamp>\
E:\chongou\.artifacts\gstack\admin-web\<timestamp>\
E:\chongou\.artifacts\gstack\tenant-web\<timestamp>\
E:\chongou\.artifacts\gstack\h5-web\<timestamp>\
```

`Invoke-ReleaseSmoke.ps1` 会额外生成：
- `report.md`
- `report.json`

每个页面会生成：
- `*-annotated.png`，标注交互元素
- `*.png`，页面截图
- `*-snapshot.txt`
- `*-console.txt`
- `*-network.txt`
- `*-text.txt`
- `summary.txt`

## 当前覆盖范围

`Invoke-AdminWebSmoke.ps1`：
- 登录
- 工作台
- 租户列表
- 流量管理
- 预付费管理
- 推流权限
- 操作日志

`Invoke-TenantWebSmoke.ps1`：
- 登录
- 工作台
- 商品列表
- 订单列表
- 退款列表
- 优惠券管理
- 分佣政策
- 直播间列表
- 可选订单详情

`Invoke-H5WebSmoke.ps1`：
- 首页
- 分类页
- 购物车
- 登录页
- 可选商品详情
- 可选登录态下的用户中心、订单列表、优惠券列表

## 适用边界

这套脚本优先解决“页面能不能打开、是否报错、核心文案和路由是否正常”。

它不替代：
- Go 单元测试
- 数据库迁移校验
- 复杂表单提交流程验证
- H5 短信验证码链路

如果你要继续扩展，下一步建议补：
- 商品创建弹窗
- 订单发货弹窗
- 平台租户审核弹窗
- H5 下单确认页

## 验证

脚本层当前已验证：

```powershell
Invoke-Pester -Path .\scripts\gstack\Common.Tests.ps1 -EnableExit
.\scripts\gstack\Invoke-ReleaseSmoke.ps1 -DryRun
```
