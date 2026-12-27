import { defineConfig } from '@playwright/test'

const standaloneWorkbench = {
  VITE_COGNITO_ISSUER: '',
  VITE_COGNITO_CLIENT_ID: '',
  VITE_COGNITO_LOGIN_URL: '',
  VITE_COGNITO_REDIRECT_URI: '',
  VITE_COGNITO_LOGOUT_URI: '',
  VITE_API_BASE_URL: '',
}

export default defineConfig({
  testDir: './tests/e2e',
  timeout: 60_000,
  expect: { timeout: 15_000 },
  fullyParallel: true,
  workers: 2,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 2 : 0,
  reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : 'list',
  use: {
    baseURL: 'http://127.0.0.1:4180',
    trace: 'on-first-retry',
  },
  projects: [
    {
      name: 'mobile',
      use: { viewport: { width: 390, height: 844 }, deviceScaleFactor: 1, isMobile: true, hasTouch: true },
    },
    { name: 'tablet', use: { viewport: { width: 768, height: 1024 } } },
    { name: 'desktop', use: { viewport: { width: 1440, height: 1000 } } },
  ],
  // Two servers run on purpose, without and with Cognito: Vite allows one per project by default.
  webServer: [
    {
      command: 'npm run dev -- --host 127.0.0.1 --port 4180 --strictPort --bypass-lock',
      url: 'http://127.0.0.1:4180',
      env: standaloneWorkbench,
      reuseExistingServer: process.env.PLAYWRIGHT_REUSE_SERVER === 'true',
      timeout: 120_000,
    },
    {
      command: 'npm run dev -- --host 127.0.0.1 --port 4181 --strictPort --bypass-lock',
      url: 'http://127.0.0.1:4181',
      env: {
        VITE_COGNITO_ISSUER: 'https://issuer.identity.test/pool',
        VITE_COGNITO_CLIENT_ID: 'test-spa-client',
        VITE_COGNITO_LOGIN_URL: 'https://login.identity.test',
        VITE_COGNITO_REDIRECT_URI: 'http://127.0.0.1:4181/callback',
        VITE_COGNITO_LOGOUT_URI: 'http://127.0.0.1:4181/logout',
        VITE_API_BASE_URL: 'http://127.0.0.1:4181',
      },
      timeout: 120_000,
    },
  ],
})
