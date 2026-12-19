import { isLoopbackHostname } from '@/shared/lib/local-development'

export interface AuthConfig {
  issuer: string
  clientId: string
  loginOrigin: string
  redirectUri: string
  logoutUri: string
  apiBaseUrl: string
}

type ApplicationMode =
  { kind: 'workbench' } | { kind: 'configuration-error' } | { kind: 'authenticated'; config: AuthConfig }

interface Environment {
  DEV: boolean
  VITE_COGNITO_ISSUER?: string
  VITE_COGNITO_CLIENT_ID?: string
  VITE_COGNITO_LOGIN_URL?: string
  VITE_COGNITO_REDIRECT_URI?: string
  VITE_COGNITO_LOGOUT_URI?: string
  VITE_API_BASE_URL?: string
}

export function readApplicationMode(env: Environment, origin: string): ApplicationMode {
  const issuer = env.VITE_COGNITO_ISSUER?.trim()
  const clientId = env.VITE_COGNITO_CLIENT_ID?.trim()
  const loginUrl = env.VITE_COGNITO_LOGIN_URL?.trim()

  if (
    env.DEV &&
    !issuer &&
    !clientId &&
    !loginUrl &&
    !env.VITE_COGNITO_REDIRECT_URI &&
    !env.VITE_COGNITO_LOGOUT_URI
  ) {
    return { kind: 'workbench' }
  }
  if (!issuer || !clientId || !loginUrl) return { kind: 'configuration-error' }

  const authority = webUrl(issuer)
  const login = webUrl(loginUrl)
  const redirectUri = webUrl(nonBlank(env.VITE_COGNITO_REDIRECT_URI) ?? `${origin}/`)
  const logoutUri = webUrl(nonBlank(env.VITE_COGNITO_LOGOUT_URI) ?? `${origin}/`)
  const api = webUrl(nonBlank(env.VITE_API_BASE_URL) ?? origin)

  if (!authority || !login || !redirectUri || !logoutUri || !api) return { kind: 'configuration-error' }
  if (redirectUri.origin !== origin || logoutUri.origin !== origin) return { kind: 'configuration-error' }
  if (login.pathname !== '/' || api.pathname !== '/') return { kind: 'configuration-error' }

  return {
    kind: 'authenticated',
    config: {
      issuer: authority.href.replace(/\/+$/, ''),
      clientId,
      loginOrigin: login.origin,
      redirectUri: redirectUri.href,
      logoutUri: logoutUri.href,
      apiBaseUrl: api.origin,
    },
  }
}

function nonBlank(value: string | undefined) {
  const trimmed = value?.trim()
  return trimmed === '' ? undefined : trimmed
}

function webUrl(value: string) {
  try {
    const url = new URL(value)
    const loopback = isLoopbackHostname(url.hostname)
    if (url.protocol !== 'https:' && !(url.protocol === 'http:' && loopback)) return undefined
    if (url.username || url.password || url.search || url.hash) return undefined
    return url
  } catch {
    return undefined
  }
}
