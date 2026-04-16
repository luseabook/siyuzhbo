import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
import path from 'path'

export default defineConfig(({ mode }) => ({
  // Strip console/debugger calls from production bundles without touching
  // source files. Keeps call sites useful in `npm run dev` and avoids
  // leaking internal state to end users in production.
  esbuild: mode === 'production' ? { drop: ['console', 'debugger'] } : {},
  plugins: [
    vue(),
    AutoImport({
      imports: ['vue', 'vue-router'],
      resolvers: [ElementPlusResolver()],
      dts: false,
    }),
    Components({
      resolvers: [ElementPlusResolver()],
      dts: false,
    }),
  ],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src'),
    },
  },
  server: {
    port: 3001,
    proxy: {
      '/api': {
        target: 'http://localhost:8081',
        changeOrigin: true,
      },
      '/uploads': {
        target: 'http://localhost:8081',
        changeOrigin: true,
      },
    },
  },
  build: {
    chunkSizeWarningLimit: 1500,
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (!id.includes('node_modules')) {
            return
          }

          if (id.includes('node_modules/xlsx/')) {
            return 'vendor-xlsx'
          }

          if (id.includes('node_modules/hls.js/')) {
            return 'vendor-hls'
          }

          if (id.includes('node_modules/vuedraggable/')) {
            return 'vendor-drag'
          }

          if (id.includes('node_modules/echarts/')) {
            return 'vendor-echarts'
          }

          if (
            id.includes('node_modules/element-plus/') ||
            id.includes('node_modules/@element-plus/')
          ) {
            return 'vendor-element-plus'
          }

          if (
            id.includes('node_modules/vue/') ||
            id.includes('node_modules/vue-router/') ||
            id.includes('node_modules/pinia/')
          ) {
            return 'vendor-vue'
          }
        },
      },
    },
  },
}))
