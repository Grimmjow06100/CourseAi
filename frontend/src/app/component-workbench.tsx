import { useMemo, useState } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { FlaskConical, GraduationCap, LogOut, Plug } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { ThemeSelect } from '@/components/ui/theme-select'
import type { VerifiedApiSession } from '@/features/authentication/cognito-session'
import { createApiGenerationTransport } from '@/features/generation/generation-api'
import { createMockGenerationTransport } from '@/features/generation/generation-mock'
import { GenerationPlayground } from '@/features/generation/generation-playground'

type Source = 'mock' | 'api'

export function ComponentWorkbench({
  session,
  apiLoginHref,
}: {
  session?: VerifiedApiSession
  apiLoginHref?: string | undefined
}) {
  const [selectedSource, setSelectedSource] = useState<Source>(() => (session ? 'api' : 'mock'))
  const [thread, setThread] = useState(0)
  const source = session ? selectedSource : 'mock'

  function restart() {
    setThread((current) => current + 1)
  }

  return (
    <div className="gen-workbench">
      <header className="gen-topbar">
        <div className="gen-topbar-inner">
          <div className="gen-brand">
            <span className="gen-brand-mark" aria-hidden="true">
              <GraduationCap size={21} strokeWidth={2} />
            </span>
            <span className="gen-brand-name">Course AI</span>
            <span className="gen-workbench-label">Atelier de composants</span>
          </div>
          <div className="gen-topbar-actions">
            <ThemeSelect />
            {session && (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                className="gen-sign-out"
                aria-label="Se déconnecter"
                title="Se déconnecter"
                onClick={session.signOut}
              >
                <LogOut size={16} aria-hidden="true" />
                <span>Se déconnecter</span>
              </Button>
            )}
          </div>
        </div>
      </header>
      <main className="gen-main">
        <header className="gen-page-header">
          <div>
            <h1>Chat de génération</h1>
            <p className="gen-page-description">Du sujet au brief de formation, une question à la fois.</p>
          </div>
          <div className="gen-source-wrap">
            <p className="gen-source-title" id="generation-source">
              Source des données
            </p>
            <div className="gen-source-switch" role="group" aria-labelledby="generation-source">
              <Button
                type="button"
                size="sm"
                variant={source === 'mock' ? 'secondary' : 'ghost'}
                aria-pressed={source === 'mock'}
                onClick={() => setSelectedSource('mock')}
              >
                <FlaskConical size={15} aria-hidden="true" />
                Données mock
              </Button>
              {apiLoginHref ? (
                <Button asChild size="sm" variant="ghost">
                  <a href={apiLoginHref} aria-label="API · Se connecter">
                    <Plug size={15} aria-hidden="true" />
                    API
                  </a>
                </Button>
              ) : (
                <Button
                  type="button"
                  size="sm"
                  variant={source === 'api' ? 'secondary' : 'ghost'}
                  aria-pressed={source === 'api'}
                  aria-describedby={session ? undefined : 'generation-source-hint'}
                  disabled={!session}
                  onClick={() => setSelectedSource('api')}
                >
                  <Plug size={15} aria-hidden="true" />
                  API
                </Button>
              )}
            </div>
            {!session && !apiLoginHref && (
              <p className="gen-source-hint" id="generation-source-hint">
                Session Cognito requise pour le mode API.
              </p>
            )}
          </div>
        </header>

        <WorkbenchConversation
          key={`${source}-${thread}`}
          source={source}
          session={session}
          restart={restart}
        />
      </main>
    </div>
  )
}

function WorkbenchConversation({
  source,
  session,
  restart,
}: {
  source: Source
  session: VerifiedApiSession | undefined
  restart: () => void
}) {
  const [queryClient] = useState(() => new QueryClient())
  const [mockTransport] = useState(createMockGenerationTransport)
  const accessToken = session?.accessToken
  const apiBaseUrl = session?.apiBaseUrl
  const transport = useMemo(
    () =>
      source === 'api' && apiBaseUrl && accessToken
        ? createApiGenerationTransport(apiBaseUrl, accessToken)
        : mockTransport,
    [source, apiBaseUrl, accessToken, mockTransport],
  )

  return (
    <QueryClientProvider client={queryClient}>
      <GenerationPlayground source={source} transport={transport} restart={restart} />
    </QueryClientProvider>
  )
}
