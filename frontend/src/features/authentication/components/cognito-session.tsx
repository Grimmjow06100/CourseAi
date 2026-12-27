import type { ReactNode } from 'react'
import { WebStorageStateStore } from 'oidc-client-ts'
import { AuthProvider } from 'react-oidc-context'
import { GraduationCap } from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { ThemeSelect } from '@/components/ui/theme-select'
import { usePageTitle } from '@/shared/lib/use-page-title'
import type { AuthConfig } from '../model/auth-config'
import type { VerifiedApiSession } from '../model/verified-session'
import { leaveCallback, useCognitoSession } from '../hooks/use-cognito-session'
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
      onSigninCallback={leaveCallback}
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
  const { auth, leaving, expired, signIn, signOut, expire } = useCognitoSession(config)

  if (leaving || auth.isLoading || auth.activeNavigator === 'signinRedirect') {
    return (
      <SessionScreen title={leaving ? 'Déconnexion' : 'Connexion en cours'}>
        <p role="status">Un instant…</p>
      </SessionScreen>
    )
  }
  const user = auth.user
  const token = auth.isAuthenticated && !expired ? user?.access_token : undefined
  if (!token || !user) {
    return (
      <SessionScreen title={expired ? 'Ta session a expiré' : 'Connexion'}>
        <p className="text-muted-foreground">
          {expired
            ? 'Reconnecte-toi pour continuer. Tu reviendras à la page où tu étais.'
            : 'Connecte-toi pour créer des formations et retrouver ta progression.'}
        </p>
        {auth.error && (
          <Alert variant="destructive">
            <AlertDescription>La connexion a échoué. Tu peux réessayer.</AlertDescription>
          </Alert>
        )}
        <Button type="button" className="w-full" onClick={signIn}>
          {expired ? 'Se reconnecter' : 'Se connecter'}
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
      onSignIn={signIn}
      onExpire={expire}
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
  onSignIn,
  onExpire,
  onSignOut,
  children,
}: {
  apiBaseUrl: string
  token: string
  mockHref: string | undefined
  onSignIn: () => void
  onExpire: () => void
  onSignOut: () => void
  children: (session: VerifiedApiSession) => ReactNode
}) {
  const { acceptedToken, result, retry } = useVerifiedApiSession(apiBaseUrl, token)
  if (acceptedToken !== undefined) {
    return children({ apiBaseUrl, accessToken: acceptedToken, signOut: onSignOut, expire: onExpire })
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
        {result === 'rejected' && (
          <Button type="button" onClick={onSignIn}>
            Se reconnecter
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
  usePageTitle(title)
  return (
    <main className="relative grid min-h-dvh place-items-center px-4 py-16">
      <div className="absolute end-4 top-4">
        <ThemeSelect />
      </div>
      <Card className="w-full max-w-sm">
        <CardHeader className="gap-5">
          <p className="flex items-center gap-2 text-sm font-semibold">
            <GraduationCap className="size-5 text-brand" aria-hidden="true" />
            Course AI
          </p>
          <h1 className="text-xl font-semibold">{title}</h1>
        </CardHeader>
        <CardContent className="space-y-5">{children}</CardContent>
      </Card>
    </main>
  )
}
