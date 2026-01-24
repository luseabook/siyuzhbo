# 小程序支付失败排查 - 直接执行命令

## 第一步：连接到服务器

```bash
# 使用SSH连接到你的服务器
ssh root@你的服务器IP
# 或者使用你的服务器管理工具（宝塔、堡塔等）的终端
```

## 第二步：查看支付错误日志（最重要）

### 命令1：查看最近的支付错误（最常用）
```bash
tail -n 500 /www/wwwlogs/tenant-backend.log | grep -i "error" | grep -i "payment\|支付\|huifu\|wechat"
```

### 命令2：实时监控支付日志
```bash
tail -f /www/wwwlogs/tenant-backend.log | grep -i "payment\|支付"
```
**说明**：这个命令会持续显示新的日志，按 `Ctrl+C` 停止

### 命令3：查看特定订单的日志
```bash
# 替换 "订单号" 为实际的订单号
grep "订单号" /www/wwwlogs/tenant-backend.log
```

### 命令4：查看汇付支付的日志
```bash
tail -n 200 /www/wwwlogs/tenant-backend.log | grep -i "huifu\|汇付"
```

### 命令5：查看微信支付的日志
```bash
tail -n 200 /www/wwwlogs/tenant-backend.log | grep -i "wechat\|微信"
```

## 第三步：检查数据库配置

### 连接数据库
```bash
# 使用配置文件中的数据库信息
psql -h pgm-bp1srt41c0ppoe1kqo.pg.rds.aliyuncs.com -U live_user -d live_commerce
# 输入密码: ***REMOVED***
```

### 执行检查SQL（连接数据库后执行）

**重要：将下面所有的 `tenant_xxx` 替换为你的实际租户schema**
例如：`tenant_4a77e4f78bac30fe161dcb2d50936567`

```sql
-- 1. 检查支付配置
SELECT id, payment_type, enabled, created_at 
FROM tenant_xxx.payment_configs;

-- 2. 检查微信商户账号
SELECT id, name, mch_id, app_id, enabled, priority 
FROM tenant_xxx.wechat_merchant_accounts 
WHERE enabled = true;

-- 3. 检查汇付商户账号
SELECT id, name, huifu_id, sub_appid, enabled, priority 
FROM tenant_xxx.huifu_merchant_accounts 
WHERE enabled = true;

-- 4. 查看最近的支付记录
SELECT 
    pr.id,
    pr.order_no,
    pr.amount,
    pr.status,
    pr.payment_method,
    pr.error_message,
    pr.created_at,
    o.status as order_status
FROM tenant_xxx.payment_records pr
LEFT JOIN tenant_xxx.orders o ON pr.order_id = o.id
ORDER BY pr.created_at DESC
LIMIT 10;

-- 5. 查看失败的支付
SELECT 
    pr.order_no,
    pr.amount,
    pr.status,
    pr.error_message,
    pr.created_at
FROM tenant_xxx.payment_records pr
WHERE pr.status = 'failed'
ORDER BY pr.created_at DESC
LIMIT 10;

-- 6. 查看待支付订单
SELECT id, order_no, total_amount, status, created_at 
FROM tenant_xxx.orders 
WHERE status = 'pending' 
ORDER BY created_at DESC 
LIMIT 10;

-- 7. 查看特定订单（替换订单号）
SELECT 
    o.id, o.order_no, o.status, o.total_amount,
    pr.status as payment_status, pr.error_message
FROM tenant_xxx.orders o
LEFT JOIN tenant_xxx.payment_records pr ON o.id = pr.order_id
WHERE o.order_no = '替换为实际订单号';

-- 退出数据库
\q
```

## 第四步：根据错误信息排查

### 错误类型1：日志中显示 "payment not enabled"
**原因**：支付配置未启用

**解决**：
```sql
-- 检查配置
SELECT * FROM tenant_xxx.payment_configs;

-- 如果没有配置或未启用，需要在管理后台配置支付信息
```

### 错误类型2：日志中显示 "merchant not found"
**原因**：没有可用的商户账号

**解决**：
```sql
-- 检查商户账号
SELECT * FROM tenant_xxx.wechat_merchant_accounts WHERE enabled = true;
SELECT * FROM tenant_xxx.huifu_merchant_accounts WHERE enabled = true;

-- 如果没有启用的商户账号，需要在管理后台添加并启用
```

### 错误类型3：日志中显示 "signature failed" 或 "签名错误"
**原因**：证书或密钥配置错误

**解决**：
- 检查私钥格式是否正确
- 检查证书序列号是否匹配
- 重新配置证书和密钥

### 错误类型4：日志中显示 "openid is empty"
**原因**：用户OpenID未获取

**解决**：
```sql
-- 检查用户OpenID
SELECT id, openid, nickname FROM tenant_xxx.members WHERE id = '用户ID';

-- 如果OpenID为空，需要用户重新登录授权
```

### 错误类型5：日志中显示 "timeout" 或 "connection refused"
**原因**：网络连接问题

**解决**：
```bash
# 测试网络连接
curl -v https://api.mch.weixin.qq.com/v3/certificates
curl -v https://api.huifu.com

# 检查防火墙规则
```

## 第五步：Docker环境特殊说明

如果你的服务是用Docker部署的：

```bash
# 1. 查看容器名称
docker ps | grep tenant

# 2. 查看容器日志
docker logs -f tenant-backend

# 3. 进入容器查看日志文件
docker exec -it tenant-backend bash
tail -f /www/wwwlogs/tenant-backend.log
```

## 快速诊断流程图

```
1. 先看日志有没有错误
   ↓
   tail -n 500 /www/wwwlogs/tenant-backend.log | grep -i "error.*payment"
   
2. 如果有错误，看错误类型
   ↓
   - "payment not enabled" → 检查支付配置
   - "merchant not found" → 检查商户账号
   - "signature failed" → 检查证书密钥
   - "openid is empty" → 检查用户授权
   - "timeout" → 检查网络连接
   
3. 检查数据库配置
   ↓
   连接数据库执行上面的SQL查询
   
4. 根据结果修复问题
```

## 常用命令速查表

```bash
# 查看最近500行日志中的支付错误
tail -n 500 /www/wwwlogs/tenant-backend.log | grep -i "error.*payment"

# 实时监控支付日志
tail -f /www/wwwlogs/tenant-backend.log | grep -i payment

# 查看特定订单
grep "订单号" /www/wwwlogs/tenant-backend.log

# 查看汇付支付日志
grep -i huifu /www/wwwlogs/tenant-backend.log | tail -n 50

# 查看微信支付日志
grep -i wechat /www/wwwlogs/tenant-backend.log | tail -n 50

# 统计支付错误数量
grep -i "error.*payment" /www/wwwlogs/tenant-backend.log | wc -l

# 查看最近1小时的日志
find /www/wwwlogs -name "tenant-backend.log" -mmin -60 -exec tail -n 500 {} \;
```

## 需要提供的信息

如果你需要我帮你分析，请提供：

1. **错误日志**（执行上面的命令1的结果）
2. **订单号**（如果有具体失败的订单）
3. **租户ID**（从配置文件中获取）
4. **失败时间**（大概什么时候开始失败的）
5. **小程序端的错误提示**（用户看到的错误信息）

## 提示

- 所有命令都是在服务器上直接执行，不需要上传文件
- 如果日志文件路径不是 `/www/wwwlogs/tenant-backend.log`，请根据实际路径修改
- 租户schema格式是 `tenant_` + 租户ID，例如 `tenant_4a77e4f78bac30fe161dcb2d50936567`
- 按 `Ctrl+C` 可以停止正在运行的命令
