# 支付系统优化总结

## ✅ 已完成的优化

### 1. 移除单商户配置，统一使用多商户表

#### 修改的文件
- `tenant-backend/internal/tenant/service/payment_config_service.go`

#### 具体改动

**微信支付配置 (GetConfig)**
- ❌ 旧：从 `wechat_pay_config` 表读取
- ✅ 新：从 `wechat_merchant_accounts` 表读取（选择第一个启用的商户）
- 优先级：按 `weight DESC, created_at ASC` 排序

**汇付支付配置 (GetConfig)**
- ❌ 旧：从 `huifu_pay_config` 表读取
- ✅ 新：从 `huifu_merchant_accounts` 表读取（选择第一个启用的商户）
- 优先级：按 `weight DESC, created_at ASC` 排序

**微信配置更新 (UpdateWechatConfig)**
- ❌ 旧：更新 `wechat_pay_config` 表
- ✅ 新：更新所有 `wechat_merchant_accounts` 的 `enabled` 字段
- 影响：批量启用/禁用所有微信商户账号

**汇付配置更新 (UpdateHuifuConfig)**
- ❌ 旧：更新 `huifu_pay_config` 表
- ✅ 新：更新所有 `huifu_merchant_accounts` 的 `enabled` 字段
- 影响：批量启用/禁用所有汇付商户账号

### 2. 随机金额配置问题分析

#### 当前实现状态
✅ **保存逻辑正常** - `PaymentRouterService.UpdateConfig` 方法正确保存了所有字段：
- `random_amount_enabled`
- `random_amount_min`
- `random_amount_max`
- `random_amount_mode`

✅ **读取逻辑正常** - `GetRouterConfig` 和 `GetOrCreateConfig` 正确返回配置

✅ **应用逻辑正常** - `RandomAmountService.CalculateRandomAmount` 会检查配置并应用随机金额

#### 可能的问题原因
1. **前端未正确传递参数** - 检查前端是否正确发送 `random_amount_enabled: true`
2. **配置未持久化** - 数据库事务可能未提交
3. **前端刷新时读取了错误的数据** - 可能读取了缓存或旧数据

## 🔧 需要执行的数据库清理

### 清理旧的单商户表数据

```sql
-- 连接数据库
SET search_path TO tenant_4a77e4f78bac30fe161dcb2d50936567;

-- 1. 备份旧配置（可选）
CREATE TABLE IF NOT EXISTS wechat_pay_config_backup AS 
SELECT * FROM wechat_pay_config;

CREATE TABLE IF NOT EXISTS huifu_pay_config_backup AS 
SELECT * FROM huifu_pay_config;

-- 2. 删除旧的单商户配置表（可选，建议先保留）
-- DROP TABLE IF EXISTS wechat_pay_config;
-- DROP TABLE IF EXISTS huifu_pay_config;

-- 3. 确保多商户表中至少有一个启用的账号
UPDATE wechat_merchant_accounts 
SET enabled = true 
WHERE is_deleted = false;

UPDATE huifu_merchant_accounts 
SET enabled = true 
WHERE is_deleted = false;

-- 4. 验证配置
SELECT 'WeChat Merchants:' as info, COUNT(*) as count, SUM(CASE WHEN enabled THEN 1 ELSE 0 END) as enabled_count
FROM wechat_merchant_accounts WHERE is_deleted = false
UNION ALL
SELECT 'Huifu Merchants:', COUNT(*), SUM(CASE WHEN enabled THEN 1 ELSE 0 END)
FROM huifu_merchant_accounts WHERE is_deleted = false;
```

## 📋 验证步骤

### 1. 验证支付配置读取

```bash
# 查看当前配置
export PGPASSWORD='***REMOVED***'
psql -h pgm-bp1srt41c0ppoe1kqo.pg.rds.aliyuncs.com -U live_user -d live_commerce << 'EOF'
SET search_path TO tenant_4a77e4f78bac30fe161dcb2d50936567;

-- 查看微信商户账号
SELECT id, name, mch_id, app_id, enabled, weight 
FROM wechat_merchant_accounts 
WHERE is_deleted = false
ORDER BY weight DESC, created_at ASC;

-- 查看汇付商户账号
SELECT id, name, huifu_id, sub_appid, enabled, weight 
FROM huifu_merchant_accounts 
WHERE is_deleted = false
ORDER BY weight DESC, created_at ASC;

-- 查看路由配置
SELECT 
    selection_strategy,
    random_amount_enabled,
    random_amount_min,
    random_amount_max,
    random_amount_mode,
    wechat_multi_enabled,
    huifu_multi_enabled,
    max_retry_count
FROM payment_router_config;
EOF
unset PGPASSWORD
```

### 2. 验证随机金额配置

```bash
# 检查随机金额配置是否正确保存
export PGPASSWORD='***REMOVED***'
psql -h pgm-bp1srt41c0ppoe1kqo.pg.rds.aliyuncs.com -U live_user -d live_commerce -c "
SELECT 
    random_amount_enabled,
    random_amount_min,
    random_amount_max,
    random_amount_mode,
    updated_at
FROM tenant_4a77e4f78bac30fe161dcb2d50936567.payment_router_config;
"
unset PGPASSWORD
```

### 3. 测试支付流程

1. **重启服务**
   ```bash
   # 如果是systemd
   systemctl restart tenant-backend
   
   # 如果是Docker
   docker restart tenant-backend
   ```

2. **在管理后台操作**
   - 进入支付配置页面
   - 开启"微信多商户"开关
   - 保存
   - 刷新页面，确认开关状态保持为"开启"

3. **在小程序测试支付**
   - 创建订单
   - 发起支付
   - 查看日志确认支付流程正常

### 4. 查看支付日志

```bash
# 查看最新的支付日志
tail -n 100 /www/wwwlogs/tenant-backend.log | grep -i "payment\|支付"

# 查看配置加载日志
tail -n 200 /www/wwwlogs/tenant-backend.log | grep -i "config loaded"
```

## 🐛 随机金额问题排查

### 问题现象
开启随机金额后刷新页面，开关又变成关闭状态

### 可能原因

#### 原因1：前端未正确发送参数
**检查方法**：查看浏览器开发者工具 Network 标签
- 请求 URL: `PUT /api/v1/operator/payment/router/config`
- 请求 Body 应包含: `{"random_amount_enabled": true}`

**解决方案**：修改前端代码，确保正确发送参数

#### 原因2：数据库字段类型不匹配
**检查方法**：
```sql
SELECT column_name, data_type 
FROM information_schema.columns 
WHERE table_schema = 'tenant_4a77e4f78bac30fe161dcb2d50936567' 
AND table_name = 'payment_router_config' 
AND column_name = 'random_amount_enabled';
```

**预期结果**：`data_type` 应该是 `boolean`

#### 原因3：配置表不存在或结构错误
**检查方法**：
```sql
SELECT * FROM tenant_4a77e4f78bac30fe161dcb2d50936567.payment_router_config;
```

**解决方案**：如果表不存在，执行迁移脚本创建表

#### 原因4：前端读取了错误的字段
**检查方法**：查看 GET 请求返回的数据结构

**解决方案**：确保前端读取的字段名与后端返回的一致

### 调试命令

```bash
# 1. 手动设置随机金额为启用
export PGPASSWORD='***REMOVED***'
psql -h pgm-bp1srt41c0ppoe1kqo.pg.rds.aliyuncs.com -U live_user -d live_commerce << 'EOF'
UPDATE tenant_4a77e4f78bac30fe161dcb2d50936567.payment_router_config
SET random_amount_enabled = true,
    random_amount_min = 1,
    random_amount_max = 50,
    random_amount_mode = 'reduce',
    updated_at = NOW();

SELECT random_amount_enabled, random_amount_min, random_amount_max, random_amount_mode
FROM tenant_4a77e4f78bac30fe161dcb2d50936567.payment_router_config;
EOF
unset PGPASSWORD

# 2. 查看服务器日志中的配置更新记录
tail -n 500 /www/wwwlogs/tenant-backend.log | grep -i "router config"

# 3. 测试支付并查看是否应用了随机金额
tail -f /www/wwwlogs/tenant-backend.log | grep -i "random"
```

## 📝 代码变更说明

### PaymentConfigService.GetConfig
```go
// 旧代码：从单商户表读取
wechatQuery := fmt.Sprintf(`
    SELECT ... FROM %s.wechat_pay_config LIMIT 1
`, tenantSchema)

// 新代码：从多商户表读取
wechatQuery := fmt.Sprintf(`
    SELECT ... FROM %s.wechat_merchant_accounts
    WHERE enabled = true AND is_deleted = false
    ORDER BY weight DESC, created_at ASC
    LIMIT 1
`, tenantSchema)
```

### PaymentConfigService.UpdateWechatConfig
```go
// 旧代码：更新单商户表
UPDATE wechat_pay_config SET enabled = $1 ...

// 新代码：批量更新多商户表
UPDATE wechat_merchant_accounts 
SET enabled = $1, updated_at = NOW()
WHERE is_deleted = false
```

## ⚠️ 注意事项

1. **向后兼容性**：旧的单商户表暂时保留，不影响现有数据
2. **多商户优先级**：使用 `weight` 字段控制优先级，weight 越大优先级越高
3. **批量启用/禁用**：开关会影响所有商户账号，如需单独控制请使用商户管理页面
4. **随机金额配置**：确保 `payment_router_config` 表存在且结构正确

## 🚀 快速开始

### 现在就开始部署！

我已经为你准备好了所有需要的文件和脚本：

1. **📖 详细部署指南**
   - 文件：`DEPLOYMENT_STEPS.md`
   - 包含完整的部署步骤、测试方法、问题排查

2. **🔧 数据库优化脚本**
   - 文件：`scripts/optimize_payment_config.sh`
   - 一键执行数据库优化

3. **🔍 随机金额检查脚本**
   - 文件：`scripts/check_random_amount.sh`
   - 专门检查和修复随机金额配置

4. **🌐 前端API测试指南**
   - 文件：`scripts/test_frontend_api.md`
   - 帮助你排查前端问题

### 立即执行的3个步骤

```bash
# 步骤1: 上传优化脚本到服务器
scp scripts/optimize_payment_config.sh root@你的服务器IP:/tmp/

# 步骤2: 在服务器上执行优化
ssh root@你的服务器IP
chmod +x /tmp/optimize_payment_config.sh
bash /tmp/optimize_payment_config.sh

# 步骤3: 上传并重启服务
# 上传修改后的代码文件
scp tenant-backend/internal/tenant/service/payment_config_service.go root@你的服务器IP:/path/to/tenant-backend/internal/tenant/service/
# 重新编译并重启
cd /path/to/tenant-backend && go build -o tenant-backend ./cmd/server
systemctl restart tenant-backend
```

## 📞 问题反馈

如果遇到问题，请提供：
1. 错误日志（最近100行）
2. 数据库配置查询结果
3. 前端 Network 请求截图
4. 具体的错误现象描述
