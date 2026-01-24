# 查询小程序支付失败日志的脚本
# 使用方法: .\scripts\query_payment_logs.ps1 -LogPath "日志文件路径" -OrderNo "订单号(可选)" -Hours 24

param(
    [string]$LogPath = "/www/wwwlogs/tenant-backend.log",
    [string]$OrderNo = "",
    [int]$Hours = 24,
    [string]$TenantID = ""
)

Write-Host "=== 小程序支付失败日志查询工具 ===" -ForegroundColor Cyan
Write-Host ""

# 检查日志文件是否存在
if (-not (Test-Path $LogPath)) {
    Write-Host "错误: 日志文件不存在: $LogPath" -ForegroundColor Red
    Write-Host ""
    Write-Host "请检查以下位置:" -ForegroundColor Yellow
    Write-Host "1. 配置文件中的日志路径: tenant-backend/config/config.yaml"
    Write-Host "2. 服务器上的实际日志路径"
    Write-Host "3. 如果是Docker部署，可能需要进入容器查看"
    Write-Host ""
    Write-Host "常见日志位置:" -ForegroundColor Yellow
    Write-Host "  - /www/wwwlogs/tenant-backend.log"
    Write-Host "  - ./logs/tenant-backend.log"
    Write-Host "  - /var/log/tenant-backend.log"
    exit 1
}

Write-Host "日志文件: $LogPath" -ForegroundColor Green
Write-Host "查询时间范围: 最近 $Hours 小时" -ForegroundColor Green
if ($OrderNo) {
    Write-Host "订单号: $OrderNo" -ForegroundColor Green
}
if ($TenantID) {
    Write-Host "租户ID: $TenantID" -ForegroundColor Green
}
Write-Host ""
Write-Host "正在分析日志..." -ForegroundColor Yellow
Write-Host ""

# 计算时间范围
$StartTime = (Get-Date).AddHours(-$Hours)

# 读取日志文件并过滤
$PaymentErrors = @()
$PaymentAttempts = @()

Get-Content $LogPath | ForEach-Object {
    $line = $_
    
    # 尝试解析JSON格式的日志
    try {
        $log = $line | ConvertFrom-Json
        
        # 检查时间范围
        if ($log.timestamp) {
            $logTime = [DateTime]::Parse($log.timestamp)
            if ($logTime -lt $StartTime) {
                return
            }
        }
        
        # 过滤租户ID
        if ($TenantID -and $log.tenant_id -ne $TenantID) {
            return
        }
        
        # 过滤订单号
        if ($OrderNo -and $log.order_no -ne $OrderNo -and $log.order_id -notlike "*$OrderNo*") {
            return
        }
        
        # 查找支付相关的错误
        $message = $log.message
        if ($message -match "payment|支付|CreatePayment|Huifu|WeChat") {
            if ($log.level -eq "error" -or $message -match "failed|失败|error") {
                $PaymentErrors += $log
            } else {
                $PaymentAttempts += $log
            }
        }
    } catch {
        # 如果不是JSON格式，尝试文本匹配
        if ($line -match "payment|支付|CreatePayment|Huifu|WeChat") {
            if ($line -match "error|ERROR|failed|失败") {
                $PaymentErrors += @{
                    raw = $line
                    timestamp = ""
                    message = $line
                }
            }
        }
    }
}

# 显示支付错误
Write-Host "=== 支付错误日志 ($($PaymentErrors.Count) 条) ===" -ForegroundColor Red
Write-Host ""

if ($PaymentErrors.Count -eq 0) {
    Write-Host "未发现支付错误日志" -ForegroundColor Green
} else {
    foreach ($error in $PaymentErrors) {
        if ($error.raw) {
            Write-Host $error.raw -ForegroundColor Red
        } else {
            Write-Host "时间: $($error.timestamp)" -ForegroundColor Yellow
            Write-Host "级别: $($error.level)" -ForegroundColor Red
            Write-Host "消息: $($error.message)" -ForegroundColor White
            if ($error.tenant_id) { Write-Host "租户ID: $($error.tenant_id)" }
            if ($error.order_id) { Write-Host "订单ID: $($error.order_id)" }
            if ($error.order_no) { Write-Host "订单号: $($error.order_no)" }
            if ($error.error) { Write-Host "错误: $($error.error)" -ForegroundColor Red }
            if ($error.merchant_id) { Write-Host "商户ID: $($error.merchant_id)" }
            if ($error.mch_id) { Write-Host "商户号: $($error.mch_id)" }
            Write-Host "---" -ForegroundColor Gray
        }
    }
}

Write-Host ""
Write-Host "=== 支付尝试日志 (最近10条) ===" -ForegroundColor Cyan
Write-Host ""

$RecentAttempts = $PaymentAttempts | Select-Object -Last 10
foreach ($attempt in $RecentAttempts) {
    if ($attempt.raw) {
        Write-Host $attempt.raw
    } else {
        Write-Host "[$($attempt.timestamp)] $($attempt.message)" -ForegroundColor Gray
        if ($attempt.order_no) { Write-Host "  订单号: $($attempt.order_no)" }
        if ($attempt.tenant_id) { Write-Host "  租户ID: $($attempt.tenant_id)" }
    }
}

Write-Host ""
Write-Host "=== 分析建议 ===" -ForegroundColor Cyan
Write-Host ""

# 统计错误类型
$ErrorTypes = @{}
foreach ($error in $PaymentErrors) {
    $msg = $error.message
    if ($msg -match "config|配置") {
        $ErrorTypes["配置错误"] = ($ErrorTypes["配置错误"] ?? 0) + 1
    }
    if ($msg -match "signature|签名") {
        $ErrorTypes["签名错误"] = ($ErrorTypes["签名错误"] ?? 0) + 1
    }
    if ($msg -match "network|timeout|连接") {
        $ErrorTypes["网络错误"] = ($ErrorTypes["网络错误"] ?? 0) + 1
    }
    if ($msg -match "merchant|商户") {
        $ErrorTypes["商户错误"] = ($ErrorTypes["商户错误"] ?? 0) + 1
    }
    if ($msg -match "amount|金额") {
        $ErrorTypes["金额错误"] = ($ErrorTypes["金额错误"] ?? 0) + 1
    }
}

if ($ErrorTypes.Count -gt 0) {
    Write-Host "错误类型统计:" -ForegroundColor Yellow
    foreach ($type in $ErrorTypes.Keys) {
        Write-Host "  - $type : $($ErrorTypes[$type]) 次" -ForegroundColor White
    }
    Write-Host ""
}

Write-Host "常见支付失败原因:" -ForegroundColor Yellow
Write-Host "1. 支付配置未正确设置 (检查 payment_configs 表)"
Write-Host "2. 微信/汇付商户号配置错误"
Write-Host "3. 证书或密钥配置错误"
Write-Host "4. 网络连接问题"
Write-Host "5. 订单金额或状态异常"
Write-Host "6. OpenID 获取失败"
Write-Host ""

Write-Host "下一步操作建议:" -ForegroundColor Yellow
Write-Host "1. 检查数据库中的支付配置: SELECT * FROM tenant_xxx.payment_configs;"
Write-Host "2. 检查订单状态: SELECT * FROM tenant_xxx.orders WHERE order_no = '订单号';"
Write-Host "3. 检查支付记录: SELECT * FROM tenant_xxx.payment_records WHERE order_id = '订单ID';"
Write-Host "4. 查看完整日志: tail -f $LogPath | grep -i payment"
Write-Host ""
