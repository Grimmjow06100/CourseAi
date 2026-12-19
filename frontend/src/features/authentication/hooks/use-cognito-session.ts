import { useEffect, useState } from 'react'
import { useAuth } from 'react-oidc-context'
import type { AuthConfig } from '../model/auth-config'

export function clearCallbackUrl() {
  const url = new URL(window.location.href)
  if (!url.searchParams.has('state')) return
  for (const key of ['code', 'state', 'session_state', 'iss', 'error', 'error_description', 'error_uri']) {
    url.searchParams.delete(key)
  }
  window.history.replaceState(window.history.state, '', url.href)
}

export function useCognitoSession(config: AuthConfig) {
  const auth = useAuth()
  const [leaving, setLeaving] = useState(false)

  useEffect(() => {
    if (!auth.isLoading && auth.error) clearCallbackUrl()
  }, [auth.isLoading, auth.error])

  async function signOut() {
    setLeaving(true)
    const url = new URL('/logout', config.loginOrigin)
    url.searchParams.set('client_id', config.clientId)
    url.searchParams.set('logout_uri', config.logoutUri)
    try {
      await auth.revokeTokens(['refresh_token'])
    } finally {
      try {
        await auth.removeUser()
      } finally {
        window.location.assign(url.href)
      }
    }
  }

  return { auth, leaving, signOut }
}
