param(
    [string]$BaseUrl = 'http://localhost:3000',
    [string]$Username = $env:GSTACK_ADMIN_USERNAME,
    [string]$Password = $env:GSTACK_ADMIN_PASSWORD,
    [string]$AdminToken = $env:GSTACK_ADMIN_TOKEN,
    [string]$TenantId = $env:GSTACK_ADMIN_TENANT_ID,
    [string]$ArtifactsRoot = '',
    [switch]$DryRun
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

. (Join-Path $PSScriptRoot 'Common.ps1')

$null = New-GstackRunContext -Target 'admin-web' -ArtifactsRoot $ArtifactsRoot -DryRun:$DryRun

try {
    if ($AdminToken) {
        Invoke-GstackBrowse -Arguments @('goto', "$BaseUrl/login") | Out-Null
        Invoke-GstackBrowse -Arguments @('wait', '--networkidle') -AllowFailure | Out-Null
        Set-PageLocalStorageValue -Key 'admin_token' -Value $AdminToken
        Invoke-GstackBrowse -Arguments @('goto', "$BaseUrl/dashboard") | Out-Null
    } elseif ($Username -and $Password) {
        Invoke-WebLogin `
            -LoginUrl "$BaseUrl/login" `
            -Username $Username `
            -Password $Password `
            -UsernameSelector "input[placeholder='请输入用户名']"
    } else {
        throw '请提供 GSTACK_ADMIN_USERNAME/GSTACK_ADMIN_PASSWORD，或 GSTACK_ADMIN_TOKEN。'
    }
} catch {
    Add-TargetFailure -Name 'login-bootstrap' -Url "$BaseUrl/login" -Error $_.Exception.Message | Out-Null
    $result = Complete-TargetRun
    Write-Host "Admin Web smoke 失败。输出目录: $($result.RunDir)" -ForegroundColor Yellow
    return $result
}

$pages = @(
    @{ Name = 'dashboard';        Url = "$BaseUrl/dashboard";        Expected = @('工作台') },
    @{ Name = 'tenant-list';      Url = "$BaseUrl/tenant/list";      Expected = @('租户管理') },
    @{ Name = 'resource-traffic'; Url = "$BaseUrl/resource/traffic"; Expected = @('流量管理') },
    @{ Name = 'resource-prepaid'; Url = "$BaseUrl/resource/prepaid"; Expected = @('预付费管理') },
    @{ Name = 'live-permission';  Url = "$BaseUrl/live/permission";  Expected = @('推流权限') },
    @{ Name = 'audit-operation';  Url = "$BaseUrl/audit/operation";  Expected = @('操作日志') }
)

if ($TenantId) {
    $pages += @{ Name = 'tenant-detail'; Url = "$BaseUrl/tenant/$TenantId"; Expected = @('租户详情') }
}

foreach ($page in $pages) {
    Invoke-PageAudit -Name $page.Name -Url $page.Url -ExpectedTexts $page.Expected | Out-Null
}

$result = Complete-TargetRun
Write-Host "Admin Web smoke 已完成。状态: $($result.Status)。输出目录: $($result.RunDir)" -ForegroundColor Green
return $result
