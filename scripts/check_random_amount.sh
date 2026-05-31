#!/bin/bash
# 随机金额配置检查脚本

set -e

DB_HOST="${DB_HOST:?DB_HOST is required}"
DB_USER="${DB_USER:-live_user}"
DB_NAME="${DB_NAME:-live_commerce}"
DB_PASSWORD="${DB_PASSWORD:?DB_PASSWORD is required}"
TENANT_ID="${TENANT_ID:?TENANT_ID is required}"
TENANT_SCHEMA="tenant_${TENANT_ID}"

echo "=== 随机金额配置检查 ==="
echo ""

export PGPASSWORD="$DB_PASSWORD"

# 检查配置表结构
echo "1. 检查 payment_router_config 表结构..."
psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SELECT column_name, data_type, is_nullable
FROM information_schema.columns
WHERE table_schema = '$TENANT_SCHEMA'
AND table_name = 'payment_router_config'
AND column_name LIKE '%random%'
ORDER BY ordinal_position;
EOF

echo ""
echo "2. 检查当前随机金额配置..."
psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SET search_path TO $TENANT_SCHEMA;

SELECT 
    id,
    random_amount_enabled,
    random_amount_min,
    random_amount_max,
    random_amount_mode,
    created_at,
    updated_at
FROM payment_router_config;
EOF

echo ""
echo "3. 手动启用随机金额（测试）..."
psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SET search_path TO $TENANT_SCHEMA;

UPDATE payment_router_config
SET random_amount_enabled = true,
    random_amount_min = 1,
    random_amount_max = 50,
    random_amount_mode = 'reduce',
    updated_at = NOW();

SELECT 
    'Updated!' as status,
    random_amount_enabled,
    random_amount_min,
    random_amount_max,
    random_amount_mode
FROM payment_router_config;
EOF

echo ""
echo "4. 验证更新是否成功..."
psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SET search_path TO $TENANT_SCHEMA;

SELECT 
    CASE 
        WHEN random_amount_enabled = true THEN '✅ 已启用'
        ELSE '❌ 未启用'
    END as status,
    random_amount_min as 最小值,
    random_amount_max as 最大值,
    random_amount_mode as 模式,
    updated_at as 更新时间
FROM payment_router_config;
EOF

unset PGPASSWORD

echo ""
echo "=== 检查完成 ==="
echo ""
echo "如果随机金额已启用，请："
echo "1. 在管理后台刷新页面，确认开关状态"
echo "2. 在小程序发起支付，观察金额是否有变化"
echo "3. 查看日志: tail -f /www/wwwlogs/tenant-backend.log | grep -i random"
echo ""
