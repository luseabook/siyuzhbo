param(
  [string]$RemoteHost = '43.226.63.134',
  [string]$RemoteUser = 'root',
  [string]$KeyPath = "$HOME\.ssh\id_rsa_chongou_prod",
  [string]$RemoteTenantBin = '/opt/chongou/tenant/tenant-server',
  [string]$RemoteTenantWebRoot = '/www/wwwroot/chongou/tenant',
  [string]$RemoteService = 'chongou-tenant',
  [switch]$SkipBuild,
  [switch]$SkipBackend,
  [switch]$SkipFrontend
)

$ErrorActionPreference = 'Stop'

function Invoke-Step([string]$Message, [scriptblock]$Action) {
  Write-Host ""
  Write-Host "==> $Message"
  & $Action
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$artifactRoot = Join-Path $repoRoot '.deploy-artifacts\tenant-prod'
$frontendRoot = Join-Path $repoRoot 'frontend\tenant-web'
$backendRoot = Join-Path $repoRoot 'tenant-backend'
$frontendZip = Join-Path $artifactRoot 'tenant-web.zip'
$backendBin = Join-Path $artifactRoot 'tenant-server-linux-amd64'
$sshTarget = "$RemoteUser@$RemoteHost"
$sshArgs = @('-i', $KeyPath, '-o', 'StrictHostKeyChecking=accept-new')

if (-not (Test-Path $KeyPath)) {
  throw "SSH key not found: $KeyPath"
}

New-Item -ItemType Directory -Force -Path $artifactRoot | Out-Null

if (-not $SkipBuild) {
  if (-not $SkipFrontend) {
    Invoke-Step 'Build tenant web' {
      Push-Location $frontendRoot
      try {
        npm run build
      } finally {
        Pop-Location
      }
    }

    Invoke-Step 'Package tenant web dist' {
      if (Test-Path $frontendZip) {
        Remove-Item -LiteralPath $frontendZip -Force
      }

      $distDir = Join-Path $frontendRoot 'dist'
      $zipScript = @"
from pathlib import Path
from zipfile import ZipFile, ZIP_DEFLATED

dist_dir = Path(r'''$distDir''')
zip_path = Path(r'''$frontendZip''')

with ZipFile(zip_path, 'w', compression=ZIP_DEFLATED) as archive:
    for item in dist_dir.rglob('*'):
        if item.is_file():
            archive.write(item, item.relative_to(dist_dir).as_posix())
"@

      $zipScript | python -
      if ($LASTEXITCODE -ne 0) {
        throw 'Failed to package tenant web dist'
      }
    }
  }

  if (-not $SkipBackend) {
    Invoke-Step 'Build tenant backend linux binary' {
      Push-Location $backendRoot
      try {
        $env:GOOS = 'linux'
        $env:GOARCH = 'amd64'
        go build -o $backendBin cmd/tenant/main.go
      } finally {
        Remove-Item Env:GOOS -ErrorAction SilentlyContinue
        Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
        Pop-Location
      }
    }
  }
}

if (-not $SkipFrontend -and -not (Test-Path $frontendZip)) {
  throw "Frontend artifact not found: $frontendZip"
}

if (-not $SkipBackend -and -not (Test-Path $backendBin)) {
  throw "Backend artifact not found: $backendBin"
}

if (-not $SkipFrontend) {
  Invoke-Step 'Upload tenant web artifact' {
    & scp @sshArgs $frontendZip "${sshTarget}:/tmp/tenant-web.zip"
    if ($LASTEXITCODE -ne 0) {
      throw 'Failed to upload tenant web artifact'
    }
  }
}

if (-not $SkipBackend) {
  Invoke-Step 'Upload tenant backend artifact' {
    & scp @sshArgs $backendBin "${sshTarget}:/tmp/tenant-server.new"
    if ($LASTEXITCODE -ne 0) {
      throw 'Failed to upload tenant backend artifact'
    }
  }
}

$deployFrontendFlag = if ($SkipFrontend) { '0' } else { '1' }
$deployBackendFlag = if ($SkipBackend) { '0' } else { '1' }
$remoteScript = @'
set -euo pipefail

DEPLOY_FRONTEND=__DEPLOY_FRONTEND__
DEPLOY_BACKEND=__DEPLOY_BACKEND__
REMOTE_TENANT_BIN='__REMOTE_TENANT_BIN__'
REMOTE_TENANT_WEB_ROOT='__REMOTE_TENANT_WEB_ROOT__'
REMOTE_SERVICE='__REMOTE_SERVICE__'
BACKUP_DIR="/opt/chongou/backups/$(date +%Y%m%d%H%M%S)"

mkdir -p "$BACKUP_DIR"

if [ "$DEPLOY_FRONTEND" = "1" ]; then
  case "$REMOTE_TENANT_WEB_ROOT" in
    /www/wwwroot/chongou/tenant) ;;
    *) echo "Unexpected tenant web root: $REMOTE_TENANT_WEB_ROOT" >&2; exit 1 ;;
  esac

  if [ -d "$REMOTE_TENANT_WEB_ROOT" ]; then
    tar -czf "$BACKUP_DIR/tenant-web.tar.gz" -C "$REMOTE_TENANT_WEB_ROOT" .
  fi

  mkdir -p "$REMOTE_TENANT_WEB_ROOT"
  find "$REMOTE_TENANT_WEB_ROOT" -mindepth 1 -maxdepth 1 -exec rm -rf {} +
  unzip -oq /tmp/tenant-web.zip -d "$REMOTE_TENANT_WEB_ROOT"
  chown -R www:www "$REMOTE_TENANT_WEB_ROOT"
fi

if [ "$DEPLOY_BACKEND" = "1" ]; then
  case "$REMOTE_TENANT_BIN" in
    /opt/chongou/tenant/tenant-server) ;;
    *) echo "Unexpected tenant binary path: $REMOTE_TENANT_BIN" >&2; exit 1 ;;
  esac

  if [ -f "$REMOTE_TENANT_BIN" ]; then
    cp "$REMOTE_TENANT_BIN" "$BACKUP_DIR/tenant-server"
  fi

  chmod +x /tmp/tenant-server.new
  mv /tmp/tenant-server.new "$REMOTE_TENANT_BIN"
  systemctl restart "$REMOTE_SERVICE"
fi

systemctl is-active "$REMOTE_SERVICE"
journalctl -u "$REMOTE_SERVICE" --no-pager -n 20
'@

$remoteScript = $remoteScript.Replace('__DEPLOY_FRONTEND__', $deployFrontendFlag)
$remoteScript = $remoteScript.Replace('__DEPLOY_BACKEND__', $deployBackendFlag)
$remoteScript = $remoteScript.Replace('__REMOTE_TENANT_BIN__', $RemoteTenantBin)
$remoteScript = $remoteScript.Replace('__REMOTE_TENANT_WEB_ROOT__', $RemoteTenantWebRoot)
$remoteScript = $remoteScript.Replace('__REMOTE_SERVICE__', $RemoteService)
$remoteScriptPath = Join-Path $artifactRoot 'deploy-remote.sh'
[System.IO.File]::WriteAllText(
  $remoteScriptPath,
  $remoteScript,
  [System.Text.UTF8Encoding]::new($false)
)

Invoke-Step 'Deploy artifacts on remote host' {
  & scp @sshArgs $remoteScriptPath "${sshTarget}:/tmp/deploy-tenant-prod.sh"
  if ($LASTEXITCODE -ne 0) {
    throw 'Failed to upload remote deploy script'
  }

  & ssh @sshArgs $sshTarget 'bash /tmp/deploy-tenant-prod.sh'
  if ($LASTEXITCODE -ne 0) {
    throw 'Remote deployment failed'
  }
}

Write-Host ""
Write-Host "Deployment complete."
Write-Host "Tenant web: https://saas.hezechenxiu.cn/tenant/"
