Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

function Get-RepoRoot {
    return (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
}

function New-GstackRunContext {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Target,

        [string]$ArtifactsRoot,

        [switch]$DryRun
    )

    $repoRoot = Get-RepoRoot
    $resolvedArtifactsRoot = if ($ArtifactsRoot) {
        $ArtifactsRoot
    } else {
        Join-Path $repoRoot ".artifacts\gstack\$Target"
    }

    $timestamp = Get-Date -Format 'yyyyMMdd-HHmmss'
    $runDir = Join-Path $resolvedArtifactsRoot $timestamp
    New-Item -ItemType Directory -Force -Path $runDir | Out-Null

    $script:BrowseBinary = Resolve-GstackBrowseBinary -RepoRoot $repoRoot
    $script:DryRun = [bool]$DryRun
    $script:RunDir = $runDir
    $script:TargetName = $Target
    $script:Summary = New-Object System.Collections.Generic.List[string]
    $script:PageResults = New-Object System.Collections.Generic.List[object]

    Add-SummaryLine "target=$Target"
    Add-SummaryLine "run_dir=$runDir"
    Add-SummaryLine "dry_run=$([bool]$DryRun)"

    return @{
        RepoRoot  = $repoRoot
        RunDir    = $runDir
        DryRun    = [bool]$DryRun
        Target    = $Target
        BrowseBin = $script:BrowseBinary
    }
}

function Resolve-GstackBrowseBinary {
    param(
        [Parameter(Mandatory = $true)]
        [string]$RepoRoot
    )

    $candidates = @()

    if ($env:GSTACK_BROWSE) {
        $candidates += $env:GSTACK_BROWSE
    }

    $homeDir = if ($env:USERPROFILE) { $env:USERPROFILE } else { $HOME }

    $candidates += @(
        (Join-Path $RepoRoot '.agents\skills\gstack\browse\dist\browse.exe'),
        (Join-Path $RepoRoot '.agents\skills\gstack\browse\dist\browse'),
        (Join-Path $homeDir '.codex\skills\gstack\browse\dist\browse.exe'),
        (Join-Path $homeDir '.codex\skills\gstack\browse\dist\browse')
    )

    foreach ($candidate in $candidates) {
        if ($candidate -and (Test-Path $candidate)) {
            return (Resolve-Path $candidate).Path
        }
    }

    throw "未找到 gstack browse 二进制。请先完成 gstack browse setup，或设置环境变量 GSTACK_BROWSE。"
}

function Resolve-SmokeTargets {
    param(
        [string[]]$Targets = @('all')
    )

    $supportedTargets = @('admin-web', 'tenant-web', 'h5-web')
    $requestedTargets = if ($Targets -and $Targets.Count -gt 0) { $Targets } else { @('all') }
    $resolvedTargets = New-Object System.Collections.Generic.List[string]

    foreach ($target in $requestedTargets) {
        if ($target -eq 'all') {
            foreach ($supportedTarget in $supportedTargets) {
                if (-not $resolvedTargets.Contains($supportedTarget)) {
                    $resolvedTargets.Add($supportedTarget) | Out-Null
                }
            }
            continue
        }

        if ($supportedTargets -notcontains $target) {
            throw "不支持的 smoke 目标: $target。可选值: $($supportedTargets -join ', ')"
        }

        if (-not $resolvedTargets.Contains($target)) {
            $resolvedTargets.Add($target) | Out-Null
        }
    }

    return $resolvedTargets.ToArray()
}

function ConvertTo-JsStringLiteral {
    param([AllowNull()][string]$Value)

    if ($null -eq $Value) {
        return "''"
    }

    $escaped = $Value.Replace('\', '\\').Replace("'", "\'").Replace("`r", '\r').Replace("`n", '\n')
    return "'$escaped'"
}

function Invoke-GstackBrowse {
    param(
        [Parameter(Mandatory = $true)]
        [string[]]$Arguments,

        [switch]$AllowFailure,

        [string]$CapturePath
    )

    $commandLine = ($Arguments | ForEach-Object {
        if ($_ -match '\s') { '"' + $_ + '"' } else { $_ }
    }) -join ' '

    Write-Host "> browse $commandLine" -ForegroundColor DarkCyan

    if ($script:DryRun) {
        if ($CapturePath) {
            New-Item -ItemType Directory -Force -Path (Split-Path -Parent $CapturePath) | Out-Null
            Set-Content -Path $CapturePath -Value "[DryRun] $commandLine" -Encoding UTF8
        }
        return "[DryRun] $commandLine"
    }

    $output = & $script:BrowseBinary @Arguments 2>&1
    $exitCode = $LASTEXITCODE
    $text = ($output | Out-String).Trim()

    if ($CapturePath) {
        New-Item -ItemType Directory -Force -Path (Split-Path -Parent $CapturePath) | Out-Null
        Set-Content -Path $CapturePath -Value $text -Encoding UTF8
    }

    if ($exitCode -ne 0 -and -not $AllowFailure) {
        throw "gstack browse 命令失败: $commandLine`n$text"
    }

    return $text
}

function Invoke-GstackJs {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Expression,

        [switch]$AllowFailure,

        [string]$CapturePath
    )

    return Invoke-GstackBrowse -Arguments @('js', $Expression) -AllowFailure:$AllowFailure -CapturePath $CapturePath
}

function Set-PageLocalStorageValue {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Key,

        [Parameter(Mandatory = $true)]
        [string]$Value
    )

    Invoke-GstackBrowse -Arguments @('storage', 'set', $Key, $Value) | Out-Null
}

function Invoke-WebLogin {
    param(
        [Parameter(Mandatory = $true)]
        [string]$LoginUrl,

        [Parameter(Mandatory = $true)]
        [string]$Username,

        [Parameter(Mandatory = $true)]
        [string]$Password,

        [Parameter(Mandatory = $true)]
        [string]$UsernameSelector,

        [string]$PasswordSelector = "input[placeholder='请输入密码']",

        [string]$SubmitSelector = '.login-btn',

        [string]$SuccessUrlFragment = '/dashboard'
    )

    Invoke-GstackBrowse -Arguments @('goto', $LoginUrl) | Out-Null
    Invoke-GstackBrowse -Arguments @('wait', '--networkidle') -AllowFailure | Out-Null
    Invoke-GstackBrowse -Arguments @('fill', $UsernameSelector, $Username) | Out-Null
    Invoke-GstackBrowse -Arguments @('fill', $PasswordSelector, $Password) | Out-Null
    Invoke-GstackBrowse -Arguments @('click', $SubmitSelector) | Out-Null
    Start-Sleep -Milliseconds 1200
    Invoke-GstackBrowse -Arguments @('wait', '--networkidle') -AllowFailure | Out-Null

    $currentUrl = Invoke-GstackBrowse -Arguments @('url')
    if ($SuccessUrlFragment -and $currentUrl -notmatch [regex]::Escape($SuccessUrlFragment)) {
        throw "登录后未跳转到预期页面。当前 URL: $currentUrl"
    }
}

function Invoke-H5TokenLogin {
    param(
        [Parameter(Mandatory = $true)]
        [string]$BaseUrl,

        [Parameter(Mandatory = $true)]
        [string]$Token
    )

    $homeUrl = Get-H5PageUrl -BaseUrl $BaseUrl -PagePath '/pages/index/index'
    Invoke-GstackBrowse -Arguments @('goto', $homeUrl) | Out-Null
    Invoke-GstackBrowse -Arguments @('wait', '--networkidle') -AllowFailure | Out-Null
    Set-PageLocalStorageValue -Key 'token' -Value $Token
    Invoke-GstackBrowse -Arguments @('reload') | Out-Null
    Invoke-GstackBrowse -Arguments @('wait', '--networkidle') -AllowFailure | Out-Null
}

function Get-H5PageUrl {
    param(
        [Parameter(Mandatory = $true)]
        [string]$BaseUrl,

        [Parameter(Mandatory = $true)]
        [string]$PagePath
    )

    $normalizedBase = $BaseUrl.TrimEnd('/')
    $normalizedPath = if ($PagePath.StartsWith('/')) { $PagePath } else { "/$PagePath" }
    return "$normalizedBase/#$normalizedPath"
}

function Test-PageContainsText {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Text
    )

    if ($script:DryRun) {
        return $true
    }

    $literal = ConvertTo-JsStringLiteral -Value $Text
    $result = Invoke-GstackJs -Expression "document.body && document.body.innerText.includes($literal)"
    return ($result -match 'true')
}

function Invoke-PageAudit {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Name,

        [Parameter(Mandatory = $true)]
        [string]$Url,

        [string[]]$ExpectedTexts = @()
    )

    $safeName = $Name -replace '[^a-zA-Z0-9\-]+', '-'
    $prefix = Join-Path $script:RunDir $safeName
    $pageResult = [ordered]@{
        Name         = $Name
        Url          = $Url
        Status       = 'passed'
        Error        = ''
        Screenshot   = "$prefix.png"
        Snapshot     = "$prefix-snapshot.txt"
        Console      = "$prefix-console.txt"
        Network      = "$prefix-network.txt"
        Text         = "$prefix-text.txt"
        AnnotatedPng = "$prefix-annotated.png"
    }

    Add-SummaryLine "page=$Name url=$Url"

    try {
        Invoke-GstackBrowse -Arguments @('goto', $Url) | Out-Null
        Invoke-GstackBrowse -Arguments @('wait', '--networkidle') -AllowFailure | Out-Null
        Invoke-GstackBrowse -Arguments @('snapshot', '-i', '-a', '-o', $pageResult.AnnotatedPng) -AllowFailure -CapturePath $pageResult.Snapshot | Out-Null
        Invoke-GstackBrowse -Arguments @('console', '--errors') -AllowFailure -CapturePath $pageResult.Console | Out-Null
        Invoke-GstackBrowse -Arguments @('network') -AllowFailure -CapturePath $pageResult.Network | Out-Null
        Invoke-GstackBrowse -Arguments @('text') -AllowFailure -CapturePath $pageResult.Text | Out-Null
        Invoke-GstackBrowse -Arguments @('screenshot', $pageResult.Screenshot) -AllowFailure | Out-Null

        foreach ($expectedText in $ExpectedTexts) {
            if (-not (Test-PageContainsText -Text $expectedText)) {
                throw "页面 [$Name] 未找到预期文案: $expectedText"
            }
        }
    } catch {
        $pageResult.Status = 'failed'
        $pageResult.Error = $_.Exception.Message
        Add-SummaryLine "page_failed=$Name error=$($pageResult.Error)"
    }

    $pageResultObject = [pscustomobject]$pageResult
    $script:PageResults.Add($pageResultObject) | Out-Null
    return $pageResultObject
}

function Add-TargetFailure {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Name,

        [Parameter(Mandatory = $true)]
        [string]$Url,

        [Parameter(Mandatory = $true)]
        [string]$Error
    )

    $pageResultObject = [pscustomobject]@{
        Name         = $Name
        Url          = $Url
        Status       = 'failed'
        Error        = $Error
        Screenshot   = ''
        Snapshot     = ''
        Console      = ''
        Network      = ''
        Text         = ''
        AnnotatedPng = ''
    }

    Add-SummaryLine "page_failed=$Name error=$Error"
    $script:PageResults.Add($pageResultObject) | Out-Null
    return $pageResultObject
}

function Add-SummaryLine {
    param([Parameter(Mandatory = $true)][string]$Line)

    $script:Summary.Add($Line) | Out-Null
}

function Save-RunSummary {
    $summaryPath = Join-Path $script:RunDir 'summary.txt'
    Set-Content -Path $summaryPath -Value ($script:Summary -join [Environment]::NewLine) -Encoding UTF8
}

function Get-TargetRunResult {
    $status = if ($script:PageResults | Where-Object { $_.Status -ne 'passed' }) { 'failed' } else { 'passed' }
    $pageArray = [object[]]$script:PageResults.ToArray()

    return [pscustomobject]@{
        Target      = $script:TargetName
        Status      = $status
        RunDir      = $script:RunDir
        SummaryPath = (Join-Path $script:RunDir 'summary.txt')
        Pages       = $pageArray
    }
}

function Write-RunReport {
    param(
        [Parameter(Mandatory = $true)]
        [string]$RunDir,

        [Parameter(Mandatory = $true)]
        [object[]]$TargetResults
    )

    $reportLines = New-Object System.Collections.Generic.List[string]
    $reportLines.Add('# Gstack Release Smoke Report') | Out-Null
    $reportLines.Add('') | Out-Null
    $reportLines.Add('| Target | Status | Run Dir |') | Out-Null
    $reportLines.Add('| --- | --- | --- |') | Out-Null

    foreach ($targetResult in $TargetResults) {
        $runDirText = Get-OptionalPropertyValue -InputObject $targetResult -Name 'RunDir'
        $reportLines.Add("| $($targetResult.Target) | $($targetResult.Status) | $runDirText |") | Out-Null
    }

    foreach ($targetResult in $TargetResults) {
        $reportLines.Add('') | Out-Null
        $reportLines.Add("## $($targetResult.Target)") | Out-Null
        $reportLines.Add('') | Out-Null
        $reportLines.Add('| Page | Status | URL | Error |') | Out-Null
        $reportLines.Add('| --- | --- | --- | --- |') | Out-Null

        foreach ($pageResult in $targetResult.Pages) {
            $errorValue = Get-OptionalPropertyValue -InputObject $pageResult -Name 'Error'
            $errorText = if ($errorValue) { ($errorValue -replace '\|', '\|') } else { '' }
            $reportLines.Add("| $($pageResult.Name) | $($pageResult.Status) | $($pageResult.Url) | $errorText |") | Out-Null
        }
    }

    $reportPath = Join-Path $RunDir 'report.md'
    $jsonPath = Join-Path $RunDir 'report.json'

    Set-Content -Path $reportPath -Value ($reportLines -join [Environment]::NewLine) -Encoding UTF8
    ($TargetResults | ConvertTo-Json -Depth 8) | Set-Content -Path $jsonPath -Encoding UTF8

    return $reportPath
}

function Complete-TargetRun {
    Save-RunSummary
    $targetRunResult = Get-TargetRunResult
    Write-RunReport -RunDir $script:RunDir -TargetResults @($targetRunResult) | Out-Null
    return $targetRunResult
}

function Test-SmokeEndpoint {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Url,

        [int]$TimeoutSeconds = 5
    )

    try {
        $response = Invoke-WebRequest -Uri $Url -UseBasicParsing -TimeoutSec $TimeoutSeconds
        return [pscustomobject]@{
            Url        = $Url
            Reachable  = $true
            StatusCode = [int]$response.StatusCode
            Error      = ''
        }
    } catch {
        return [pscustomobject]@{
            Url        = $Url
            Reachable  = $false
            StatusCode = 0
            Error      = $_.Exception.Message
        }
    }
}

function Get-OptionalPropertyValue {
    param(
        [Parameter(Mandatory = $true)]
        [object]$InputObject,

        [Parameter(Mandatory = $true)]
        [string]$Name
    )

    if ($InputObject -is [System.Collections.IDictionary]) {
        if ($InputObject.Contains($Name)) {
            return $InputObject[$Name]
        }
        return ''
    }

    if ($null -ne $InputObject.PSObject.Properties[$Name]) {
        return $InputObject.$Name
    }

    return ''
}
