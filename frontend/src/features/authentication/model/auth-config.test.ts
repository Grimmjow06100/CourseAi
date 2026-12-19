import { readApplicationMode } from './auth-config'

const origin = 'https://localhost:5173'
const settings = {
  DEV: true,
  VITE_COGNITO_ISSUER: 'https://issuer.example/pool',
  VITE_COGNITO_CLIENT_ID: 'test-spa-client',
  VITE_COGNITO_LOGIN_URL: 'https://login.example',
}

test('only an unconfigured development instance opens the standalone workbench', () => {
  expect(readApplicationMode({ DEV: true }, origin).kind).toBe('workbench')
  expect(readApplicationMode({ DEV: false }, origin).kind).toBe('configuration-error')
  expect(readApplicationMode({ DEV: true, VITE_COGNITO_CLIENT_ID: 'partial' }, origin).kind).toBe(
    'configuration-error',
  )
})

test('uses the SPA origin for local API calls when no API URL is set', () => {
  expect(readApplicationMode({ ...settings, VITE_API_BASE_URL: '' }, origin)).toMatchObject({
    kind: 'authenticated',
    config: { apiBaseUrl: origin, redirectUri: `${origin}/`, logoutUri: `${origin}/` },
  })
})

test('requires the callback and logout to return to the SPA origin', () => {
  for (const field of ['VITE_COGNITO_REDIRECT_URI', 'VITE_COGNITO_LOGOUT_URI'] as const) {
    expect(readApplicationMode({ ...settings, [field]: 'http://localhost:5173/callback' }, origin).kind).toBe(
      'configuration-error',
    )
  }
})
