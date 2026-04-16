import fs from 'node:fs'
import path from 'node:path'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const projectRoot = path.resolve(__dirname, '..')

function parseArgs(argv) {
  const args = {}
  const positional = []
  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i]
    if (!arg.startsWith('--')) {
      positional.push(arg)
      continue
    }
    const key = arg.slice(2)
    const next = argv[i + 1]
    if (!next || next.startsWith('--')) {
      args[key] = 'true'
      continue
    }
    args[key] = next
    i += 1
  }
  if (!args.config && positional.length > 0) {
    args.config = positional[0]
  }
  return args
}

function loadConfig(configPath) {
  if (!configPath) {
    return {}
  }
  const absolutePath = path.isAbsolute(configPath) ? configPath : path.resolve(process.cwd(), configPath)
  return JSON.parse(fs.readFileSync(absolutePath, 'utf-8'))
}

function requireField(source, fieldName) {
  const value = `${source[fieldName] || ''}`.trim()
  if (!value) {
    throw new Error(`缺少参数: --${fieldName}`)
  }
  return value
}

function runBuild(envValues) {
  const result = spawnSync('npm run build:mp-weixin', {
    cwd: projectRoot,
    stdio: 'pipe',
    encoding: 'utf-8',
    shell: true,
    env: {
      ...process.env,
      ...envValues,
    },
  })
  if (result.stdout) {
    process.stdout.write(result.stdout)
  }
  if (result.stderr) {
    process.stderr.write(result.stderr)
  }
  if (result.error) {
    throw result.error
  }
  if (result.status !== 0) {
    throw new Error(`租户小程序构建失败，退出码 ${result.status ?? 1}`)
  }
}

function formatTimestamp(date = new Date()) {
  const year = date.getFullYear()
  const month = `${date.getMonth() + 1}`.padStart(2, '0')
  const day = `${date.getDate()}`.padStart(2, '0')
  const hours = `${date.getHours()}`.padStart(2, '0')
  const minutes = `${date.getMinutes()}`.padStart(2, '0')
  const seconds = `${date.getSeconds()}`.padStart(2, '0')
  return `${year}${month}${day}${hours}${minutes}${seconds}`
}

function sanitizeFileSegment(value) {
  return `${value || ''}`.trim().replace(/[^a-zA-Z0-9._-]+/g, '-') || 'default'
}

function createZipPackage(sourceDir, zipPath) {
  const parentDir = path.dirname(zipPath)
  fs.mkdirSync(parentDir, { recursive: true })
  fs.rmSync(zipPath, { force: true })

  const escapedSource = sourceDir.replace(/'/g, "''")
  const escapedZipPath = zipPath.replace(/'/g, "''")
  const script = `Compress-Archive -Path '${escapedSource}\\*' -DestinationPath '${escapedZipPath}' -Force`
  const result = spawnSync('powershell', ['-NoProfile', '-Command', script], {
    cwd: projectRoot,
    stdio: 'pipe',
    encoding: 'utf-8',
    shell: false,
  })

  if (result.stdout) {
    process.stdout.write(result.stdout)
  }
  if (result.stderr) {
    process.stderr.write(result.stderr)
  }
  if (result.error) {
    throw result.error
  }
  if (result.status !== 0) {
    throw new Error(`租户小程序打包失败，退出码 ${result.status ?? 1}`)
  }
}

function main() {
  const rawArgs = parseArgs(process.argv.slice(2))
  const config = loadConfig(rawArgs.config)
  const options = {
    ...config,
    ...rawArgs,
  }

  const tenantId = requireField(options, 'tenant-id')
  const mode = `${options.mode || 'tenant-build'}`.trim()
  const outputDir = `${options['output-dir'] || 'dist/tenant-builds'}`.trim()
  const apiBaseUrl = requireField(options, 'api-base-url')
  const apiPublicUrl = `${options['api-public-url'] || apiBaseUrl.replace('/api/v1/user', '/api/v1/public')}`.trim()
  const staticUrl = requireField(options, 'static-url')
  const wsUrl = `${options['ws-url'] || options['ws-base-url'] || ''}`.trim()
  const wsBaseUrl = `${options['ws-base-url'] || wsUrl}`.trim()
  const backendOrigin = `${options['backend-origin'] || staticUrl}`.trim()
  const appId = requireField(options, 'app-id')

  if (!wsUrl) {
    throw new Error('缺少参数: --ws-url')
  }
  if (!wsBaseUrl) {
    throw new Error('缺少参数: --ws-base-url')
  }
  if (!backendOrigin) {
    throw new Error('缺少参数: --backend-origin')
  }

  const manifestPath = path.join(projectRoot, 'src', 'manifest.json')
  const sourceOutputDir = path.join(projectRoot, 'dist', 'build', 'mp-weixin')
  const targetRootDir = path.isAbsolute(outputDir) ? outputDir : path.join(projectRoot, outputDir)
  const tenantRootDir = path.join(targetRootDir, tenantId)
  const tenantOutputDir = path.join(tenantRootDir, 'mp-weixin')
  const packagesDir = path.join(tenantRootDir, 'packages')
  const buildMetaPath = path.join(tenantRootDir, 'build-meta.json')
  const manifestBackup = fs.readFileSync(manifestPath, 'utf-8')

  try {
    runBuild({
      VITE_API_BASE_URL: apiBaseUrl,
      VITE_API_PUBLIC_URL: apiPublicUrl,
      VITE_STATIC_URL: staticUrl,
      VITE_WS_URL: wsUrl,
      VITE_WS_BASE_URL: wsBaseUrl,
      VITE_TENANT_BACKEND_ORIGIN: backendOrigin,
      VITE_MP_WEIXIN_APPID: appId,
      VITE_BUILD_MODE: mode,
    })

    fs.rmSync(tenantOutputDir, { recursive: true, force: true })
    fs.mkdirSync(path.dirname(tenantOutputDir), { recursive: true })
    fs.cpSync(sourceOutputDir, tenantOutputDir, { recursive: true })

    const builtAt = new Date()
    const buildTimestamp = formatTimestamp(builtAt)
    const packageFileName = `${sanitizeFileSegment(tenantId)}-${sanitizeFileSegment(appId)}-${buildTimestamp}.zip`
    const packagePath = path.join(packagesDir, packageFileName)
    createZipPackage(tenantOutputDir, packagePath)

    const packageStat = fs.statSync(packagePath)
    const metadata = {
      tenantId,
      mode,
      appId,
      apiBaseUrl,
      apiPublicUrl,
      staticUrl,
      wsUrl,
      wsBaseUrl,
      backendOrigin,
      outputDir: tenantOutputDir,
      packageFileName,
      packagePath,
      packageRelativePath: path.relative(projectRoot, packagePath),
      packageSize: packageStat.size,
      builtAt: builtAt.toISOString(),
      buildTimestamp,
    }
    fs.writeFileSync(buildMetaPath, `${JSON.stringify(metadata, null, 2)}\n`, 'utf-8')

    process.stdout.write(`租户 ${tenantId} 小程序构建完成\n`)
    process.stdout.write(`输出目录: ${tenantOutputDir}\n`)
    process.stdout.write(`发布包: ${packagePath}\n`)
  } finally {
    fs.writeFileSync(manifestPath, manifestBackup, 'utf-8')
  }
}

try {
  main()
} catch (error) {
  process.stderr.write(`${error instanceof Error ? error.message : String(error)}\n`)
  process.exit(1)
}
