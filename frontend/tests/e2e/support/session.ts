import { expect } from '@playwright/test'
import type { Page } from '@playwright/test'

export const app = 'http://127.0.0.1:4181'
const issuer = 'https://issuer.identity.test/pool'
const login = 'https://login.identity.test'
const clientId = 'test-spa-client'
const cors = { 'Access-Control-Allow-Origin': app }

/** Answers for Cognito and `GET /api/session`. The returned object drives what the API says. */
export async function mockSession(page: Page, apiStatus = 204) {
  const session: { apiStatus: number; authorization: string | undefined } = {
    apiStatus,
    authorization: undefined,
  }
  let state: string | null = null
  let nonce: string | null = null
  await page.route(`${issuer}/.well-known/openid-configuration`, (route) =>
    route.fulfill({
      headers: cors,
      json: {
        issuer,
        authorization_endpoint: `${login}/oauth2/authorize`,
        token_endpoint: `${login}/oauth2/token`,
        revocation_endpoint: `${login}/oauth2/revoke`,
      },
    }),
  )
  await page.route(`${login}/oauth2/authorize?**`, async (route) => {
    const request = new URL(route.request().url())
    state = request.searchParams.get('state')
    nonce = request.searchParams.get('nonce')
    expect(request.searchParams.get('code_challenge_method')).toBe('S256')
    expect(request.searchParams.get('code_challenge')).toBeTruthy()
    expect(request.searchParams.get('client_id')).toBe(clientId)
    expect(request.searchParams.get('redirect_uri')).toBe(`${app}/callback`)
    const redirect = new URL(`${app}/callback`)
    redirect.searchParams.set('code', 'fixture-code')
    redirect.searchParams.set('state', state ?? '')
    await route.fulfill({ status: 302, headers: { Location: redirect.href } })
  })
  await page.route(`${login}/oauth2/token`, async (route) => {
    const body = new URLSearchParams(route.request().postData() ?? '')
    expect(body.get('code')).toBe('fixture-code')
    expect(body.get('code_verifier')).toBeTruthy()
    expect(state).toBeTruthy()
    const now = Math.floor(Date.now() / 1000)
    const header = Buffer.from(JSON.stringify({ alg: 'RS256', typ: 'JWT' })).toString('base64url')
    const payload = Buffer.from(
      JSON.stringify({ iss: issuer, aud: clientId, sub: 'fixture-user', iat: now, exp: now + 600, nonce }),
    ).toString('base64url')
    await route.fulfill({
      headers: cors,
      json: {
        token_type: 'Bearer',
        id_token: `${header}.${payload}.fixture`,
        access_token: 'fixture-access-token',
        refresh_token: 'fixture-refresh-token',
        expires_in: 600,
      },
    })
  })
  await page.route(`${app}/api/session`, async (route) => {
    session.authorization = route.request().headers().authorization
    await route.fulfill({ status: session.apiStatus })
  })
  await page.route(`${login}/oauth2/revoke`, (route) => route.fulfill({ status: 200, headers: cors }))
  await page.route(`${login}/logout?**`, async (route) => {
    const request = new URL(route.request().url())
    expect(request.searchParams.get('logout_uri')).toBe(`${app}/logout`)
    await route.fulfill({ status: 302, headers: { Location: `${app}/logout` } })
  })
  return session
}
