# 🚀 准备部署 - Ubuntu服务器

## ✅ 编译完成

### 后端程序（Linux）
- **文件**: `tenant-backend/tenant-backend-linux`
- **平台**: Linux (Ubuntu)
- **架构**: amd64
- **状态**: ✅ 已编译

### 前端压缩包
- **文件**: `frontend/tenant-web/tenant-web-optimized.zip`
- **内容**: 完整的前端文件（已移除单商户tab）
- **状态**: ✅ 已打包

### 数据库脚本
- **文件**: `scripts/optimize_payment_config.sh`
- **功能**: 数据库优化和配置
- **状态**: ✅ 已准备

## 🎯 两种部署方式

### 方式1: 快速部署（推荐）

使用自动化脚本一键部署：

```bash
# 1. 编辑配置
nano scripts/quick_deploy.sh

# 修改这些变量：
SERVER_IP="你的服务器IP"              # 例如: 47.98.123.45
BACKEND_PATH="/www/wwwroot/tenant-backend"  # 后端程序路径
FRONTEND_PATH="/www/wwwroot/tenant-web"     # 前端文件路径
SERVICE_NAME="tenant-backend"               # 服务名称

# 2. 执行部署
cd scripts
bash quick_deploy.sh
```

脚本会自动完成：
- ✅ 上传所有文件
- ✅ 执行数据库优化
- ✅ 解压前端文件
- ✅ 替换后端程序
- ✅ 重启服务
- ✅ 验证部署

### 方式2: 手动部署

按照 `BUILD_COMPLETE.md` 中的步骤手动执行。

## 📋 部署前检查清单

- [ ] 已备份数据库
- [ ] 已备份旧的后端程序
- [ ] 已备份旧的前端文件
- [ ] 确认服务器路径正确
- [ ] 确认有服务器SSH访问权限
- [ ] 确认有数据库访问权限

## 🔧 需要上传的文件

```
tenant-backend/tenant-backend-linux          → 后端程序
frontend/tenant-web/tenant-web-optimized.zip → 前端压缩包
scripts/optimize_payment_config.sh           → 数据库脚本
```

## 📝 部署后验证

### 1. 检查服务状态
```bash
ssh root@你的服务器IP
systemctl status tenant-backend
```

### 2. 查看日志
```bash
tail -n 50 /www/wwwlogs/tenant-backend.log
```

### 3. 验证前端界面
1. 打开管理后台
2. 按 `Ctrl + F5` 强制刷新
3. 进入"支付配置"页面
4. ✅ 确认只有2个tab：**微信支付** 和 **汇付天下**

### 4. 测试功能
- [ ] 商户列表正常显示
- [ ] 可以切换商户启用状态
- [ ] 刷新后状态保持不变
- [ ] 随机金额配置可以保存
- [ ] 小程序支付流程正常

## 🐛 常见问题

### 问题1: 权限不足
```bash
# 给后端程序执行权限
chmod +x /path/to/tenant-backend/tenant-backend
```

### 问题2: 服务启动失败
```bash
# 查看详细错误
journalctl -u tenant-backend -n 50

# 或查看日志文件
tail -n 100 /www/wwwlogs/tenant-backend.log
```

### 问题3: 前端显示旧界面
```bash
# 清除浏览器缓存
# 按 Ctrl + F5 强制刷新

# 或清除Nginx缓存（如果有）
nginx -s reload
```

### 问题4: 数据库连接失败
```bash
# 检查数据库配置
cat /path/to/tenant-backend/config.yaml

# 测试数据库连接
psql -h pgm-bp1srt41c0ppoe1kqo.pg.rds.aliyuncs.com -U live_user -d live_commerce
```

## 📞 需要帮助？

查看详细文档：
- `BUILD_COMPLETE.md` - 完整部署说明
- `DEPLOYMENT_STEPS.md` - 详细步骤和问题排查
- `PAYMENT_OPTIMIZATION_SUMMARY.md` - 后端优化说明
- `FRONTEND_CLEANUP_SUMMARY.md` - 前端清理说明

## 🎉 优化效果

部署完成后，你将获得：

✅ **统一的多商户管理** - 不再混淆单商户和多商户
✅ **简洁的前端界面** - 只有2个清晰的tab
✅ **持久化的配置** - 开关状态正确保存
✅ **更好的代码质量** - 移除冗余代码
✅ **更易维护** - 只需维护一套多商户系统

---

**准备好了吗？开始部署吧！** 🚀

```bash
cd scripts
bash quick_deploy.sh
```
