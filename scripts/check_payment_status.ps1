# 快速检查支付状态的脚本
# 使用方法: .\scripts\check_payment_status.ps1 -OrderNo "订单号" -TenantID "租户ID"

param(
    [Parameter(Mandatory=$false)]
    [string]$OrderNo = "",
    
    [Parameter(Mandatory=$false)]
    [string]$TenantID = "",
    
    [Parameter(Mandatory=$false)]
    [string]$DBHost = $env:DB_HOST,
    
    [Parameter(Mandatory=$false)]
    [string]$DBUser = "live_user",
    
    [Parameter(Mandatory=$false)]
    [string]$DBName = "live_commerce"
)

Write-Host "=== 小程序支付状态检查工具 ===" -ForegroundColor Cyan
Write-Host ""

if (-not $DBHost) {
    Write-Host "请通过 -DBHost 或 DB_HOST 环境变量提供数据库地址" -ForegroundColor Red
    exit 1
}

if (-not $TenantID) {
    Write-Host "请输入租户ID (例如: 4a77e4f78bac30fe161dcb2d50936567):" -ForegroundColor Yellow
    $TenantID = Read-Host
}

$TenantSchema = "tenant_$TenantID"

Write-Host ""
Write-Host "租户Schema: $TenantSchema" -ForegroundColor Green
Write-Host ""

# 生成SQL查询
$SqlQueries = @"
-- 1. 检查支付配置
\echo '=== 1. 支付配置 ==='
SELECT 
    id,
    payment_type,
    enabled,
    created_at
FROM $TenantSchema.payment_configs
ORDER BY created_at DESC;

-- 2. 检查微信商户账号
\echo ''
\echo '=== 2. 微信商户账号 ==='
SELECT 
    id,
    name,
    mch_id,
    app_id,
    enabled,
    priority
FROM $TenantSchema.wechat_merchant_accounts
WHERE enabled = true
ORDER BY priority ASC;

-- 3. 检查汇付商户账号
\echo ''
\echo '=== 3. 汇付商户账号 ==='
SELECT 
    id,
    name,
    huifu_id,
    sub_appid,
    enabled,
    priority
FROM $TenantSchema.huifu_merchant_accounts
WHERE enabled = true
ORDER BY priority ASC;

-- 4. 检查最近的支付记录
\echo ''
\echo '=== 4. 最近的支付记录 (最近5条) ==='
SELECT 
    pr.id,
    pr.order_no,
    pr.amount,
    pr.status,
    pr.payment_method,
    pr.error_message,
    pr.created_at,
    o.status as order_status
FROM $TenantSchema.payment_records pr
LEFT JOIN $TenantSchema.orders o ON pr.order_id = o.id
ORDER BY pr.created_at DESC
LIMIT 5;

-- 5. 检查失败的支付
\echo ''
\echo '=== 5. 失败的支付记录 ==='
SELECT 
    pr.id,
    pr.order_no,
    pr.amount,
    pr.status,
    pr.error_message,
    pr.created_at
FROM $TenantSchema.payment_records pr
WHERE pr.status = 'failed'
ORDER BY pr.created_at DESC
LIMIT 5;

-- 6. 检查待支付订单
\echo ''
\echo '=== 6. 待支付订单 ==='
SELECT 
    id,
    order_no,
    total_amount,
    status,
    created_at
FROM $TenantSchema.orders
WHERE status = 'pending'
ORDER BY created_at DESC
LIMIT 5;
"@

if ($OrderNo) {
    $SqlQueries += @"

-- 7. 检查特定订单
\echo ''
\echo '=== 7. 订单详情: $OrderNo ==='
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
    pr.status as payment_status,
    pr.payment_method,
    pr.transaction_id,
    pr.error_message,
    pr.created_at as payment_created_at
FROM $TenantSchema.orders o
LEFT JOIN $TenantSchema.payment_records pr ON o.id = pr.order_id
WHERE o.order_no = '$OrderNo';
"@
}

# 保存SQL到临时文件
$TempSqlFile = "temp_check_payment.sql"
$SqlQueries | Out-File -FilePath $TempSqlFile -Encoding UTF8

Write-Host "已生成SQL查询文件: $TempSqlFile" -ForegroundColor Green
Write-Host ""
Write-Host "请使用以下命令连接数据库并执行查询:" -ForegroundColor Yellow
Write-Host ""
Write-Host "psql -h $DBHost -U $DBUser -d $DBName -f $TempSqlFile" -ForegroundColor Cyan
Write-Host ""
Write-Host "或者手动连接数据库:" -ForegroundColor Yellow
Write-Host "psql -h $DBHost -U $DBUser -d $DBName" -ForegroundColor Cyan
Write-Host ""
Write-Host "然后执行: \i $TempSqlFile" -ForegroundColor Cyan
Write-Host ""

# 如果安装了psql，尝试自动执行
$psqlPath = Get-Command psql -ErrorAction SilentlyContinue
if ($psqlPath) {
    Write-Host "检测到 psql 已安装，是否立即执行查询? (Y/N)" -ForegroundColor Yellow
    $response = Read-Host
    if ($response -eq "Y" -or $response -eq "y") {
        Write-Host ""
        Write-Host "正在连接数据库..." -ForegroundColor Green
        & psql -h $DBHost -U $DBUser -d $DBName -f $TempSqlFile
    }
} else {
    Write-Host "提示: 未检测到 psql 命令，请手动执行上述命令" -ForegroundColor Yellow
    Write-Host "如需安装 PostgreSQL 客户端，请访问: https://www.postgresql.org/download/" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "=== 常见问题排查 ===" -ForegroundColor Cyan
Write-Host ""
Write-Host "1. 如果支付配置为空或未启用:" -ForegroundColor Yellow
Write-Host "   - 检查 payment_configs 表是否有数据"
Write-Host "   - 确认 enabled 字段为 true"
Write-Host ""
Write-Host "2. 如果商户账号为空:" -ForegroundColor Yellow
Write-Host "   - 检查 wechat_merchant_accounts 或 huifu_merchant_accounts 表"
Write-Host "   - 确认至少有一个启用的商户账号"
Write-Host ""
Write-Host "3. 如果支付记录状态为 failed:" -ForegroundColor Yellow
Write-Host "   - 查看 error_message 字段了解失败原因"
Write-Host "   - 检查服务器日志获取详细错误信息"
Write-Host ""
Write-Host "4. 查看服务器日志:" -ForegroundColor Yellow
Write-Host "   .\scripts\query_payment_logs.ps1 -TenantID $TenantID"
if ($OrderNo) {
    Write-Host "   .\scripts\query_payment_logs.ps1 -OrderNo $OrderNo"
}
Write-Host ""
