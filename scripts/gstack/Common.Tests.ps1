Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

. $PSScriptRoot\Common.ps1

Describe 'Resolve-SmokeTargets' {
    It 'expands all into all supported targets' {
        $targets = Resolve-SmokeTargets -Targets @('all')

        $targets.Count | Should Be 3
        $targets[0] | Should Be 'admin-web'
        $targets[1] | Should Be 'tenant-web'
        $targets[2] | Should Be 'h5-web'
    }

    It 'keeps explicit target order' {
        $targets = Resolve-SmokeTargets -Targets @('tenant-web', 'h5-web')

        $targets.Count | Should Be 2
        $targets[0] | Should Be 'tenant-web'
        $targets[1] | Should Be 'h5-web'
    }
}

Describe 'Write-RunReport' {
    It 'writes a markdown report with pass and fail statuses' {
        $runDir = Join-Path $env:TEMP ('gstack-report-test-' + [guid]::NewGuid().ToString('N'))
        New-Item -ItemType Directory -Force -Path $runDir | Out-Null

        $targetResults = @(
            @{
                Target = 'admin-web'
                Status = 'passed'
                Pages = @(
                    @{ Name = 'dashboard'; Status = 'passed'; Url = 'http://localhost:3000/dashboard' }
                )
            },
            @{
                Target = 'tenant-web'
                Status = 'failed'
                Pages = @(
                    @{ Name = 'product-list'; Status = 'failed'; Url = 'http://localhost:3001/product/list'; Error = 'network failed' }
                )
            }
        )

        Write-RunReport -RunDir $runDir -TargetResults $targetResults | Out-Null

        $reportPath = Join-Path $runDir 'report.md'
        Test-Path $reportPath | Should Be $true

        $content = Get-Content -Path $reportPath -Raw
        $content | Should Match 'admin-web'
        $content | Should Match 'tenant-web'
        $content | Should Match 'passed'
        $content | Should Match 'failed'
        $content | Should Match 'network failed'

        Remove-Item -Recurse -Force $runDir
    }
}
