# 小程序支付失败排查指南

## 快速诊断步骤

### 1. 查看服务器日志

#### Windows 本地开发环境
```powershell
# 查询最近24小时的支付错误日志
.\scripts\query_payment_logs.ps1

# 查询特定订单的日志
.\scripts\query_payment_logs.ps1 -OrderNo "订单号"

# 查询特定租户的日志
.\scripts\query_payment_logs.ps1 -TenantID "租户ID"

# 查询最近1小时的日志
.\scripts\query_payment_logs.ps1 -Hours 1
```

#### Linux 服务器环境
```bash
# 实时查看支付相关日志
tail -f /www/wwwlogs/tenant-backend.log | grep -i "payment\|支付"

# 查看最近的支付错误
tail -n 1000 /www/wwwlogs/tenant-backend.log | grep -i "error.*payment\|支付.*失败"

# 查看特定订单的日志
grep "订单号" /www/wwwlogs/tenant-backend.log

# 查看汇付支付相关日志
grep -i "huifu\|汇付" /www/wwwlogs/tenant-backend.log | tail -n 50
```

### 2. 检查数据库配置

```bash
# 连接数据库
psql -h pgm-bp1srt41c0ppoe1kqo.pg.rds.aliyuncs.com -U live_user -d live_commerce

# 执行检查脚本（将 tenant_xxx 替换为实际租户schema）
\i scripts/check_payment_config.sql
```

### 3. 常见支付失败原因及解决方案

#### 3.1 支付配置未启用
**症状**: 日志显示 "payment not enabled" 或 "支付配置未找到"

**检查**:
```sql
SELECT * FROM tenant_xxx.payment_configs WHERE enabled = true;
```

**解决**:
- 确保 payment_configs 表中有启用的配置
- 检查 wechat 或 huifu 配置是否完整

#### 3.2 商户号配置错误
**症状**: 日志显示 "merchant not found" 或 API 返回商户号错误

**检查**:
```sql
-- 检查微信商户账号
SELECT * FROM tenant_xxx.wechat_merchant_accounts WHERE enabled = true;

-- 检查汇付商户账号
SELECT * FROM tenant_xxx.huifu_merchant_accounts WHERE enabled = true;
```

**解决**:
- 确认 mch_id / huifu_id 正确
- 确认 app_id / sub_appid 正确
- 确认商户账号已启用 (enabled = true)

#### 3.3 证书或密钥配置错误
**症状**: 日志显示 "signature failed" 或 "签名错误"

**检查**:
- 微信支付: private_key, api_key_v3, serial_no
- 汇付支付: private_key, public_key

**解决**:
- 重新下载并配置证书
- 确认密钥格式正确（PEM格式）
- 检查证书序列号是否匹配

#### 3.4 OpenID 获取失败
**症状**: 日志显示 "openid is empty" 或小程序无法获取用户信息

**检查**:
```sql
SELECT id, openid, nickname FROM tenant_xxx.members WHERE id = '用户ID';
```

**解决**:
- 确认小程序已正确调用 wx.login() 获取 code
- 确认后端已调用 code2session 接口
- 检查小程序 AppID 和 AppSecret 配置

#### 3.5 网络连接问题
**症状**: 日志显示 "timeout" 或 "connection refused"

**检查**:
```bash
# 测试微信支付API连接
curl -v https://api.mch.weixin.qq.com/v3/certificates

# 测试汇付API连接
curl -v https://api.huifu.com
```

**解决**:
- 检查服务器网络配置
- 确认防火墙规则
- 检查 DNS 解析

#### 3.6 订单状态异常
**症状**: 日志显示 "order already paid" 或 "order not found"

**检查**:
```sql
SELECT id, order_no, status, paid_amount 
FROM tenant_xxx.orders 
WHERE order_no = '订单号';
```

**解决**:
- 确认订单状态为 'pending'
- 检查是否重复支付
- 确认订单未过期

### 4. 日志关键字段说明

#### 支付创建日志
```json
{
  "timestamp": "2024-01-24T10:30:00Z",
  "level": "info",
  "message": "CreatePayment called",
  "tenant_id": "租户ID",
  "order_id": "订单ID",
  "order_no": "订单号",
  "open_id": "用户OpenID"
}
```

#### 支付成功日志
```json
{
  "timestamp": "2024-01-24T10:30:05Z",
  "level": "info",
  "message": "Payment created",
  "tenant_id": "租户ID",
  "order_id": "订单ID",
  "payment_id": "支付记录ID",
  "merchant_id": "商户账号ID"
}
```

#### 支付失败日志
```json
{
  "timestamp": "2024-01-24T10:30:05Z",
  "level": "error",
  "message": "Failed to create payment",
  "tenant_id": "租户ID",
  "order_id": "订单ID",
  "error": "具体错误信息"
}
```

### 5. 支付流程追踪

完整的支付流程日志应包含以下步骤：

1. **CreatePayment called** - 开始创建支付
2. **Order found** - 找到订单
3. **Huifu/WeChat config valid** - 配置验证通过
4. **Random cents applied** (可选) - 应用随机零头
5. **Payment record created** - 创建支付记录
6. **Merchant selected** (多商户模式) - 选择商户
7. **JsPay request built** - 构建支付请求
8. **Calling Huifu/WeChat API** - 调用支付接口
9. **Payment created** - 支付创建成功

如果在任何步骤失败，会有对应的错误日志。

### 6. 实时监控命令

```bash
# 监控所有支付相关日志
tail -f /www/wwwlogs/tenant-backend.log | grep --color=auto -i "payment\|支付"

# 只监控错误日志
tail -f /www/wwwlogs/tenant-backend.log | grep --color=auto -i "error.*payment\|支付.*失败"

# 监控特定租户的支付日志
tail -f /www/wwwlogs/tenant-backend.log | grep "tenant_id.*租户ID" | grep -i payment
```

### 7. Docker 环境日志查看

```bash
# 查看容器日志
docker logs -f tenant-backend

# 进入容器查看日志文件
docker exec -it tenant-backend bash
tail -f /www/wwwlogs/tenant-backend.log
```

### 8. 联系支持

如果以上步骤无法解决问题，请收集以下信息：

1. 完整的错误日志（包含时间戳）
2. 订单号和租户ID
3. 支付配置截图（隐藏敏感信息）
4. 数据库检查结果
5. 小程序端的错误信息

## 代码中的日志位置

支付相关的日志主要在以下文件中：

- `tenant-backend/internal/tenant/service/payment_service.go` - 支付服务主逻辑
- `tenant-backend/internal/tenant/service/payment_callback_service.go` - 支付回调处理
- `tenant-backend/pkg/payment/huifu_client.go` - 汇付支付客户端
- `tenant-backend/pkg/payment/wechat_client.go` - 微信支付客户端

所有日志都使用结构化日志格式（JSON），便于查询和分析。
