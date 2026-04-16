import fs from 'node:fs'
import path from 'node:path'

import { defineConfig, loadEnv } from 'vite'
import uni from '@dcloudio/vite-plugin-uni'

function syncMiniProgramManifest(env: Record<string, string>) {
  const appId = env.VITE_MP_WEIXIN_APPID?.trim()
  if (!appId) {
    return
  }

  const manifestPath = path.resolve(process.cwd(), 'src/manifest.json')
  const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf-8')) as Record<string, any>
  const weixinConfig = manifest['mp-weixin'] || {}

  if (weixinConfig.appid === appId) {
    return
  }

  manifest['mp-weixin'] = {
    ...weixinConfig,
    appid: appId,
  }

  fs.writeFileSync(manifestPath, `${JSON.stringify(manifest, null, 2)}\n`, 'utf-8')
}

export default defineConfig(({ mode }) => {
  const env = {
    ...loadEnv(mode, process.cwd(), ''),
    ...Object.fromEntries(
      Object.entries(process.env).filter(([key, value]) => key.startsWith('VITE_') && typeof value === 'string')
    ),
  }
  const backendOrigin = env.VITE_TENANT_BACKEND_ORIGIN || 'http://localhost:8081'

  syncMiniProgramManifest(env)

  return {
    plugins: [uni()],
    // Strip console/debugger in production builds; keep them in dev.
    esbuild: mode === 'production' ? { drop: ['console', 'debugger'] } : {},
    css: {
      preprocessorOptions: {
        scss: {
          api: 'modern-compiler',
          silenceDeprecations: ['legacy-js-api'],
        },
      },
    },
    server: {
      port: 5174,
      proxy: {
        '/api': {
          target: backendOrigin,
          changeOrigin: true,
        },
      },
    },
  }
})
