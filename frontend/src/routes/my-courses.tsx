import { useEffect, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate, useSearch } from '@tanstack/react-router'
import { ChevronLeft, ChevronRight, Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { CourseFilters } from '@/features/catalog/components/course-filters'
import { CourseList } from '@/features/catalog/components/course-list'
import { useCourseList } from '@/features/catalog/hooks/use-course-list'
import { isFiltered, visibleCourses } from '@/features/catalog/model/course-list'
import type { CoursePage, CourseView } from '@/features/catalog/model/course-list'
import { PendingRequests } from '@/features/generation/components/pending-requests'
import type { RequestLinkProps } from '@/features/generation/components/pending-requests'
import { usePendingRequests } from '@/features/generation/hooks/use-generation'
import { courseQueryKeys, generationQueryKeys } from '@/shared/api/query-keys'
import { usePageTitle } from '@/shared/lib/use-page-title'
import { CourseLink } from './course-link'
import { useProduct } from './layout/product-context'
import { ReadProblem } from './problem'

export function MyCoursesRoute() {
  usePageTitle('Mes formations')
  const view = useSearch({ from: '/product/main/' })
  const navigate = useNavigate()
  const client = useQueryClient()
  const { catalog, generations } = useProduct()
  const requests = usePendingRequests(generations)
  const courses = useCourseList(catalog, view)
  const heading = useRef<HTMLHeadingElement>(null)
  const [removed, setRemoved] = useState('')

  const pending = requests.data ?? []
  const filtered = isFiltered(view)

  // A request that starts its course or ends changes the list below it.
  const written = pending.map(({ requestId, courseId }) => `${requestId}:${courseId ?? ''}`).join()
  useEffect(() => {
    void client.invalidateQueries({ queryKey: courseQueryKeys.lists })
  }, [client, written])

  async function afterRemoval(message: string) {
    await Promise.all([
      client.invalidateQueries({ queryKey: courseQueryKeys.lists }),
      client.invalidateQueries({ queryKey: generationQueryKeys.list }),
    ])
    setRemoved(message)
    // The button that had the focus is gone with its row.
    heading.current?.focus()
  }

  return (
    <div className="grid gap-9">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 ref={heading} tabIndex={-1} className="text-2xl font-semibold tracking-tight outline-none">
          Mes formations
        </h1>
        <Button asChild>
          <Link to="/generate">
            <Plus aria-hidden="true" />
            Nouvelle formation
          </Link>
        </Button>
        <p role="status" className="sr-only">
          {removed}
        </p>
      </header>

      {requests.error && <ReadProblem error={requests.error} retry={() => void requests.refetch()} />}
      {pending.length > 0 && (
        <PendingRequests
          requests={pending}
          RequestLink={RequestLink}
          remove={async (requestId) => {
            await generations.remove(requestId)
            await afterRemoval('Demande supprimée.')
          }}
        />
      )}

      {courses.error ? (
        <ReadProblem error={courses.error} retry={() => void courses.refetch()} />
      ) : !courses.data || requests.isPending ? (
        <p role="status">Chargement de tes formations…</p>
      ) : (
        <Courses
          page={courses.data}
          view={view}
          pendingRequestIds={new Set(filtered ? [] : pending.map((request) => request.requestId))}
          writing={pending.filter((request) => request.courseId).length}
          firstVisit={!pending.length}
          change={(next) => void navigate({ to: '/', search: next, replace: true, resetScroll: false })}
          remove={async (courseId) => {
            await catalog.remove(courseId)
            await afterRemoval('Formation supprimée.')
          }}
        />
      )}
    </div>
  )
}

function Courses({
  page,
  view,
  pendingRequestIds,
  writing,
  firstVisit,
  change,
  remove,
}: {
  page: CoursePage
  view: CourseView
  pendingRequestIds: ReadonlySet<string>
  /** Courses already shown with the pending requests. */
  writing: number
  firstVisit: boolean
  change: (view: CourseView) => void
  remove: (courseId: string) => Promise<void>
}) {
  const filtered = isFiltered(view)
  const total = filtered ? page.totalItems : Math.max(page.totalItems - writing, 0)
  const courses = visibleCourses(page.items, pendingRequestIds)

  if (!total && !filtered) return firstVisit ? <FirstVisit /> : null

  return (
    <section className="grid gap-4">
      <h2 className="text-sm font-medium text-muted-foreground">
        {filtered ? `Résultats (${total})` : `Formations (${total})`}
      </h2>
      <CourseFilters view={view} change={change} />
      {courses.length > 0 ? (
        <CourseList courses={courses} CourseLink={CourseLink} remove={remove} />
      ) : (
        <div className="grid justify-items-start gap-3 py-6">
          <p role="status">
            {total ? 'Cette page n’a plus de formation.' : 'Aucune formation ne correspond à ta recherche.'}
          </p>
          <Button type="button" variant="outline" onClick={() => change({ sort: view.sort })}>
            Voir toutes les formations
          </Button>
        </div>
      )}
      {page.totalPages > 1 && (
        <nav aria-label="Pages" className="flex flex-wrap items-center justify-between gap-3">
          <PageLink view={view} page={page.page - 1} enabled={page.hasPrevious}>
            <ChevronLeft aria-hidden="true" />
            Précédentes
          </PageLink>
          <p className="text-sm text-muted-foreground">
            Page {page.page} sur {page.totalPages}
          </p>
          <PageLink view={view} page={page.page + 1} enabled={page.hasNext}>
            Suivantes
            <ChevronRight aria-hidden="true" />
          </PageLink>
        </nav>
      )}
    </section>
  )
}

function PageLink({
  view,
  page,
  enabled,
  children,
}: {
  view: CourseView
  page: number
  enabled: boolean
  children: ReactNode
}) {
  if (!enabled) {
    return (
      <Button type="button" variant="outline" disabled>
        {children}
      </Button>
    )
  }
  return (
    <Button asChild variant="outline">
      <Link to="/" search={{ ...view, page: page > 1 ? page : undefined }}>
        {children}
      </Link>
    </Button>
  )
}

function FirstVisit() {
  return (
    <section className="grid max-w-xl gap-2 py-6">
      <h2 className="text-xl font-semibold">Crée ta première formation</h2>
      <p className="leading-relaxed text-muted-foreground">
        Décris ce que tu veux apprendre en informatique. Course AI prépare les modules, écrit les leçons et
        ajoute un quiz à chaque étape.
      </p>
    </section>
  )
}

function RequestLink({ requestId, ...props }: RequestLinkProps) {
  return <Link to="/generations/$requestId" params={{ requestId }} {...props} />
}
