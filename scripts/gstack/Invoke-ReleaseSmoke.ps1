param(
    [string[]]$Targets = @('all'),
    [string]$ArtifactsRoot = '',
    [switch]$DryRun,

    [string]$AdminBaseUrl = 'http://localhost:3000',
    [string]$TenantBaseUrl = 'http://localhost:3001',
    [string]$H5BaseUrl = 'http://localhost:5174',

    [string]$AdminUsername = $env:GSTACK_ADMIN_USERNAME,
    [string]$AdminPassword = $env:GSTACK_ADMIN_PASSWORD,
    [string]$AdminToken = $env:GSTACK_ADMIN_TOKEN,
    [string]$AdminTenantId = $env:GSTACK_ADMIN_TENANT_ID,

    [string]$TenantUsername = $env:GSTACK_TENANT_USERNAME,
    [string]$TenantPassword = $env:GSTACK_TENANT_PASSWORD,
    [string]$TenantToken = $env:GSTACK_TENANT_TOKEN,
    [string]$TenantId = $env:GSTACK_TENANT_ID,
    [string]$TenantOrderId = $env:GSTACK_TENANT_ORDER_ID,

    [string]$H5Token = $env:GSTACK_H5_TOKEN,
    [string]$H5GoodsId = $env:GSTACK_H5_GOODS_ID
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

. (Join-Path $PSScriptRoot 'Common.ps1')

$selectedTargets = Resolve-SmokeTargets -Targets $Targets
$repoRoot = Get-RepoRoot
$releaseRoot = if ($ArtifactsRoot) { $ArtifactsRoot } else { Join-Path $repoRoot '.artifacts\gstack\release' }
$releaseRunDir = Join-Path $releaseRoot (Get-Date -Format 'yyyyMMdd-HHmmss')
New-Item -ItemType Directory -Force -Path $releaseRunDir | Out-Null

$targetResults = New-Object System.Collections.Generic.List[object]
$effectiveAdminToken = if ($DryRun -and -not $AdminToken -and -not ($AdminUsername -and $AdminPassword)) { 'dry-run-token' } else { $AdminToken }
$effectiveTenantToken = if ($DryRun -and -not $TenantToken -and -not ($TenantUsername -and $TenantPassword)) { 'dry-run-token' } else { $TenantToken }

foreach ($target in $selectedTargets) {
    switch ($target) {
        'admin-web' {
            $health = Test-SmokeEndpoint -Url "$AdminBaseUrl/login"
            if (-not $health.Reachable -and -not $DryRun) {
                $targetResults.Add([pscustomobject]@{
                    Target = 'admin-web'
                    Status = 'failed'
                    RunDir = ''
                    Pages  = @([pscustomobject]@{ Name = 'preflight'; Status = 'failed'; Url = $health.Url; Error = $health.Error })
                }) | Out-Null
                continue
            }

            $result = & (Join-Path $PSScriptRoot 'Invoke-AdminWebSmoke.ps1') `
                -BaseUrl $AdminBaseUrl `
                -Username $AdminUsername `
                -Password $AdminPassword `
                -AdminToken $effectiveAdminToken `
                -TenantId $AdminTenantId `
                -ArtifactsRoot (Join-Path $releaseRunDir 'admin-web') `
                -DryRun:$DryRun
            $targetResults.Add($result) | Out-Null
        }
        'tenant-web' {
            $health = Test-SmokeEndpoint -Url "$TenantBaseUrl/login"
            if (-not $health.Reachable -and -not $DryRun) {
                $targetResults.Add([pscustomobject]@{
                    Target = 'tenant-web'
                    Status = 'failed'
                    RunDir = ''
                    Pages  = @([pscustomobject]@{ Name = 'preflight'; Status = 'failed'; Url = $health.Url; Error = $health.Error })
                }) | Out-Null
                continue
            }

            $result = & (Join-Path $PSScriptRoot 'Invoke-TenantWebSmoke.ps1') `
                -BaseUrl $TenantBaseUrl `
                -Username $TenantUsername `
                -Password $TenantPassword `
                -TenantToken $effectiveTenantToken `
                -TenantId $TenantId `
                -OrderId $TenantOrderId `
                -ArtifactsRoot (Join-Path $releaseRunDir 'tenant-web') `
                -DryRun:$DryRun
            $targetResults.Add($result) | Out-Null
        }
        'h5-web' {
            $health = Test-SmokeEndpoint -Url $H5BaseUrl
            if (-not $health.Reachable -and -not $DryRun) {
                $targetResults.Add([pscustomobject]@{
                    Target = 'h5-web'
                    Status = 'failed'
                    RunDir = ''
                    Pages  = @([pscustomobject]@{ Name = 'preflight'; Status = 'failed'; Url = $health.Url; Error = $health.Error })
                }) | Out-Null
                continue
            }

            $result = & (Join-Path $PSScriptRoot 'Invoke-H5WebSmoke.ps1') `
                -BaseUrl $H5BaseUrl `
                -UserToken $H5Token `
                -GoodsId $H5GoodsId `
                -ArtifactsRoot (Join-Path $releaseRunDir 'h5-web') `
                -DryRun:$DryRun
            $targetResults.Add($result) | Out-Null
        }
    }
}

$reportPath = Write-RunReport -RunDir $releaseRunDir -TargetResults ([object[]]$targetResults.ToArray())
Write-Host "Release smoke 报告: $reportPath" -ForegroundColor Green

if (-not $DryRun -and ($targetResults | Where-Object { $_.Status -ne 'passed' }).Count -gt 0) {
    throw "Release smoke 存在失败项，请查看报告: $reportPath"
}
