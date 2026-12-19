import { Button } from '@/components/ui/button'
import { ThemeSelect } from '@/components/ui/theme-select'
import { AuthConfigurationError, CognitoSession } from '@/features/authentication/components/cognito-session'
import { readApplicationMode } from '@/features/authentication/model/auth-config'

export function HomeRoute() {
  const mode = readApplicationMode({ ...import.meta.env, DEV: false }, window.location.origin)
  if (mode.kind !== 'authenticated') return <AuthConfigurationError />

  return (
    <CognitoSession config={mode.config} mockHref={undefined}>
      {(session) => (
        <main className="mx-auto max-w-5xl px-6 py-6">
          <header className="flex flex-wrap items-center justify-between gap-4">
            <h1 className="text-xl font-semibold">Course AI</h1>
            <div className="flex items-center gap-3">
              <ThemeSelect />
              <Button variant="outline" type="button" onClick={session.signOut}>
                Se déconnecter
              </Button>
            </div>
          </header>
        </main>
      )}
    </CognitoSession>
  )
}
