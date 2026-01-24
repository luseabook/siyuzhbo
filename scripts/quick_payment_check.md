# 小程序支付失败快速排查指南

## 第一步：确认问题现象

请提供以下信息：
- [ ] 订单号
- [ ] 租户ID
- [ ] 失败时间
- [ ] 小程序端显示的错误信息
- [ ] 是否所有用户都失败，还是个别用户

## 第二步：检查服务器日志

### 方法1：使用PowerShell脚本（推荐）

```powershell
# 查看最近24小时的支付错误
.\scripts\query_payment_logs.ps1

# 查看特定订单的日志
.\scripts\query_payment_logs.ps1 -OrderNo "订单号"

# 查看特定租户的日志
.\scripts\query_payment_logs.ps1 -TenantID "租户ID"
```

### 方法2：直接查看日志文件

**Linux服务器:**
```bash
# 查看最近的支付错误
tail -n 500 /www/wwwlogs/tenant-backend.log | grep -i "error.*payment\|支付.*失败"

# 实时监控支付日志
tail -f /www/wwwlogs/tenant-backend.log | grep -i "payment\|支付"

# 查看特定订单的日志
grep "订单号" /www/wwwlogs/tenant-backend.log
```

**Windows本地:**
```powershell
# 如果日志在本地
Get-Content "日志文件路径" | Select-String -Pattern "payment|支付" | Select-Object -Last 50
```

## 第三步：检查数据库配置

```powershell
# 使用脚本检查
.\scripts\check_payment_status.ps1 -TenantID "租户ID" -OrderNo "订单号"
```

或手动连接数据库：

```bash
psql -h pgm-bp1srt41c0ppoe1kqo.pg.rds.aliyuncs.com -U live_user -d live_commerce
```

然后执行：

```sql
-- 替换 tenant_xxx 为实际的租户schema
\i scripts/check_payment_config.sql
```

## 第四步：根据错误类型排查

### 错误1: "payment not enabled" 或 "支付配置未找到"

**原因**: 支付配置未启用或不存在

**解决方案**:
```sql
-- 检查配置
SELECT * FROM tenant_xxx.payment_configs;

-- 如果没有配置，需要创建
INSERT INTO tenant_xxx.payment_configs (payment_type, enabled, config_data)
VALUES ('wechat', true, '{"app_id":"xxx","mch_id":"xxx"}');
```

### 错误2: "merchant not found" 或 "商户账号未找到"

**原因**: 没有可用的商户账号

**解决方案**:
```sql
-- 检查商户账号
SELECT * FROM tenant_xxx.wechat_merchant_accounts WHERE enabled = true;
SELECT * FROM tenant_xxx.huifu_merchant_accounts WHERE enabled = true;

-- 确保至少有一个启用的商户账号
UPDATE tenant_xxx.wechat_merchant_accounts 
SET enabled = true 
WHERE id = '商户ID';
```

### 错误3: "signature failed" 或 "签名错误"

**原因**: 证书或密钥配置错误

**解决方案**:
1. 检查私钥格式是否正确（PEM格式）
2. 检查证书序列号是否匹配
3. 重新下载并配置证书

```sql
-- 检查证书配置
SELECT id, name, mch_id, serial_no 
FROM tenant_xxx.wechat_merchant_accounts 
WHERE enabled = true;
```

### 错误4: "openid is empty" 或 "OpenID为空"

**原因**: 用户OpenID未获取或为空

**解决方案**:
```sql
-- 检查用户OpenID
SELECT id, openid, nickname 
FROM tenant_xxx.members 
WHERE id = '用户ID';

-- 如果OpenID为空，需要用户重新授权登录
```

### 错误5: "order already paid" 或 "订单已支付"

**原因**: 订单状态不是待支付

**解决方案**:
```sql
-- 检查订单状态
SELECT id, order_no, status, paid_amount 
FROM tenant_xxx.orders 
WHERE order_no = '订单号';

-- 如果状态错误，可能是重复支付或状态异常
```

### 错误6: 网络超时或连接失败

**原因**: 服务器无法连接到支付接口

**解决方案**:
```bash
# 测试网络连接
curl -v https://api.mch.weixin.qq.com/v3/certificates
curl -v https://api.huifu.com

# 检查防火墙规则
# 检查DNS解析
```

## 第五步：查看支付流程日志

完整的支付流程应该包含以下日志：

```
1. CreatePayment called - 开始创建支付
2. Order found - 找到订单
3. Huifu/WeChat config valid - 配置验证通过
4. Payment record created - 创建支付记录
5. Merchant selected - 选择商户（多商户模式）
6. JsPay request built - 构建支付请求
7. Calling Huifu/WeChat API - 调用支付接口
8. Payment created - 支付创建成功
```

如果在某个步骤中断，说明该步骤出现问题。

## 第六步：测试支付接口

### 测试汇付支付

```bash
# 查看汇付支付日志
grep -i "huifu\|汇付" /www/wwwlogs/tenant-backend.log | tail -n 50
```

关键日志字段：
- `sys_id`: 系统ID
- `huifu_id`: 汇付商户号
- `sub_appid`: 小程序AppID
- `resp_code`: 响应码（0000表示成功）
- `trans_stat`: 交易状态（S表示成功）

### 测试微信支付

```bash
# 查看微信支付日志
grep -i "wechat\|微信" /www/wwwlogs/tenant-backend.log | tail -n 50
```

关键日志字段：
- `app_id`: 应用ID
- `mch_id`: 商户号
- `prepay_id`: 预支付ID
- `return_code`: 返回码（SUCCESS表示成功）

## 第七步：联系技术支持

如果以上步骤无法解决问题，请收集以下信息并联系技术支持：

1. **错误日志** (最近1小时的支付相关日志)
   ```bash
   tail -n 1000 /www/wwwlogs/tenant-backend.log | grep -i payment > payment_error.log
   ```

2. **数据库状态**
   ```sql
   -- 执行 check_payment_config.sql 的结果
   ```

3. **订单信息**
   - 订单号
   - 租户ID
   - 用户ID
   - 订单金额
   - 创建时间

4. **小程序端错误**
   - 错误提示截图
   - 控制台错误信息

5. **环境信息**
   - 服务器IP
   - 部署方式（Docker/直接部署）
   - 数据库版本
   - Go版本

## 常用命令速查

```bash
# 查看最近的支付错误
tail -n 500 /www/wwwlogs/tenant-backend.log | grep -i "error.*payment"

# 实时监控支付日志
tail -f /www/wwwlogs/tenant-backend.log | grep -i payment

# 查看特定订单
grep "订单号" /www/wwwlogs/tenant-backend.log

# 查看汇付支付
grep -i huifu /www/wwwlogs/tenant-backend.log | tail -n 50

# 查看微信支付
grep -i wechat /www/wwwlogs/tenant-backend.log | tail -n 50

# 统计支付错误数量
grep -i "error.*payment" /www/wwwlogs/tenant-backend.log | wc -l

# 查看最近1小时的日志
find /www/wwwlogs -name "tenant-backend.log" -mmin -60 -exec tail -n 500 {} \;
```

## 预防措施

1. **定期检查支付配置**
   - 每周检查商户账号状态
   - 确认证书未过期
   - 验证密钥配置正确

2. **监控支付成功率**
   ```sql
   -- 查看今日支付成功率
   SELECT 
       COUNT(*) as total,
       SUM(CASE WHEN status = 'success' THEN 1 ELSE 0 END) as success,
       SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END) as failed,
       ROUND(SUM(CASE WHEN status = 'success' THEN 1 ELSE 0 END)::numeric / COUNT(*) * 100, 2) as success_rate
   FROM tenant_xxx.payment_records
   WHERE created_at >= CURRENT_DATE;
   ```

3. **设置告警**
   - 支付失败率超过5%时告警
   - 商户账号余额不足时告警
   - 证书即将过期时告警

4. **备份配置**
   - 定期备份支付配置
   - 保存证书和密钥的副本
   - 记录商户账号信息
