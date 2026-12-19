import type { ReactNode } from 'react'
import { WebStorageStateStore } from 'oidc-client-ts'
import { AuthProvider } from 'react-oidc-context'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { ThemeSelect } from '@/components/ui/theme-select'
import type { AuthConfig } from '../model/auth-config'
import type { VerifiedApiSession } from '../model/verified-session'
import { clearCallbackUrl, useCognitoSession } from '../hooks/use-cognito-session'
import { useVerifiedApiSession } from '../hooks/use-verified-api-session'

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
  const { auth, leaving, signOut } = useCognitoSession(config)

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
  const { acceptedToken, result, retry } = useVerifiedApiSession(apiBaseUrl, token)
  if (acceptedToken !== undefined) {
    return children({ apiBaseUrl, accessToken: acceptedToken, signOut: onSignOut })
  }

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
          <Button type="button" onClick={retry}>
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
