$ErrorActionPreference = 'Stop'

$repoRoot = Split-Path -Parent $PSScriptRoot
$artifactRoot = Join-Path $repoRoot '.deploy-artifacts'
New-Item -ItemType Directory -Force -Path $artifactRoot | Out-Null

function New-ZipFromDirectory {
  param(
    [Parameter(Mandatory = $true)]
    [string]$SourceDir,
    [Parameter(Mandatory = $true)]
    [string]$ZipPath
  )

  if (Test-Path $ZipPath) {
    Remove-Item -LiteralPath $ZipPath -Force
  }

  $zipScript = @"
from pathlib import Path
from zipfile import ZipFile, ZIP_DEFLATED

source_dir = Path(r'''$SourceDir''')
zip_path = Path(r'''$ZipPath''')

with ZipFile(zip_path, 'w', compression=ZIP_DEFLATED) as archive:
    for item in source_dir.rglob('*'):
        if item.is_file():
            archive.write(item, item.relative_to(source_dir).as_posix())
"@
  $zipScript | python -
}

New-ZipFromDirectory -SourceDir (Join-Path $repoRoot 'frontend\admin-web\dist') -ZipPath (Join-Path $artifactRoot 'admin-web.zip')
New-ZipFromDirectory -SourceDir (Join-Path $repoRoot 'frontend\tenant-web\dist') -ZipPath (Join-Path $artifactRoot 'tenant-web.zip')
New-ZipFromDirectory -SourceDir (Join-Path $repoRoot 'frontend\h5-web\dist\build\h5') -ZipPath (Join-Path $artifactRoot 'h5-web.zip')
