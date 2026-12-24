/// <reference types="vitest/config" />
import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv } from 'vite'

// Em desenvolvimento, /api vai para o back-end local (mesma origem: sem CORS).
// VITE_API_PROXY troca o destino (ex.: back-end em outra porta).
export default defineConfig(({ mode }) => {
  const apiTarget = loadEnv(mode, '.', '')['VITE_API_PROXY'] ?? 'http://127.0.0.1:8080'
  // Os mesmos caminhos que o nginx.conf.template encaminha: API, health e App Link do Android.
  const proxy = {
    '/api': { target: apiTarget, changeOrigin: false },
    '/healthz': { target: apiTarget, changeOrigin: false },
    '/.well-known/assetlinks.json': { target: apiTarget, changeOrigin: false },
  }
  return {
    plugins: [react()],
    server: { port: 5173, proxy },
    preview: { port: 4173, proxy },
    build: { sourcemap: false, target: 'es2022' },
    test: {
      environment: 'jsdom',
      globals: true,
      setupFiles: ['./src/shared/lib/test-setup.ts'],
      include: ['src/**/*.test.{ts,tsx}'],
      css: false,
    },
  }
})
