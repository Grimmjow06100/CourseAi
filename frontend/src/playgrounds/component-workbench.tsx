import { useMemo, useState } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { BookOpen, FlaskConical, GraduationCap, LogOut, MessageCircle, Plug } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { ThemeSelect } from '@/components/ui/theme-select'
import { createApiCourseTransport } from '@/features/course-reader/api/course-api'
import { createApiQuizTransport } from '@/features/quiz/api/quiz-api'
import type { VerifiedApiSession } from '@/features/authentication/model/verified-session'
import { createMockCourseTransport, mockCourseId } from './course/course-mock'
import { CoursePlayground } from './course/course-playground'
import { createApiGenerationTransport } from './generation/generation-api'
import { createMockGenerationTransport } from './generation/generation-mock'
import { GenerationPlayground } from './generation/generation-playground'

type Source = 'mock' | 'api'

const views = {
  chat: {
    title: 'Chat de génération',
    description: 'Du sujet au brief de formation, une question à la fois.',
  },
  course: { title: 'Lecteur de formation', description: 'Leçons, quiz et progression.' },
}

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
  // The API reader needs a generated course. The mock one is always available.
  const [openedCourse, setOpenedCourse] = useState<Record<Source, string | undefined>>({
    mock: mockCourseId,
    api: undefined,
  })
  const [reading, setReading] = useState(false)
  const courseId = openedCourse[source]
  const view = reading && courseId ? 'course' : 'chat'

  function openCourse(id: string) {
    setOpenedCourse((current) => ({ ...current, [source]: id }))
    setReading(true)
  }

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
            <h1>{views[view].title}</h1>
            <p className="gen-page-description">{views[view].description}</p>
            <div className="gen-source-switch mt-3" role="group" aria-label="Vue de l’atelier">
              <Button
                type="button"
                size="sm"
                variant={view === 'chat' ? 'secondary' : 'ghost'}
                aria-pressed={view === 'chat'}
                onClick={() => setReading(false)}
              >
                <MessageCircle size={15} aria-hidden="true" />
                Chat
              </Button>
              <Button
                type="button"
                size="sm"
                variant={view === 'course' ? 'secondary' : 'ghost'}
                aria-pressed={view === 'course'}
                disabled={!courseId}
                onClick={() => setReading(true)}
              >
                <BookOpen size={15} aria-hidden="true" />
                Lecteur
              </Button>
            </div>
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
          courseId={view === 'course' ? courseId : undefined}
          openCourse={openCourse}
        />
      </main>
    </div>
  )
}

function WorkbenchConversation({
  source,
  session,
  restart,
  courseId,
  openCourse,
}: {
  source: Source
  session: VerifiedApiSession | undefined
  restart: () => void
  courseId: string | undefined
  openCourse: (courseId: string) => void
}) {
  const [queryClient] = useState(() => new QueryClient())
  const [mockTransport] = useState(() => ({
    generation: createMockGenerationTransport(mockCourseId),
    course: createMockCourseTransport(),
  }))
  const accessToken = session?.accessToken
  const apiBaseUrl = session?.apiBaseUrl
  const transport = useMemo(
    () =>
      source === 'api' && apiBaseUrl && accessToken
        ? {
            generation: createApiGenerationTransport(apiBaseUrl, accessToken),
            course: {
              ...createApiCourseTransport(apiBaseUrl, accessToken),
              ...createApiQuizTransport(apiBaseUrl, accessToken),
            },
          }
        : mockTransport,
    [source, apiBaseUrl, accessToken, mockTransport],
  )

  return (
    <QueryClientProvider client={queryClient}>
      {/* The conversation stays mounted, so it is found again when leaving the reader. */}
      <div hidden={Boolean(courseId)}>
        <GenerationPlayground
          source={source}
          transport={transport.generation}
          restart={restart}
          openCourse={openCourse}
        />
      </div>
      {courseId && <CoursePlayground courseId={courseId} transport={transport.course} />}
    </QueryClientProvider>
  )
}
