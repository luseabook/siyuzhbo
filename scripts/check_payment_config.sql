-- 检查支付配置的SQL脚本
-- 使用方法: 将 tenant_xxx 替换为实际的租户schema

-- 1. 检查支付配置表
SELECT 
    id,
    payment_type,
    enabled,
    created_at,
    updated_at
FROM tenant_xxx.payment_configs
ORDER BY created_at DESC;

-- 2. 检查微信商户账号配置
SELECT 
    id,
    name,
    mch_id,
    app_id,
    enabled,
    priority,
    daily_limit,
    created_at
FROM tenant_xxx.wechat_merchant_accounts
WHERE enabled = true
ORDER BY priority ASC;

-- 3. 检查汇付商户账号配置
SELECT 
    id,
    name,
    huifu_id,
    sub_appid,
    enabled,
    priority,
    daily_limit,
    created_at
FROM tenant_xxx.huifu_merchant_accounts
WHERE enabled = true
ORDER BY priority ASC;

-- 4. 检查最近的支付记录（最近10条）
SELECT 
    pr.id,
    pr.order_no,
    pr.amount,
    pr.original_amount,
    pr.actual_amount,
    pr.random_cents,
    pr.status,
    pr.payment_method,
    pr.transaction_id,
    pr.merchant_account_id,
    pr.created_at,
    pr.paid_at,
    o.status as order_status
FROM tenant_xxx.payment_records pr
LEFT JOIN tenant_xxx.orders o ON pr.order_id = o.id
ORDER BY pr.created_at DESC
LIMIT 10;

-- 5. 检查失败的支付记录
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
WHERE pr.status = 'failed'
ORDER BY pr.created_at DESC
LIMIT 20;

-- 6. 检查待支付的订单
SELECT 
    id,
    order_no,
    user_id,
    total_amount,
    paid_amount,
    status,
    created_at
FROM tenant_xxx.orders
WHERE status = 'pending'
ORDER BY created_at DESC
LIMIT 10;

-- 7. 检查支付路由配置
SELECT 
    id,
    enabled,
    strategy,
    max_retry_count,
    created_at,
    updated_at
FROM tenant_xxx.payment_router_configs
ORDER BY created_at DESC
LIMIT 1;

-- 8. 检查商户监控统计（最近24小时）
SELECT 
    merchant_account_id,
    success_count,
    failure_count,
    total_amount,
    last_success_at,
    last_failure_at,
    last_failure_reason
FROM tenant_xxx.merchant_payment_stats
WHERE date >= CURRENT_DATE - INTERVAL '1 day'
ORDER BY date DESC, merchant_account_id;

-- 9. 检查用户支付行为（如果有风控）
SELECT 
    user_id,
    openid,
    payment_count,
    total_amount,
    last_payment_at,
    risk_score
FROM tenant_xxx.user_payment_behaviors
ORDER BY last_payment_at DESC
LIMIT 10;

-- 10. 检查特定订单的完整信息
-- 将 'ORDER_NO_HERE' 替换为实际订单号
SELECT 
    o.id as order_id,
    o.order_no,
    o.user_id,
    o.total_amount,
    o.paid_amount,
    o.status as order_status,
    o.created_at as order_created_at,
    pr.id as payment_id,
    pr.amount as payment_amount,
    pr.original_amount,
    pr.actual_amount,
    pr.random_cents,
    pr.status as payment_status,
    pr.payment_method,
    pr.transaction_id,
    pr.merchant_account_id,
    pr.error_message,
    pr.created_at as payment_created_at,
    pr.paid_at
FROM tenant_xxx.orders o
LEFT JOIN tenant_xxx.payment_records pr ON o.id = pr.order_id
WHERE o.order_no = 'ORDER_NO_HERE';
