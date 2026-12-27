import type { ComponentType, ReactNode } from 'react'
import { BookOpen, CircleAlert, CircleCheck, CircleDashed, LoaderCircle, RotateCcw } from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import { useGenerationTracking } from '../hooks/use-generation'
import type { GenerationTransport } from '../hooks/use-generation'
import {
  courseQuizState,
  lessonState,
  moduleQuizState,
  needsOperator,
  retryPlan,
  trackedPhases,
} from '../model/tracking'
import type { Tracking, WorkState } from '../model/tracking'
import { RequestAlert, Waiting } from './messages'
import { Steps } from './steps'

/** The page that uses this view knows the addresses. */
export interface CourseLinkProps {
  courseId: string
  /** Without a lesson, the link opens the course itself. */
  lessonId?: string
  className?: string
  children: ReactNode
}

export function TrackingView({
  transport,
  requestId,
  CourseLink,
}: {
  transport: GenerationTransport
  requestId: string
  CourseLink: ComponentType<CourseLinkProps>
}) {
  const { tracking, retry } = useGenerationTracking(transport, requestId)
  const refetch = () => void tracking.refetch()
  const { data, error } = tracking
  if (!data) {
    return error ? (
      <RequestAlert error={error} retry={refetch} />
    ) : (
      <Waiting>Chargement du suivi de la génération…</Waiting>
    )
  }

  const { courseId, counts } = data
  return (
    <div className="grid gap-6">
      <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
        <h1 className="text-2xl font-semibold tracking-tight">{data.title || 'Ta formation'}</h1>
        {courseId && counts.lessonsAvailable > 0 && (
          <Button asChild variant={data.pipelineStatus === 'completed' ? 'default' : 'outline'}>
            <CourseLink courseId={courseId}>
              <BookOpen aria-hidden="true" />
              Ouvrir la formation
            </CourseLink>
          </Button>
        )}
      </div>
      <Steps current={data.pipelineStatus === 'completed' ? 4 : 3} />
      {error && <RequestAlert error={error} retry={refetch} />}
      <Situation tracking={data} busy={retry.isPending} retry={retry.mutate} />
      {retry.error && <RequestAlert error={retry.error} />}
      <GenerationProgress tracking={data} />

      {data.modules.map((module) => (
        <section key={module.id} className="grid gap-2">
          <h2 className="font-semibold">
            {module.order}. {module.title}
          </h2>
          <ul className="divide-y border-t text-sm">
            {module.lessons.map((lesson) => (
              <WorkRow key={lesson.id} label={lesson.title} state={lessonState(data, lesson)}>
                {courseId && lesson.hasContent && (
                  <CourseLink
                    courseId={courseId}
                    lessonId={lesson.id}
                    className="inline-flex min-h-11 items-center px-1 font-medium underline underline-offset-4"
                  >
                    Lire<span className="sr-only"> : {lesson.title}</span>
                  </CourseLink>
                )}
              </WorkRow>
            ))}
            <WorkRow label="Quiz du module" state={moduleQuizState(data, module)} />
          </ul>
        </section>
      ))}
      {data.modules.length > 0 && (
        <ul className="border-t text-sm">
          <WorkRow label="Quiz final" state={courseQuizState(data)} />
        </ul>
      )}
    </div>
  )
}

/** What the learner can do now: come back later, start the failures again, or wait for a repair. */
function Situation({
  tracking,
  busy,
  retry,
}: {
  tracking: Tracking
  busy: boolean
  retry: (operations: NonNullable<ReturnType<typeof retryPlan>>['operations']) => void
}) {
  const plan = retryPlan(tracking)
  const ready = tracking.counts.lessonsAvailable
  const kept = ready > 0 ? 'Les leçons prêtes restent lisibles.' : 'Ton brief est conservé.'
  if (plan) {
    return (
      <Alert variant="destructive">
        <AlertDescription className="gap-3">
          <div>
            <p className="text-base font-semibold">{plan.title}</p>
            <p>{kept} Relancer ne refait que ce qui manque.</p>
          </div>
          <Button type="button" disabled={busy} onClick={() => retry(plan.operations)}>
            <RotateCcw aria-hidden="true" />
            {busy ? 'Relance en cours…' : plan.action}
          </Button>
        </AlertDescription>
      </Alert>
    )
  }
  if (needsOperator(tracking) || tracking.reconciliation === 'attention_required') {
    return (
      <Alert variant="destructive">
        <AlertDescription>
          <p className="text-base font-semibold">La génération est bloquée</p>
          <p>
            Le problème vient du service, pas de ta demande : relancer d’ici ne suffirait pas. {kept} Reviens
            plus tard.
          </p>
        </AlertDescription>
      </Alert>
    )
  }
  const text =
    tracking.pipelineStatus === 'completed'
      ? 'Ta formation est prête.'
      : tracking.pipelineStatus === 'failed' || tracking.pipelineStatus === 'partial'
        ? `La génération s’est arrêtée avant la fin. ${kept}`
        : `Tu peux fermer cette page : la génération continue.${
            ready > 0 ? ' Les leçons prêtes se lisent dès maintenant.' : ''
          }`
  return <p className="text-[0.9375rem] leading-relaxed text-muted-foreground">{text}</p>
}

function GenerationProgress({ tracking }: { tracking: Tracking }) {
  const { lessonsAvailable, lessonsExpected } = tracking.counts
  return (
    <section aria-label="Avancement" className="grid gap-4 rounded-xl border bg-card p-5">
      <div className="grid gap-2.5">
        <p role="status" className="font-semibold">
          {lessonsExpected === null
            ? 'Le plan de la formation est en préparation'
            : `${lessonsAvailable} ${lessonsAvailable > 1 ? 'leçons prêtes' : 'leçon prête'} sur ${lessonsExpected}`}
        </p>
        {lessonsExpected !== null && lessonsExpected > 0 && (
          <Progress aria-label="Leçons prêtes" value={(lessonsAvailable * 100) / lessonsExpected} />
        )}
      </div>
      <ol aria-label="Étapes de la génération" className="flex flex-wrap gap-x-5 gap-y-2.5 text-sm">
        {trackedPhases(tracking).map(({ label, state }) => (
          <li
            key={label}
            className={`flex items-center gap-1.5 ${
              state === 'active' ? 'font-semibold' : state === 'waiting' ? 'text-muted-foreground' : ''
            }`}
          >
            <WorkIcon state={state} />
            {label}
            <span className="sr-only"> : {stateLabels[state]}</span>
          </li>
        ))}
      </ol>
    </section>
  )
}

function WorkRow({ label, state, children }: { label: string; state: WorkState; children?: ReactNode }) {
  return (
    <li className="flex min-h-12 items-center gap-2.5">
      <WorkIcon state={state} />
      <span className="min-w-0 flex-1 py-1.5">{label}</span>
      <span className={`text-[0.8125rem] ${children && state === 'done' ? 'sr-only' : stateColors[state]}`}>
        {stateLabels[state]}
      </span>
      {children}
    </li>
  )
}

const stateLabels: Record<WorkState, string> = {
  done: 'Prêt',
  active: 'En cours d’écriture',
  waiting: 'En attente',
  failed: 'Échec',
}

const stateColors: Record<WorkState, string> = {
  done: 'text-success',
  active: 'text-info',
  waiting: 'text-muted-foreground',
  failed: 'text-destructive',
}

const stateIcons = {
  done: CircleCheck,
  active: LoaderCircle,
  waiting: CircleDashed,
  failed: CircleAlert,
}

function WorkIcon({ state }: { state: WorkState }) {
  const Icon = stateIcons[state]
  return (
    <Icon
      aria-hidden="true"
      className={`size-4 flex-none ${stateColors[state]} ${state === 'active' ? 'motion-safe:animate-spin' : ''}`}
    />
  )
}
