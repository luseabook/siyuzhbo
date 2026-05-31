# 前端API测试指南

## 问题：开关不持久化的原因分析

当你在管理后台开启开关后保存，刷新页面又变成关闭状态，可能的原因有：

1. **前端保存时未发送正确参数**
2. **前端读取时使用了错误的字段**
3. **后端保存逻辑有问题**
4. **数据库事务未提交**

## 🔍 如何排查

### 方法1: 使用浏览器开发者工具

#### 步骤1: 打开开发者工具
1. 在管理后台页面按 `F12` 打开开发者工具
2. 切换到 **Network（网络）** 标签
3. 勾选 **Preserve log（保留日志）** 选项

#### 步骤2: 测试保存操作
1. 在支付配置页面，开启"微信多商户"开关
2. 点击"保存"按钮
3. 在Network标签中找到保存请求（通常是 `PUT` 或 `POST` 请求）

#### 步骤3: 检查请求内容
点击该请求，查看：

**Request URL（请求地址）：**
```
PUT /api/v1/operator/payment/config/wechat
或
PUT /api/v1/operator/payment/router/config
```

**Request Payload（请求数据）：**
```json
{
  "enabled": true
}
```
或者对于路由配置：
```json
{
  "wechat_multi_enabled": true,
  "huifu_multi_enabled": true,
  "random_amount_enabled": true,
  "random_amount_min": 1,
  "random_amount_max": 50,
  "random_amount_mode": "reduce"
}
```

**Response（响应）：**
```json
{
  "code": 0,
  "message": "success",
  "data": { ... }
}
```

#### 步骤4: 测试读取操作
1. 刷新页面
2. 在Network标签中找到读取配置的请求（通常是 `GET` 请求）

**Request URL：**
```
GET /api/v1/operator/payment/config
或
GET /api/v1/operator/payment/router/config
```

**Response（响应）：**
检查返回的数据中 `enabled` 或 `wechat_multi_enabled` 字段的值

### 方法2: 使用curl命令测试API

#### 测试1: 获取当前配置

```bash
# 替换 YOUR_TOKEN 为你的登录token
curl -X GET 'http://你的域名/api/v1/operator/payment/config' \
  -H 'Authorization: Bearer YOUR_TOKEN' \
  -H 'Content-Type: application/json'
```

#### 测试2: 更新微信配置

```bash
# 开启微信支付
curl -X PUT 'http://你的域名/api/v1/operator/payment/config/wechat' \
  -H 'Authorization: Bearer YOUR_TOKEN' \
  -H 'Content-Type: application/json' \
  -d '{
    "enabled": true
  }'
```

#### 测试3: 更新路由配置

```bash
# 开启随机金额
curl -X PUT 'http://你的域名/api/v1/operator/payment/router/config' \
  -H 'Authorization: Bearer YOUR_TOKEN' \
  -H 'Content-Type: application/json' \
  -d '{
    "random_amount_enabled": true,
    "random_amount_min": 1,
    "random_amount_max": 50,
    "random_amount_mode": "reduce"
  }'
```

#### 测试4: 再次获取配置验证

```bash
curl -X GET 'http://你的域名/api/v1/operator/payment/config' \
  -H 'Authorization: Bearer YOUR_TOKEN' \
  -H 'Content-Type: application/json'
```

## 🐛 常见问题和解决方案

### 问题1: 前端发送的字段名不对

**症状：** 后端日志显示收到了请求，但字段值为空或默认值

**解决方案：**
检查前端代码，确保字段名与后端期望的一致：

后端期望的字段名（Go struct tags）：
```go
type WechatPayConfig struct {
    Enabled bool `json:"enabled"`
}

type UpdateRouterConfigRequest struct {
    RandomAmountEnabled *bool   `json:"random_amount_enabled"`
    RandomAmountMin     *int    `json:"random_amount_min"`
    RandomAmountMax     *int    `json:"random_amount_max"`
    RandomAmountMode    *string `json:"random_amount_mode"`
    WechatMultiEnabled  *bool   `json:"wechat_multi_enabled"`
    HuifuMultiEnabled   *bool   `json:"huifu_multi_enabled"`
}
```

### 问题2: 前端读取了错误的字段

**症状：** 保存成功，但刷新后显示错误的值

**解决方案：**
检查前端读取配置的代码，确保：
1. 读取的API端点正确
2. 解析的字段名正确
3. 没有使用缓存的旧数据

### 问题3: 后端更新逻辑有问题

**症状：** 前端发送了正确的数据，但数据库中的值没有更新

**解决方案：**
查看后端日志：
```bash
tail -n 200 /www/wwwlogs/tenant-backend.log | grep -i "UpdateWechatConfig\|UpdateRouterConfig"
```

检查是否有错误信息，如：
- `failed to update`
- `no rows affected`
- `transaction rollback`

### 问题4: 数据库事务未提交

**症状：** 后端日志显示更新成功，但数据库中查询不到新值

**解决方案：**
检查数据库连接配置，确保：
1. 没有使用只读事务
2. 事务自动提交已启用
3. 没有未处理的错误导致回滚

## 📝 调试检查清单

使用这个清单逐项排查：

- [ ] 浏览器Network显示保存请求成功（200 OK）
- [ ] 请求Payload包含正确的字段和值
- [ ] 响应数据显示更新成功
- [ ] 后端日志显示收到更新请求
- [ ] 后端日志显示更新成功（rows_affected > 0）
- [ ] 数据库中直接查询显示新值
- [ ] 刷新页面后GET请求返回新值
- [ ] 前端正确解析和显示新值

## 🔧 快速修复脚本

如果确认是前端问题，可以先用这个脚本手动修复数据库：

```bash
#!/bin/bash
# 手动启用所有支付配置

export DB_HOST="your-db-host"
export DB_USER="live_user"
export DB_NAME="live_commerce"
export DB_PASSWORD="***REMOVED***"
export TENANT_ID="your_tenant_id"
export PGPASSWORD="$DB_PASSWORD"

psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SET search_path TO tenant_${TENANT_ID};

-- 启用所有微信商户
UPDATE wechat_merchant_accounts 
SET enabled = true, updated_at = NOW()
WHERE is_deleted = false;

-- 启用所有汇付商户
UPDATE huifu_merchant_accounts 
SET enabled = true, updated_at = NOW()
WHERE is_deleted = false;

-- 启用路由配置
UPDATE payment_router_config
SET wechat_multi_enabled = true,
    huifu_multi_enabled = true,
    random_amount_enabled = true,
    random_amount_min = 1,
    random_amount_max = 50,
    random_amount_mode = 'reduce',
    updated_at = NOW();

-- 验证
SELECT 'WeChat Merchants:' as info, COUNT(*) as total, SUM(CASE WHEN enabled THEN 1 ELSE 0 END) as enabled
FROM wechat_merchant_accounts WHERE is_deleted = false
UNION ALL
SELECT 'Router Config:', 
    CASE WHEN wechat_multi_enabled THEN 1 ELSE 0 END,
    CASE WHEN random_amount_enabled THEN 1 ELSE 0 END
FROM payment_router_config;
EOF

unset PGPASSWORD

echo "配置已手动启用，请刷新管理后台查看"
```

保存为 `fix_payment_config.sh`，然后执行：
```bash
chmod +x fix_payment_config.sh
./fix_payment_config.sh
```

## 📞 需要前端代码？

如果需要修改前端代码，请提供：
1. 前端框架（Vue/React/Angular）
2. 支付配置页面的代码文件路径
3. API调用的代码位置

我可以帮你检查和修复前端代码。
