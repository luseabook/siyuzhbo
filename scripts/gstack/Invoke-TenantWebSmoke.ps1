param(
    [string]$BaseUrl = 'http://localhost:3001',
    [string]$Username = $env:GSTACK_TENANT_USERNAME,
    [string]$Password = $env:GSTACK_TENANT_PASSWORD,
    [string]$TenantToken = $env:GSTACK_TENANT_TOKEN,
    [string]$TenantId = $env:GSTACK_TENANT_ID,
    [string]$OrderId = $env:GSTACK_TENANT_ORDER_ID,
    [string]$ArtifactsRoot = '',
    [switch]$DryRun
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

. (Join-Path $PSScriptRoot 'Common.ps1')

$null = New-GstackRunContext -Target 'tenant-web' -ArtifactsRoot $ArtifactsRoot -DryRun:$DryRun

try {
    if ($TenantToken) {
        Invoke-GstackBrowse -Arguments @('goto', "$BaseUrl/login") | Out-Null
        Invoke-GstackBrowse -Arguments @('wait', '--networkidle') -AllowFailure | Out-Null
        Set-PageLocalStorageValue -Key 'tenant_token' -Value $TenantToken
        if ($TenantId) {
            Set-PageLocalStorageValue -Key 'tenant_id' -Value $TenantId
        }
        Invoke-GstackBrowse -Arguments @('goto', "$BaseUrl/dashboard") | Out-Null
    } elseif ($Username -and $Password) {
        $loginUrl = if ($TenantId) { "$BaseUrl/login?tenant_id=$TenantId" } else { "$BaseUrl/login" }
        Invoke-WebLogin `
            -LoginUrl $loginUrl `
            -Username $Username `
            -Password $Password `
            -UsernameSelector "input[placeholder='请输入用户名/手机号']"
    } else {
        throw '请提供 GSTACK_TENANT_USERNAME/GSTACK_TENANT_PASSWORD，或 GSTACK_TENANT_TOKEN。'
    }
} catch {
    Add-TargetFailure -Name 'login-bootstrap' -Url "$BaseUrl/login" -Error $_.Exception.Message | Out-Null
    $result = Complete-TargetRun
    Write-Host "Tenant Web smoke 失败。输出目录: $($result.RunDir)" -ForegroundColor Yellow
    return $result
}

$pages = @(
    @{ Name = 'dashboard';           Url = "$BaseUrl/dashboard";                     Expected = @('首页工作台') },
    @{ Name = 'product-list';        Url = "$BaseUrl/product/list";                  Expected = @('商品列表') },
    @{ Name = 'order-list';          Url = "$BaseUrl/order/list";                    Expected = @('订单列表') },
    @{ Name = 'refund-list';         Url = "$BaseUrl/refund/list";                   Expected = @('退款列表') },
    @{ Name = 'marketing-coupon';    Url = "$BaseUrl/marketing/coupon";              Expected = @('优惠券管理') },
    @{ Name = 'distribution-policy'; Url = "$BaseUrl/distribution/commission-policy"; Expected = @('分佣政策') },
    @{ Name = 'live-list';           Url = "$BaseUrl/live/list";                     Expected = @('直播间列表') }
)

if ($OrderId) {
    $pages += @{ Name = 'order-detail'; Url = "$BaseUrl/order/detail/$OrderId"; Expected = @('订单详情') }
}

foreach ($page in $pages) {
    Invoke-PageAudit -Name $page.Name -Url $page.Url -ExpectedTexts $page.Expected | Out-Null
}

$result = Complete-TargetRun
Write-Host "Tenant Web smoke 已完成。状态: $($result.Status)。输出目录: $($result.RunDir)" -ForegroundColor Green
return $result
