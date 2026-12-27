import { courseQuizState, lessonState, needsOperator, retryPlan, trackedPhases } from './tracking'
import type { Tracking } from './tracking'

type Operation = Tracking['operations'][number]

function operation(id: string, change: Partial<Operation> = {}): Operation {
  return {
    id,
    parentJobId: null,
    targetId: id,
    kind: 'lesson_content',
    status: 'failed',
    operationVersion: 2,
    supersedesJobId: null,
    attemptCount: 3,
    maxAttempts: 3,
    availableAt: '',
    startedAt: null,
    completedAt: null,
    retryable: true,
    failureCode: 'retry_exhausted',
    ...change,
  }
}

function tracking(change: Partial<Tracking>): Tracking {
  return {
    requestId: 'request',
    generationAttempt: 1,
    revision: '1',
    observedAt: '',
    pipelineStatus: 'running',
    title: '',
    courseId: 'course',
    createdAt: '',
    completedAt: null,
    isOutOfScope: false,
    requirementsStatus: 'completed',
    historyComplete: true,
    contentComplete: false,
    hasCourseQuiz: false,
    contentAvailability: 'partial',
    hasActiveWork: true,
    reconciliation: 'none',
    counts: {
      modules: 1,
      plansReady: 1,
      lessonsAvailable: 1,
      lessonsExpected: 3,
      jobsActive: 1,
      jobsFailed: 0,
      jobsCompleted: 0,
    },
    phases: [],
    modules: [],
    operations: [],
    ...change,
  }
}

test('keeps the brief under way until both of its operations are done', () => {
  const brief = (questionnaire: string, finalize: string) =>
    trackedPhases(
      tracking({
        phases: [
          { kind: 'brief_questionnaire', status: questionnaire },
          { kind: 'brief_finalize', status: finalize },
        ] as Tracking['phases'],
      }),
    )[0]?.state

  expect(brief('completed', 'running')).toBe('active')
  expect(brief('completed', 'pending')).toBe('waiting')
  expect(brief('completed', 'failed')).toBe('failed')
  expect(brief('completed', 'completed')).toBe('done')
})

test('reads the state of a lesson from its content first, then from its operation', () => {
  const current = tracking({
    operations: [operation('written'), operation('failed'), operation('queued', { status: 'queued' })],
  })
  const state = (id: string, hasContent = false) =>
    lessonState(current, { id, title: '', order: 1, hasContent })

  expect(state('written', true)).toBe('done')
  expect(state('failed')).toBe('failed')
  expect(state('queued')).toBe('waiting')
  expect(state('unplanned')).toBe('waiting')
  expect(courseQuizState(tracking({ hasCourseQuiz: true }))).toBe('done')
})

test('retries only what the server allows, and names the lessons when nothing else failed', () => {
  expect(retryPlan(tracking({ operations: [operation('a', { retryable: false })] }))).toBeUndefined()
  expect(retryPlan(tracking({ operations: [operation('a')] }))?.action).toBe('Relancer la leçon')
  expect(retryPlan(tracking({ operations: [operation('a'), operation('b')] }))).toMatchObject({
    action: 'Relancer les 2 leçons',
    operations: [
      { jobId: 'a', operationVersion: 2 },
      { jobId: 'b', operationVersion: 2 },
    ],
  })
  expect(
    retryPlan(tracking({ operations: [operation('a'), operation('b', { kind: 'module_quiz' })] }))?.action,
  ).toBe('Relancer ce qui a échoué')
})

test('tells a refusal of the provider from a failure that can be retried', () => {
  expect(needsOperator(tracking({ operations: [operation('a')] }))).toBe(false)
  expect(
    needsOperator(
      tracking({
        operations: [operation('a', { retryable: false, failureCode: 'operator_action_required' })],
      }),
    ),
  ).toBe(true)
})
