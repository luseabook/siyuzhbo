#!/bin/bash
# 快速部署脚本 - Ubuntu服务器
# 使用方法: bash quick_deploy.sh

set -e

echo "=== 支付系统优化 - 快速部署脚本 ==="
echo ""

# 配置变量（请根据实际情况修改）
SERVER_IP="你的服务器IP"
SERVER_USER="root"
BACKEND_PATH="/www/wwwroot/tenant-backend"
FRONTEND_PATH="/www/wwwroot/tenant-web"
SERVICE_NAME="tenant-backend"

echo "服务器IP: $SERVER_IP"
echo "后端路径: $BACKEND_PATH"
echo "前端路径: $FRONTEND_PATH"
echo ""

read -p "确认配置正确？(y/n) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]
then
    echo "已取消部署"
    exit 1
fi

echo ""
echo "步骤1: 上传文件到服务器..."

# 上传后端程序
echo "  - 上传后端程序..."
scp ../tenant-backend/tenant-backend-linux $SERVER_USER@$SERVER_IP:/tmp/

# 上传前端压缩包
echo "  - 上传前端压缩包..."
scp ../frontend/tenant-web/tenant-web-optimized.zip $SERVER_USER@$SERVER_IP:/tmp/

# 上传数据库优化脚本
echo "  - 上传数据库优化脚本..."
scp optimize_payment_config.sh $SERVER_USER@$SERVER_IP:/tmp/

echo "✅ 文件上传完成"
echo ""

echo "步骤2: 在服务器上执行部署..."
ssh $SERVER_USER@$SERVER_IP << 'ENDSSH'

echo "  - 执行数据库优化..."
chmod +x /tmp/optimize_payment_config.sh
bash /tmp/optimize_payment_config.sh

echo ""
echo "  - 解压前端文件..."
# 备份旧前端
if [ -d "$FRONTEND_PATH" ]; then
    mv $FRONTEND_PATH ${FRONTEND_PATH}.backup.$(date +%Y%m%d_%H%M%S)
fi
mkdir -p $FRONTEND_PATH
cd $FRONTEND_PATH
unzip -o /tmp/tenant-web-optimized.zip

echo ""
echo "  - 停止后端服务..."
systemctl stop $SERVICE_NAME || docker stop $SERVICE_NAME || true

echo "  - 备份旧后端程序..."
if [ -f "$BACKEND_PATH/tenant-backend" ]; then
    mv $BACKEND_PATH/tenant-backend ${BACKEND_PATH}/tenant-backend.backup.$(date +%Y%m%d_%H%M%S)
fi

echo "  - 替换新后端程序..."
mv /tmp/tenant-backend-linux $BACKEND_PATH/tenant-backend
chmod +x $BACKEND_PATH/tenant-backend

echo "  - 启动后端服务..."
systemctl start $SERVICE_NAME || docker start $SERVICE_NAME

echo ""
echo "  - 等待服务启动..."
sleep 3

echo "  - 检查服务状态..."
systemctl status $SERVICE_NAME --no-pager || docker ps | grep $SERVICE_NAME

echo ""
echo "  - 查看最新日志..."
tail -n 20 /www/wwwlogs/tenant-backend.log

ENDSSH

echo ""
echo "=== 部署完成！==="
echo ""
echo "下一步操作："
echo "1. 打开管理后台: http://$SERVER_IP"
echo "2. 按 Ctrl+F5 强制刷新浏览器缓存"
echo "3. 进入'支付配置'页面，确认只有2个tab"
echo "4. 测试商户管理和支付功能"
echo ""
echo "查看日志: ssh $SERVER_USER@$SERVER_IP 'tail -f /www/wwwlogs/tenant-backend.log'"
echo ""
