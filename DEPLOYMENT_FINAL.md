# 最终部署包

## 修复内容

### 1. 配置自动保存
- 修改了 `PaymentConfig.vue` 中的 `handleRouterConfigUpdate()` 函数
- 现在配置更改时会立即调用 `updateRouterConfig()` API 保存到后端
- 包括：微信多商户开关、汇付多商户开关、随机金额配置、风控配置

### 2. 修复 vite.svg 404 错误
- 从 `index.html` 中移除了 vite.svg 引用
- 避免生产环境中的 404 错误

## 部署文件

### 前端
**文件**: `frontend/tenant-web/tenant-web-final.zip`

**部署步骤**:
```bash
# 1. 上传到服务器
scp frontend/tenant-web/tenant-web-final.zip user@server:/tmp/

# 2. 在服务器上解压
cd /www/wwwroot/zs.hezechenxiu.cn
rm -rf *
unzip /tmp/tenant-web-final.zip
```

### 后端
**文件**: `tenant-backend/tenant-backend-linux`

**部署步骤**:
```bash
# 1. 上传到服务器
scp tenant-backend/tenant-backend-linux user@server:/tmp/

# 2. 在服务器上替换
systemctl stop tenant-backend
cp /tmp/tenant-backend-linux /www/server/tenant-backend/tenant-backend
chmod +x /www/server/tenant-backend/tenant-backend
systemctl start tenant-backend
```

## 测试验证

部署后请测试：

1. **配置持久化测试**:
   - 打开支付配置页面
   - 切换"微信多商户"开关
   - 刷新页面，确认开关状态保持
   - 切换"汇付多商户"开关
   - 刷新页面，确认开关状态保持
   - 修改风控配置（自动禁用、冷却时间等）
   - 刷新页面，确认配置保持

2. **随机金额测试**:
   - 开启随机金额
   - 设置最小值和最大值
   - 刷新页面，确认配置保持

3. **浏览器控制台检查**:
   - 打开浏览器开发者工具 (F12)
   - 切换到 Console 标签
   - 确认没有 vite.svg 404 错误
   - 切换到 Network 标签
   - 修改配置时，确认有 PUT 请求到 `/operator/payment/router/config`

## 技术细节

### 前端修改
- `PaymentConfig.vue` 的 `handleRouterConfigUpdate()` 现在会：
  1. 更新本地状态 `Object.assign(routerConfig.value, config)`
  2. 立即调用 `await updateRouterConfig(routerConfig.value)` 保存到后端
  3. 如果保存失败，显示错误提示并重新加载配置

### 后端 API
- `PUT /operator/payment/router/config` 接受部分更新
- 使用增量更新策略，只更新提供的字段
- 支持的字段包括：
  - `wechat_multi_enabled`: 微信多商户开关
  - `huifu_multi_enabled`: 汇付多商户开关
  - `random_amount_enabled`: 随机金额开关
  - `random_amount_min/max`: 随机金额范围
  - `auto_disable_enabled`: 自动禁用开关
  - `cooldown_enabled`: 冷却时间开关
  - 等等...

## 注意事项

1. 部署前请备份当前运行的文件
2. 建议在低峰期部署
3. 部署后立即进行功能测试
4. 如有问题，可以快速回滚到备份版本
