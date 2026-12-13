import { writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig(({ mode }) => {
  const isApp = mode === 'app'

  return {
    base: isApp ? '/' : './',
    plugins: [
      vue(),
      {
        name: 'keep-webui-dir',
        closeBundle() {
          if (!isApp) {
            const outDir = fileURLToPath(new URL('../internal/webui/dist', import.meta.url))
            writeFileSync(join(outDir, '.gitkeep'), '')
          }
        },
      },
    ],
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
        '@native': fileURLToPath(
          new URL(isApp ? './src/platform/native/app.ts' : './src/platform/native/web.ts', import.meta.url),
        ),
      },
    },
    define: {
      __APP_TARGET__: JSON.stringify(isApp ? 'app' : 'web'),
    },
    build: {
      outDir: isApp ? 'dist-app' : '../internal/webui/dist',
      emptyOutDir: true,
    },
    server: {
      port: 5173,
      proxy: {
        '/api': {
          target: 'http://127.0.0.1:8080',
          changeOrigin: true,
        },
        '/downloads': {
          target: 'http://127.0.0.1:8080',
          changeOrigin: true,
        },
      },
    },
  }
})
