import { expect } from '@playwright/test'
import type { Page } from '@playwright/test'
import type { components } from '../../../src/shared/api/schema.gen'
import { courseFixture, courseId } from './course'
import { app } from './session'

type Schemas = components['schemas']
type Status = Schemas['GenerationStatusResponse']
type Tracking = Schemas['GenerationTracking']

export const requestId = 'e0000000-0000-4000-8000-000000000001'
export const prompt = 'Je veux déployer sur Kubernetes.'
const failedJob = 'f1000000-0000-4000-8000-000000000001'
const at = '2026-12-26T09:00:00Z'

type Step = 'analysis' | 'questions' | 'brief' | 'partial' | 'retried' | 'completed' | 'cancelled'

/** One request driven like the real API: the test changes the step, and the pages read it. */
export async function mockGeneration(page: Page, step: Step = 'analysis') {
  const server = { step, startKeys: [] as (string | undefined)[], retryKeys: [] as (string | undefined)[] }
  const url = `${app}/api/generations/${requestId}`

  await page.route(`${app}/api/generations`, async (route) => {
    if (route.request().method() !== 'POST') return route.fallback()
    expect(route.request().headers().authorization).toBe('Bearer fixture-access-token')
    expect(route.request().postDataJSON()).toEqual({ prompt })
    server.startKeys.push(route.request().headers()['idempotency-key'])
    await (server.startKeys.length === 1
      ? route.fulfill({ status: 503, json: { code: 'unavailable', message: 'unavailable' } })
      : route.fulfill({ status: 202, json: { requestId } }))
  })
  await page.route(`${url}/status`, async (route) => {
    await route.fulfill({ json: status(server.step) })
    if (server.step === 'analysis') server.step = 'questions'
  })
  await page.route(`${url}/requirements/answers`, async (route) => {
    expect(route.request().postDataJSON()).toEqual({
      requirementsVersion: 2,
      answers: [{ questionId: 'terminal', boolean: false }],
    })
    server.step = 'brief'
    await route.fulfill({ status: 202, json: { requestId } })
  })
  await page.route(`${url}/requirements/confirm`, async (route) => {
    expect(route.request().postDataJSON()).toEqual({
      requirementsVersion: 3,
      overrides: [{ fieldPath: 'targetLevel', value: 'advanced' }],
    })
    server.step = 'partial'
    await route.fulfill({ status: 202, json: { requestId } })
  })
  await page.route(`${url}/requirements/cancel`, async (route) => {
    server.step = 'cancelled'
    await route.fulfill({ status: 204 })
  })
  await page.route(`${url}/tracking`, async (route) => {
    await route.fulfill({ json: tracking(server.step) })
    if (server.step === 'retried') server.step = 'completed'
  })
  await page.route(`${url}/retry-failed`, async (route) => {
    expect(route.request().postDataJSON()).toEqual({
      operations: [{ jobId: failedJob, operationVersion: 1 }],
    })
    server.retryKeys.push(route.request().headers()['idempotency-key'])
    server.step = 'retried'
    await route.fulfill({
      status: 202,
      json: { requestId, replacements: [], revision: '9', generationAttempt: 1 },
    })
  })
  return server
}

const brief: Schemas['TargetBriefResponse'] = {
  version: 1,
  confirmedAt: null,
  title: 'Kubernetes pour le développeur backend',
  subject: 'Kubernetes',
  synopsis: 'Déployer et diagnostiquer une application.',
  language: 'fr',
  currentLevel: 'beginner',
  targetLevel: 'intermediate',
  goals: ['Déployer sans coupure'],
  learner: { audience: 'Développeur backend', role: null, context: null, priorExperience: [], setup: null },
  prerequisites: ['Construire une image Docker'],
  scope: {
    includedTopics: ['Sondes de santé'],
    excludedTopics: [],
    requiredTechnologies: [{ name: 'Kubernetes', version: null, usage: null }],
    forbiddenTechnologies: [],
    depth: 'practical',
  },
  assessment: { successCriteria: ['Livrer sans coupure'], certification: null },
  resolution: {
    confirmedByUser: false,
    needsDiagnostic: false,
    assumptions: [],
    conflicts: [],
    evidence: [],
  },
}

const requirements = {
  analysis: { version: 1, status: 'analyzing' },
  questions: { version: 2, status: 'awaiting_answer' },
  brief: { version: 3, status: 'ready_for_confirmation' },
  partial: { version: 4, status: 'completed' },
  retried: { version: 4, status: 'completed' },
  completed: { version: 4, status: 'completed' },
  cancelled: { version: 3, status: 'cancelled' },
} as const satisfies Record<Step, unknown>

function status(step: Step): Status {
  const { version, status: requirementsStatus } = requirements[step]
  const waiting = step === 'questions' || step === 'brief'
  const confirmed = requirementsStatus === 'completed'
  return {
    requestId,
    generationAttempt: 1,
    contentComplete: step === 'completed',
    failureCode: null,
    courseId: confirmed ? courseId : null,
    initialUserPrompt: prompt,
    pipelineStatus: pipelineStatus(step),
    courseStatus: null,
    currentStep: null,
    failureMessage: null,
    analysis: null,
    requirements: {
      version,
      status: requirementsStatus,
      draftBrief: brief,
      questionnaire:
        step === 'questions'
          ? {
              questions: [
                {
                  id: 'terminal',
                  type: 'boolean',
                  question: 'Pratiques-tu déjà dans un terminal ?',
                  required: true,
                  options: [],
                  dependsOn: null,
                  maxAnswers: 0,
                  targetFields: ['learner.priorExperience'],
                  priority: 1,
                },
              ],
            }
          : null,
      assumptions: [],
      conflicts: [],
    },
    confirmedBrief: confirmed ? brief : null,
    actionRequired: waiting
      ? {
          type: step === 'questions' ? 'submit_requirements_answers' : 'confirm_requirements',
          requirementsVersion: version,
          url: `/api/generations/${requestId}/requirements/${step === 'questions' ? 'answers' : 'confirm'}`,
        }
      : null,
  }
}

function pipelineStatus(step: Step): Status['pipelineStatus'] {
  if (step === 'questions' || step === 'brief') return 'awaiting_clarification'
  if (step === 'partial' || step === 'completed') return step
  return step === 'cancelled' ? 'failed' : 'running'
}

/** The first lesson is written. The second one failed until it is retried. */
function tracking(step: Step): Tracking {
  const complete = step === 'completed'
  const running = step === 'retried'
  const [module] = courseFixture().modules
  const lessons = (module?.lessons ?? []).map(({ id, title, order }) => ({
    id,
    title,
    order,
    hasContent: complete || order === 1,
  }))
  const lastPhase = complete ? 'completed' : 'blocked'
  return {
    requestId,
    generationAttempt: 1,
    revision: '1',
    observedAt: at,
    pipelineStatus: pipelineStatus(step),
    title: brief.title,
    courseId,
    createdAt: at,
    completedAt: null,
    isOutOfScope: false,
    requirementsStatus: 'completed',
    historyComplete: true,
    contentComplete: complete,
    hasCourseQuiz: complete,
    contentAvailability: complete ? 'complete' : 'partial',
    hasActiveWork: running,
    reconciliation: 'none',
    counts: {
      modules: 1,
      plansReady: 1,
      lessonsAvailable: complete ? 2 : 1,
      lessonsExpected: 2,
      jobsActive: running ? 1 : 0,
      jobsFailed: step === 'partial' ? 1 : 0,
      jobsCompleted: 4,
    },
    phases: [
      { kind: 'brief_questionnaire', status: 'completed' },
      { kind: 'brief_finalize', status: 'completed' },
      { kind: 'architecture', status: 'completed' },
      { kind: 'lesson_plan', status: 'completed' },
      { kind: 'lesson_content', status: complete ? 'completed' : running ? 'running' : 'failed' },
      { kind: 'module_quiz', status: lastPhase },
      { kind: 'course_quiz', status: lastPhase },
    ],
    modules: [{ id: module?.id ?? '', title: module?.title ?? '', order: 1, hasQuiz: complete, lessons }],
    operations: complete
      ? []
      : [
          {
            id: failedJob,
            parentJobId: null,
            targetId: lessons[1]?.id ?? null,
            kind: 'lesson_content',
            status: running ? 'running' : 'failed',
            operationVersion: 1,
            supersedesJobId: null,
            attemptCount: 3,
            maxAttempts: 3,
            availableAt: at,
            startedAt: at,
            completedAt: null,
            retryable: !running,
            failureCode: running ? null : 'retry_exhausted',
          },
        ],
  }
}
