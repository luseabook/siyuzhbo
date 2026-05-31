#!/bin/bash
# 支付配置优化脚本
# 用途：清理单商户配置，启用多商户模式

set -e

# 数据库配置
DB_HOST="${DB_HOST:?DB_HOST is required}"
DB_USER="${DB_USER:-live_user}"
DB_NAME="${DB_NAME:-live_commerce}"
DB_PASSWORD="${DB_PASSWORD:?DB_PASSWORD is required}"
TENANT_ID="${TENANT_ID:?TENANT_ID is required}"
TENANT_SCHEMA="tenant_${TENANT_ID}"

echo "=== 支付配置优化脚本 ==="
echo "租户ID: $TENANT_ID"
echo "租户Schema: $TENANT_SCHEMA"
echo ""

# 设置密码环境变量
export PGPASSWORD="$DB_PASSWORD"

echo "步骤1: 备份旧配置..."
psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SET search_path TO $TENANT_SCHEMA;

-- 备份微信单商户配置
CREATE TABLE IF NOT EXISTS wechat_pay_config_backup AS 
SELECT * FROM wechat_pay_config;

-- 备份汇付单商户配置
CREATE TABLE IF NOT EXISTS huifu_pay_config_backup AS 
SELECT * FROM huifu_pay_config;

SELECT 'Backup completed!' as result;
EOF

echo ""
echo "步骤2: 启用所有多商户账号..."
psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SET search_path TO $TENANT_SCHEMA;

-- 启用所有微信商户账号
UPDATE wechat_merchant_accounts 
SET enabled = true, updated_at = NOW()
WHERE is_deleted = false;

-- 启用所有汇付商户账号
UPDATE huifu_merchant_accounts 
SET enabled = true, updated_at = NOW()
WHERE is_deleted = false;

SELECT 'Merchant accounts enabled!' as result;
EOF

echo ""
echo "步骤3: 确保路由配置存在..."
psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SET search_path TO $TENANT_SCHEMA;

-- 创建默认路由配置（如果不存在）
INSERT INTO payment_router_config (
    id, 
    selection_strategy, 
    random_amount_enabled, 
    random_amount_min, 
    random_amount_max, 
    random_amount_mode,
    wechat_multi_enabled,
    huifu_multi_enabled,
    max_retry_count,
    created_at,
    updated_at
)
VALUES (
    'default',
    'random',
    false,
    1,
    50,
    'reduce',
    true,
    true,
    3,
    NOW(),
    NOW()
)
ON CONFLICT (id) DO UPDATE SET
    wechat_multi_enabled = true,
    huifu_multi_enabled = true,
    updated_at = NOW();

SELECT 'Router config ensured!' as result;
EOF

echo ""
echo "步骤4: 验证配置..."
psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" << EOF
SET search_path TO $TENANT_SCHEMA;

\echo '=== 微信商户账号 ==='
SELECT id, name, mch_id, app_id, enabled, weight 
FROM wechat_merchant_accounts 
WHERE is_deleted = false
ORDER BY weight DESC, created_at ASC;

\echo ''
\echo '=== 汇付商户账号 ==='
SELECT id, name, huifu_id, sub_appid, enabled, weight 
FROM huifu_merchant_accounts 
WHERE is_deleted = false
ORDER BY weight DESC, created_at ASC;

\echo ''
\echo '=== 路由配置 ==='
SELECT 
    selection_strategy,
    random_amount_enabled,
    random_amount_min,
    random_amount_max,
    wechat_multi_enabled,
    huifu_multi_enabled,
    max_retry_count
FROM payment_router_config;

\echo ''
\echo '=== 统计信息 ==='
SELECT 
    'WeChat Merchants' as type,
    COUNT(*) as total,
    SUM(CASE WHEN enabled THEN 1 ELSE 0 END) as enabled_count
FROM wechat_merchant_accounts WHERE is_deleted = false
UNION ALL
SELECT 
    'Huifu Merchants',
    COUNT(*),
    SUM(CASE WHEN enabled THEN 1 ELSE 0 END)
FROM huifu_merchant_accounts WHERE is_deleted = false;
EOF

# 清理环境变量
unset PGPASSWORD

echo ""
echo "=== 优化完成！==="
echo ""
echo "下一步操作："
echo "1. 重启服务: systemctl restart tenant-backend"
echo "2. 在管理后台测试支付配置开关"
echo "3. 在小程序测试支付流程"
echo "4. 查看日志: tail -f /www/wwwlogs/tenant-backend.log | grep -i payment"
echo ""
