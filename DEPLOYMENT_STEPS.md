# 支付系统优化 - 部署步骤

## 📋 当前状态

✅ **代码已修改完成**
- **后端**: `tenant-backend/internal/tenant/service/payment_config_service.go` - 已优化为多商户模式
- **前端**: `frontend/tenant-web/src/views/settings/PaymentConfig.vue` - 已移除单商户tab
- 移除了单商户表依赖，统一使用多商户表

⏳ **待执行操作**
- 上传修改后的代码到服务器
- 构建和部署前端
- 执行数据库优化脚本
- 重启服务
- 测试功能

---

## 🚀 部署步骤

### 步骤1: 上传修改后的后端代码

```bash
# 在本地执行，上传修改后的文件到服务器
scp tenant-backend/internal/tenant/service/payment_config_service.go root@你的服务器IP:/path/to/tenant-backend/internal/tenant/service/

# 或者如果使用Git
cd tenant-backend
git add internal/tenant/service/payment_config_service.go
git commit -m "优化支付配置：移除单商户，统一使用多商户表"
git push

# 在服务器上拉取最新代码
ssh root@你的服务器IP
cd /path/to/tenant-backend
git pull
```

### 步骤2: 构建和部署前端

```bash
# 在本地构建前端
cd frontend/tenant-web
npm install  # 如果需要
npm run build

# 上传到服务器
scp -r dist/* root@你的服务器IP:/path/to/web/root/

# 或使用rsync
rsync -avz --delete dist/ root@你的服务器IP:/path/to/web/root/
```

**前端改动说明：**
- ✅ 移除了"支付宝（单商户）"tab
- ✅ 移除了"汇付天下（单商户）"tab  
- ✅ 简化为只有"微信支付"和"汇付天下"两个多商户tab
- ✅ 删除了旧的 `payment.vue` 文件
- 以当前支付配置页面为准，不再依赖已清理的历史汇总文档。

### 步骤3: 重新编译后端服务

```bash
# 在服务器上执行
cd /path/to/tenant-backend
go build -o tenant-backend ./cmd/tenant
```

### 步骤4: 上传并执行数据库优化脚本

```bash
# 在本地上传脚本
scp scripts/optimize_payment_config.sh root@你的服务器IP:/tmp/

# 在服务器上执行
ssh root@你的服务器IP
chmod +x /tmp/optimize_payment_config.sh
bash /tmp/optimize_payment_config.sh
```

**脚本会执行以下操作：**
1. 备份旧的单商户配置表
2. 启用所有多商户账号
3. 确保路由配置存在且正确
4. 显示验证结果

### 步骤5: 重启服务

```bash
# 如果使用systemd
systemctl restart tenant-backend

# 如果使用Docker
docker restart tenant-backend

# 如果使用supervisor
supervisorctl restart tenant-backend
```

### 步骤6: 清除浏览器缓存

**重要！** 部署前端后，用户需要清除浏览器缓存才能看到新界面：
- 按 `Ctrl + F5` 强制刷新
- 或清除浏览器缓存后刷新

### 步骤7: 验证服务启动

```bash
# 查看服务状态
systemctl status tenant-backend

# 查看最新日志
tail -n 50 /www/wwwlogs/tenant-backend.log

# 确认没有错误
tail -n 100 /www/wwwlogs/tenant-backend.log | grep -i "error\|panic\|fatal"
```

### 步骤8: 验证前端界面

1. 打开管理后台
2. 进入"支付配置"页面
3. ✅ 确认只有2个tab：**微信支付** 和 **汇付天下**
4. ✅ 确认没有"支付宝"和单商户相关的tab
5. ✅ 确认页面加载正常，没有JavaScript错误

---

## ✅ 功能测试

### 测试1: 微信多商户开关持久化

1. 登录管理后台
2. 进入 **支付配置** 页面
3. 在"微信支付"tab中，找到商户列表
4. 切换某个商户的启用状态
5. **刷新页面**
6. ✅ 确认商户状态保持不变

**预期结果：** 商户启用状态应该保持，不会变回原状态

### 测试2: 汇付多商户开关持久化

1. 在支付配置页面
2. 切换到"汇付天下"tab
3. 切换某个商户的启用状态
4. **刷新页面**
5. ✅ 确认商户状态保持不变

### 测试3: 随机金额配置持久化

1. 在"微信支付"tab中
2. 找到 **随机金额配置** 部分
3. 开启随机金额
4. 设置最小值：1，最大值：50
5. 选择模式：减少
6. 点击"保存配置"
7. **刷新页面**
8. ✅ 确认所有设置都保持不变

**如果随机金额仍然不持久化，执行以下调试：**

```bash
# 手动设置随机金额配置
export DB_HOST="your-db-host"
export DB_USER="live_user"
export DB_NAME="live_commerce"
export DB_PASSWORD="***REMOVED***"
export TENANT_ID="your_tenant_id"
export PGPASSWORD="$DB_PASSWORD"

psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
UPDATE tenant_${TENANT_ID}.payment_router_config
SET random_amount_enabled = true,
    random_amount_min = 1,
    random_amount_max = 50,
    random_amount_mode = 'reduce',
    updated_at = NOW();

SELECT random_amount_enabled, random_amount_min, random_amount_max, random_amount_mode
FROM tenant_${TENANT_ID}.payment_router_config;
EOF
unset PGPASSWORD
```

### 测试4: 小程序支付流程

1. 打开小程序
2. 选择商品，加入购物车
3. 进入结算页面
4. 点击"微信支付"
5. ✅ 确认能正常拉起支付
6. 完成支付
7. ✅ 确认订单状态更新为"已支付"

---

## 🔍 问题排查

### 问题1: 前端显示旧界面

**症状：** 部署后仍然看到单商户tab

**解决方案：**
```bash
# 1. 确认前端文件已上传
ls -la /path/to/web/root/

# 2. 清除浏览器缓存
# 按 Ctrl + F5 强制刷新

# 3. 检查浏览器控制台是否有JavaScript错误
# 按 F12 打开开发者工具，查看Console标签

# 4. 如果使用了CDN或缓存，清除CDN缓存
```

### 问题2: 商户状态不持久化

**症状：** 切换商户启用状态后保存，刷新页面又变回原状态

**排查步骤：**

```bash
# 1. 查看数据库中的实际值
export DB_HOST="your-db-host"
export DB_USER="live_user"
export DB_NAME="live_commerce"
export DB_PASSWORD="***REMOVED***"
export TENANT_ID="your_tenant_id"
export PGPASSWORD="$DB_PASSWORD"

psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SET search_path TO tenant_${TENANT_ID};

-- 查看微信商户账号状态
SELECT id, name, mch_id, enabled FROM wechat_merchant_accounts WHERE is_deleted = false;

-- 查看路由配置
SELECT wechat_multi_enabled, huifu_multi_enabled FROM payment_router_config;
EOF
unset PGPASSWORD

# 2. 查看服务器日志中的更新记录
tail -n 200 /www/wwwlogs/tenant-backend.log | grep -i "merchant.*enabled\|router config"

# 3. 在浏览器开发者工具中查看Network请求
# - 打开F12开发者工具
# - 切换到Network标签
# - 切换商户状态
# - 查看请求的Payload和Response
```

### 问题3: 支付失败

**症状：** 小程序支付时提示失败

**排查步骤：**

```bash
# 1. 查看支付日志
tail -n 100 /www/wwwlogs/tenant-backend.log | grep -i "payment\|支付"

# 2. 查看最近的支付记录
export DB_HOST="your-db-host"
export DB_USER="live_user"
export DB_NAME="live_commerce"
export DB_PASSWORD="***REMOVED***"
export TENANT_ID="your_tenant_id"
export PGPASSWORD="$DB_PASSWORD"

psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SELECT order_no, amount, status, payment_method, created_at
FROM tenant_${TENANT_ID}.payment_records
ORDER BY created_at DESC LIMIT 5;
EOF
unset PGPASSWORD

# 3. 检查微信商户配置
export PGPASSWORD="$DB_PASSWORD"
psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SELECT 
    id, name, mch_id, app_id, enabled,
    CASE WHEN api_key IS NULL OR api_key = '' THEN 'MISSING' ELSE 'OK' END as api_key,
    CASE WHEN api_key_v3 IS NULL OR api_key_v3 = '' THEN 'MISSING' ELSE 'OK' END as api_key_v3,
    CASE WHEN serial_no IS NULL OR serial_no = '' THEN 'MISSING' ELSE 'OK' END as serial_no,
    CASE WHEN private_key IS NULL OR private_key = '' THEN 'MISSING' ELSE 'OK' END as private_key
FROM tenant_${TENANT_ID}.wechat_merchant_accounts
WHERE is_deleted = false;
EOF
unset PGPASSWORD
```

### 问题4: 随机金额不生效

**症状：** 开启随机金额后，支付金额没有变化

**排查步骤：**

```bash
# 1. 确认配置已保存
export DB_HOST="your-db-host"
export DB_USER="live_user"
export DB_NAME="live_commerce"
export DB_PASSWORD="***REMOVED***"
export TENANT_ID="your_tenant_id"
export PGPASSWORD="$DB_PASSWORD"

psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" -c "
SELECT random_amount_enabled, random_amount_min, random_amount_max, random_amount_mode
FROM tenant_${TENANT_ID}.payment_router_config;
"
unset PGPASSWORD

# 2. 查看日志中是否有随机金额计算
tail -f /www/wwwlogs/tenant-backend.log | grep -i "random"

# 3. 测试支付时观察日志
# 在另一个终端执行：
tail -f /www/wwwlogs/tenant-backend.log | grep -i "amount\|金额"
# 然后在小程序发起支付
```

---

## 📊 验证命令汇总

```bash
# 一键验证脚本
export DB_HOST="your-db-host"
export DB_USER="live_user"
export DB_NAME="live_commerce"
export DB_PASSWORD="***REMOVED***"
export TENANT_ID="your_tenant_id"
export PGPASSWORD="$DB_PASSWORD"

cat > /tmp/verify_payment.sql << EOF
SET search_path TO tenant_${TENANT_ID};

\echo '=== 1. 微信商户账号 ==='
SELECT id, name, mch_id, enabled, weight 
FROM wechat_merchant_accounts 
WHERE is_deleted = false
ORDER BY weight DESC, created_at ASC;

\echo ''
\echo '=== 2. 汇付商户账号 ==='
SELECT id, name, huifu_id, enabled, weight 
FROM huifu_merchant_accounts 
WHERE is_deleted = false
ORDER BY weight DESC, created_at ASC;

\echo ''
\echo '=== 3. 路由配置 ==='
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

\echo ''
\echo '=== 4. 最近5条支付记录 ==='
SELECT order_no, amount, status, payment_method, created_at
FROM payment_records
ORDER BY created_at DESC LIMIT 5;
EOF

psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" -f /tmp/verify_payment.sql

unset PGPASSWORD
```

---

## 📞 需要帮助？

如果遇到问题，请提供：

1. **错误日志**
   ```bash
   tail -n 100 /www/wwwlogs/tenant-backend.log
   ```

2. **数据库状态**
   ```bash
   # 运行上面的验证命令
   ```

3. **浏览器Network请求**
   - 打开F12开发者工具
   - 截图保存/更新配置的请求和响应

4. **具体操作步骤**
   - 描述你做了什么
   - 预期结果是什么
   - 实际结果是什么

---

## ✨ 优化效果

完成部署后，你将获得：

✅ **统一的多商户管理** - 不再有单商户和多商户的混淆
✅ **持久化的配置** - 开关状态正确保存和读取
✅ **更清晰的代码逻辑** - 移除了冗余的单商户表操作
✅ **更好的可维护性** - 只需维护一套多商户系统
✅ **简洁的前端界面** - 只有2个tab，界面更清爽
✅ **更好的用户体验** - 不会再混淆单商户和多商户配置

## 📚 相关文档

- `scripts/optimize_payment_config.sh` - 数据库优化脚本
- `scripts/check_random_amount.sh` - 随机金额检查脚本
- `scripts/test_frontend_api.md` - 前端API测试指南
