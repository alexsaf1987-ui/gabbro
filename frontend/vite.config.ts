import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

// В dev Vite проксирует /api на backend (в compose — http://backend:8080).
const proxyTarget = process.env.VITE_PROXY_TARGET ?? 'http://localhost:8080'

// CSP dev-сервера (TASK-295, D-056 решение 5). Прод-политика выставляется backend'ом
// (`backend/internal/httpapi/middleware.go`, `ContentSecurityPolicy`) — при изменении
// держать оба места синхронно. Отличие dev: скрипты React Refresh/HMR Vite инжектит
// inline-блоком, поэтому для script-src используется nonce, который Vite проставляет
// всем своим инжектированным тегам (`html.cspNonce`). Только dev — прод-сборка без nonce.
const DEV_CSP_NONCE = 'gabbro-dev-only'
const DEV_CSP =
  "default-src 'self'; " +
  `script-src 'self' 'nonce-${DEV_CSP_NONCE}' https://mc.yandex.ru https://mc.yandex.md; ` +
  "style-src 'self' 'unsafe-inline'; " +
  "img-src 'self' data: blob: https://tile.openstreetmap.org https://*.tile.openstreetmap.org " +
  'https://mc.yandex.ru https://*.mc.yandex.ru https://mc.yandex.md https://*.mc.yandex.md; ' +
  "font-src 'self' data:; " +
  "connect-src 'self' https://mc.yandex.ru https://*.mc.yandex.ru https://mc.yandex.md https://*.mc.yandex.md " +
  'wss://mc.yandex.ru wss://*.mc.yandex.ru wss://mc.yandex.md wss://*.mc.yandex.md https://adstat.yandex.ru; ' +
  'frame-src https://mc.yandex.ru https://mc.yandex.md; ' +
  "object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

export default defineConfig(({ command }) => ({
  plugins: [react()],
  html: command === 'serve' ? { cspNonce: DEV_CSP_NONCE } : undefined,
  server: {
    host: true,
    port: 5173,
    headers: { 'Content-Security-Policy': DEV_CSP },
    proxy: {
      '/api': { target: proxyTarget, changeOrigin: true },
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
    restoreMocks: true,
    // D-028 (TASK-130): jsdom создаётся один раз на воркер, а не на каждый файл (на /mnt/c
    // это 79 % времени прогона). Изоляция файлов сохраняется: vmThreads даёт свежий VM-контекст.
    pool: 'vmThreads',
  },
}))
