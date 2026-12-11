import { useEffect, useState } from 'react'
import type { ReactNode } from 'react'
import { WebStorageStateStore } from 'oidc-client-ts'
import { AuthProvider, useAuth } from 'react-oidc-context'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { ThemeSelect } from '@/components/ui/theme-select'
import type { AuthConfig } from './auth-config'
import { verifyApiSession } from './session-api'

export interface VerifiedApiSession {
  apiBaseUrl: string
  accessToken: string
  signOut: () => void
}

interface CognitoSessionProps {
  config: AuthConfig
  mockHref: string | undefined
  children: (session: VerifiedApiSession) => ReactNode
}

export function CognitoSession({ config, mockHref, children }: CognitoSessionProps) {
  return (
    <AuthProvider
      authority={config.issuer}
      client_id={config.clientId}
      redirect_uri={config.redirectUri}
      response_type="code"
      scope="openid"
      loadUserInfo={false}
      automaticSilentRenew
      requestTimeoutInSeconds={8}
      revokeTokenTypes={['refresh_token']}
      stateStore={new WebStorageStateStore({ store: window.sessionStorage })}
      userStore={new WebStorageStateStore({ store: window.sessionStorage })}
      onSigninCallback={clearCallbackUrl}
    >
      <SessionGate config={config} mockHref={mockHref}>
        {children}
      </SessionGate>
    </AuthProvider>
  )
}

function clearCallbackUrl() {
  const url = new URL(window.location.href)
  if (!url.searchParams.has('state')) return
  for (const key of ['code', 'state', 'session_state', 'iss', 'error', 'error_description', 'error_uri']) {
    url.searchParams.delete(key)
  }
  window.history.replaceState(window.history.state, '', url.href)
}

export function AuthConfigurationError() {
  return (
    <SessionScreen title="Connexion indisponible">
      <Alert variant="destructive">
        <AlertDescription>
          Renseigne la configuration Cognito de cette application avant de te connecter.
        </AlertDescription>
      </Alert>
    </SessionScreen>
  )
}

function SessionGate({ config, mockHref, children }: CognitoSessionProps) {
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

  if (leaving || auth.isLoading || auth.activeNavigator === 'signinRedirect') {
    return (
      <SessionScreen title={leaving ? 'Déconnexion' : 'Connexion en cours'}>
        <p role="status">Un instant…</p>
      </SessionScreen>
    )
  }
  const user = auth.user
  const token = auth.isAuthenticated && !user?.expired ? user?.access_token : undefined
  if (!token || !user) {
    return (
      <SessionScreen title="Connexion à Course AI">
        {auth.error && (
          <Alert variant="destructive">
            <AlertDescription>La connexion a échoué. Tu peux réessayer.</AlertDescription>
          </Alert>
        )}
        <Button type="button" onClick={() => void auth.signinRedirect()}>
          Se connecter
        </Button>
        {mockHref && <MockWorkbenchLink href={mockHref} />}
      </SessionScreen>
    )
  }
  return (
    <VerifiedSession
      key={`${config.apiBaseUrl}:${user.profile.sub}`}
      apiBaseUrl={config.apiBaseUrl}
      token={token}
      mockHref={mockHref}
      onSignOut={() => void signOut().catch(() => undefined)}
    >
      {children}
    </VerifiedSession>
  )
}

function VerifiedSession({
  apiBaseUrl,
  token,
  mockHref,
  onSignOut,
  children,
}: {
  apiBaseUrl: string
  token: string
  mockHref: string | undefined
  onSignOut: () => void
  children: (session: VerifiedApiSession) => ReactNode
}) {
  const [attempt, setAttempt] = useState(0)
  const [check, setCheck] = useState<{
    token: string
    attempt: number
    result: Awaited<ReturnType<typeof verifyApiSession>>
  }>()

  useEffect(() => {
    const controller = new AbortController()
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(8000)])
    void verifyApiSession(apiBaseUrl, token, signal).then(
      (result) => {
        if (!controller.signal.aborted) setCheck({ token, attempt, result })
      },
      () => {
        if (!controller.signal.aborted) setCheck({ token, attempt, result: 'unavailable' })
      },
    )
    return () => controller.abort()
  }, [apiBaseUrl, attempt, token])

  // Keep the accepted token during verification of a renewal for this principal.
  if (check?.result === 'accepted') {
    return children({ apiBaseUrl, accessToken: check.token, signOut: onSignOut })
  }
  const result = check?.token === token && check.attempt === attempt ? check.result : undefined

  return (
    <SessionScreen title="Vérification de la session">
      {result ? (
        <Alert variant="destructive">
          <AlertDescription>
            {result === 'rejected' ? 'L’API a refusé la session.' : 'L’API est temporairement indisponible.'}
          </AlertDescription>
        </Alert>
      ) : (
        <p role="status">Connexion à l’API…</p>
      )}
      <div className="flex flex-wrap gap-3">
        {result === 'unavailable' && (
          <Button type="button" onClick={() => setAttempt((previous) => previous + 1)}>
            Réessayer
          </Button>
        )}
        <Button type="button" variant="outline" onClick={onSignOut}>
          Se déconnecter
        </Button>
      </div>
      {mockHref && <MockWorkbenchLink href={mockHref} />}
    </SessionScreen>
  )
}

function MockWorkbenchLink({ href }: { href: string }) {
  return (
    <p>
      <Button asChild variant="link" className="text-muted-foreground h-auto p-0 underline">
        <a href={href}>Ouvrir le playground en mode mock</a>
      </Button>
    </p>
  )
}

function SessionScreen({ title, children }: { title: string; children: ReactNode }) {
  return (
    <main className="relative grid min-h-dvh place-items-center px-4 py-16">
      <div className="absolute end-4 top-4">
        <ThemeSelect />
      </div>
      <Card className="w-full max-w-sm">
        <CardHeader>
          <h1 className="text-xl font-semibold">{title}</h1>
        </CardHeader>
        <CardContent className="space-y-5">{children}</CardContent>
      </Card>
    </main>
  )
}
