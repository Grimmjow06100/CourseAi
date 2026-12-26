import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  // The lesson corpus is shared with the worker tests.
  server: { fs: { allow: ['.', '../backend/workers/internal/domain/course/testdata/mdx'] } },
  test: {
    exclude: ['tests/e2e/**', 'node_modules/**', 'dist/**'],
    environment: 'jsdom',
    pool: process.platform === 'win32' ? 'forks' : 'threads',
    maxWorkers: 2,
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    css: true,
    coverage: {
      provider: 'v8',
      reporter: ['text', 'html'],
      exclude: ['src/routeTree.gen.ts', 'src/shared/api/schema.gen.ts', 'src/main.tsx'],
    },
  },
})
