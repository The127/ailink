import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [vue()],
  server: { proxy: { '/api': 'http://127.0.0.1:8765' } },
  test: {
    environment: 'happy-dom',
    include: ['src/**/*.test.ts', 'lint/**/*.test.js'],
    coverage: { include: ['src/**/*.{ts,vue}'], exclude: ['src/api/generated/**'], reporter: ['text-summary', 'lcov'] },
  },
})
