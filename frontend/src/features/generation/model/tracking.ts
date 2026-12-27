import type { components } from '@/shared/api/schema.gen'
import type { RetryOperation } from './generation'

type Schemas = components['schemas']
type Operation = Schemas['TrackingOperation']
type PhaseStatus = Schemas['GenerationTracking']['phases'][number]['status']

export type Tracking = Schemas['GenerationTracking']
export type TrackingModule = Schemas['TrackingModule']
export type TrackingLesson = Schemas['TrackingLesson']
export type WorkState = 'done' | 'active' | 'waiting' | 'failed'

const phases: { label: string; kinds: Operation['kind'][] }[] = [
  { label: 'Brief', kinds: ['brief_questionnaire', 'brief_finalize'] },
  { label: 'Modules', kinds: ['architecture'] },
  { label: 'Plan des leçons', kinds: ['lesson_plan'] },
  { label: 'Leçons', kinds: ['lesson_content'] },
  { label: 'Quiz des modules', kinds: ['module_quiz'] },
  { label: 'Quiz final', kinds: ['course_quiz'] },
]

const phaseStates: Record<PhaseStatus, WorkState> = {
  pending: 'waiting',
  blocked: 'waiting',
  queued: 'active',
  running: 'active',
  retry_scheduled: 'active',
  awaiting_clarification: 'active',
  completed: 'done',
  failed: 'failed',
  cancelled: 'failed',
}

/** A queued operation has not started: only its phase counts as under way. */
const operationStates: Record<Operation['status'], WorkState> = { ...phaseStates, queued: 'waiting' }

export function trackedPhases(tracking: Tracking) {
  return phases.map(({ label, kinds }) => {
    const states = tracking.phases
      .filter((phase) => kinds.includes(phase.kind))
      .map((phase) => phaseStates[phase.status])
    const state: WorkState =
      (['failed', 'active'] as const).find((candidate) => states.includes(candidate)) ??
      (states.length && states.every((candidate) => candidate === 'done') ? 'done' : 'waiting')
    return { label, state }
  })
}

export function lessonState(tracking: Tracking, lesson: TrackingLesson) {
  return lesson.hasContent ? 'done' : operationState(tracking, 'lesson_content', lesson.id)
}

export function moduleQuizState(tracking: Tracking, module: TrackingModule) {
  return module.hasQuiz ? 'done' : operationState(tracking, 'module_quiz', module.id)
}

export function courseQuizState(tracking: Tracking) {
  return tracking.hasCourseQuiz ? 'done' : operationState(tracking, 'course_quiz', tracking.courseId)
}

function operationState(tracking: Tracking, kind: Operation['kind'], targetId: string | null): WorkState {
  const operation = tracking.operations.find((item) => item.kind === kind && item.targetId === targetId)
  return operation ? operationStates[operation.status] : 'waiting'
}

export function isTrackingActive({ hasActiveWork, pipelineStatus }: Tracking) {
  return hasActiveWork || pipelineStatus === 'queued' || pipelineStatus === 'running'
}

/** The server says what can start again. One button covers all of it. */
export function retryPlan(tracking: Tracking) {
  const failed = tracking.operations.filter((operation) => operation.retryable)
  if (!failed.length) return undefined
  const operations = failed.map<RetryOperation>(({ id, operationVersion }) => ({
    jobId: id,
    operationVersion,
  }))
  if (failed.some((operation) => operation.kind !== 'lesson_content')) {
    return {
      operations,
      title: 'La génération s’est arrêtée avant la fin',
      action: 'Relancer ce qui a échoué',
    }
  }
  return failed.length === 1
    ? { operations, title: 'Une leçon n’a pas pu être écrite', action: 'Relancer la leçon' }
    : {
        operations,
        title: `${failed.length} leçons n’ont pas pu être écrites`,
        action: `Relancer les ${failed.length} leçons`,
      }
}

/** The provider refused the work itself: only the operator can repair it. */
export function needsOperator(tracking: Tracking) {
  return tracking.operations.some(
    (operation) => operation.status === 'failed' && operation.failureCode === 'operator_action_required',
  )
}
