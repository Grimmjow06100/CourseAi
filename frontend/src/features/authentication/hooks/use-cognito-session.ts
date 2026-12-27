import { useEffect, useState } from 'react'
import type { User } from 'oidc-client-ts'
import { useAuth } from 'react-oidc-context'
import type { AuthConfig } from '../model/auth-config'
import { returnPath, returnState } from '../model/return-path'

export function clearCallbackUrl() {
  const url = new URL(window.location.href)
  if (!url.searchParams.has('state')) return
  for (const key of ['code', 'state', 'session_state', 'iss', 'error', 'error_description', 'error_uri']) {
    url.searchParams.delete(key)
  }
  window.history.replaceState(window.history.state, '', url.href)
}

export function leaveCallback(user: User | undefined) {
  const path = returnPath(user?.state, window.location.origin)
  if (path) window.history.replaceState(window.history.state, '', path)
  else clearCallbackUrl()
}

export function useCognitoSession(config: AuthConfig) {
  const auth = useAuth()
  const [leaving, setLeaving] = useState(false)
  const [refused, setRefused] = useState(false)

  useEffect(() => {
    if (!auth.isLoading && auth.error) clearCallbackUrl()
  }, [auth.isLoading, auth.error])

  function signIn() {
    const state = returnState(window.location)
    // The provider keeps the failure in `auth.error`, which the sign-in screen shows.
    void auth.signinRedirect(state && { state }).catch(() => undefined)
  }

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

  return {
    auth,
    leaving,
    expired: refused || Boolean(auth.user?.expired),
    signIn,
    signOut,
    expire: () => setRefused(true),
  }
}
