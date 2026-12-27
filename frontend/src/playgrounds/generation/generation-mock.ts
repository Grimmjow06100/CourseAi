import type { GenerationTransport } from '@/features/generation/api/generation-api'
import type { Answer, Brief, GenerationStatus, Question } from '@/features/generation/model/generation'
import type { Tracking } from '@/features/generation/model/tracking'
import { ApiRequestError } from '@/shared/api/api-client'
import { wait } from '../wait'

const questionDefaults = {
  required: true,
  priority: 1,
  options: [],
  dependsOn: null,
  maxAnswers: 1,
} satisfies Omit<Question, 'id' | 'question' | 'type' | 'targetFields'>

const questions: Question[] = [
  {
    ...questionDefaults,
    id: 'level',
    type: 'single_choice',
    question: 'Quel est ton niveau actuel sur ce sujet ?',
    targetFields: ['currentLevel'],
    options: [
      { value: 'beginner', label: 'Je débute' },
      { value: 'intermediate', label: 'J’ai déjà les bases' },
      { value: 'advanced', label: 'Je veux approfondir' },
    ],
  },
  {
    ...questionDefaults,
    id: 'work',
    type: 'boolean',
    question: 'Est-ce pour ton travail ?',
    targetFields: ['learner.context'],
  },
  {
    ...questionDefaults,
    id: 'work-usage',
    type: 'multi_choice',
    question: 'Dans quelles situations vas-tu t’en servir ?',
    targetFields: ['goals'],
    dependsOn: { questionId: 'work', allowedValues: ['true'] },
    options: [
      { value: 'development', label: 'Développer en local' },
      { value: 'deployment', label: 'Déployer en production' },
      { value: 'troubleshooting', label: 'Diagnostiquer des pannes' },
      { value: 'no_preference', label: 'Sans préférence' },
    ],
    maxAnswers: 2,
  },
  {
    ...questionDefaults,
    id: 'depth',
    type: 'single_choice',
    question: 'Quelle profondeur attends-tu ?',
    targetFields: ['scope.depth'],
    required: false,
    options: [
      { value: 'overview', label: 'Une vue d’ensemble' },
      { value: 'practical', label: 'Une approche pratique' },
      { value: 'professional', label: 'Un usage professionnel' },
    ],
  },
]

type MockPhase =
  'analysis' | 'questions' | 'finalizing' | 'confirmation' | 'generation' | 'completed' | 'cancelled'

interface MockRequest {
  id: string
  key: string
  prompt: string
  phase: MockPhase
  readyAt: number
  version: number
  answers: Answer[]
  /** The first generation leaves one lesson out, so that a retry can be tried. */
  repaired: boolean
}

/** The part of the course that the tracking shows. */
export interface MockCourse {
  id: string
  modules: { id: string; title: string; lessons: { id: string; title: string }[] }[]
}

/** Same shortcut as the worker mock: this prompt goes straight to the confirmation. */
const completePrompt = 'sans question'

const requirementStatus = {
  analysis: 'analyzing',
  questions: 'awaiting_answer',
  finalizing: 'finalizing',
  confirmation: 'ready_for_confirmation',
  generation: 'completed',
  completed: 'completed',
  cancelled: 'cancelled',
} as const satisfies Record<MockPhase, string>

export function createMockGenerationTransport(course: MockCourse): GenerationTransport {
  let request: MockRequest | undefined

  function getRequest(requestId: string) {
    if (request?.id !== requestId) {
      throw new ApiRequestError('Cette demande de test n’est plus disponible.', 404)
    }
    if (Date.now() >= request.readyAt) {
      if (request.phase === 'analysis') {
        request.phase = request.prompt.includes(completePrompt) ? 'confirmation' : 'questions'
        request.version += 1
      } else if (request.phase === 'finalizing') {
        request.phase = 'confirmation'
        request.version += 1
      } else if (request.phase === 'generation') {
        request.phase = 'completed'
      }
    }
    return request
  }

  return {
    async start(prompt, idempotencyKey) {
      await wait(240)
      if (request?.key === idempotencyKey) return request.id
      request = {
        id: crypto.randomUUID(),
        key: idempotencyKey,
        prompt,
        phase: 'analysis',
        readyAt: Date.now() + 450,
        version: 1,
        answers: [],
        repaired: false,
      }
      return request.id
    },
    async status(requestId, signal) {
      await wait(80, signal)
      return snapshot(getRequest(requestId))
    },
    async submit(requestId, submission) {
      await wait(240)
      const current = getRequest(requestId)
      if (current.phase !== 'questions' || current.version !== submission.requirementsVersion) {
        throw new ApiRequestError('Le questionnaire a évolué. Son état est rechargé.', 409)
      }
      current.answers = submission.answers
      current.version += 1
      current.phase = 'finalizing'
      current.readyAt = Date.now() + 700
    },
    async confirm(requestId, { requirementsVersion }) {
      await wait(240)
      const current = getRequest(requestId)
      if (current.phase !== 'confirmation' || current.version !== requirementsVersion) {
        throw new ApiRequestError('Le brief a évolué. Son état est rechargé.', 409)
      }
      current.version += 1
      current.phase = 'generation'
      current.readyAt = Date.now() + 1300
    },
    async cancel(requestId) {
      await wait(160)
      const current = getRequest(requestId)
      if (current.phase === 'generation' || current.phase === 'completed') {
        throw new ApiRequestError('Le brief est déjà validé.', 409)
      }
      current.version += 1
      current.phase = 'cancelled'
    },
    async tracking(requestId, signal) {
      await wait(80, signal)
      return tracking(getRequest(requestId), course)
    },
    async retry(requestId) {
      await wait(240)
      const current = getRequest(requestId)
      current.repaired = true
      current.phase = 'generation'
      current.readyAt = Date.now() + 1300
    },
    list: () => Promise.resolve([]),
    remove: () => Promise.resolve(),
  }
}

function tracking(request: MockRequest, course: MockCourse): Tracking {
  const lessons = course.modules.flatMap((module) => module.lessons)
  const lastLesson = lessons.at(-1)
  const running = request.phase === 'generation'
  const complete = !running && request.repaired
  const lessonsAvailable = complete ? lessons.length : lessons.length - 1
  const now = new Date().toISOString()
  const missingLesson: Tracking['operations'][number] = {
    id: `${request.id}-lesson`,
    parentJobId: null,
    targetId: lastLesson?.id ?? null,
    kind: 'lesson_content',
    status: running ? 'running' : 'failed',
    operationVersion: 1,
    supersedesJobId: null,
    attemptCount: 1,
    maxAttempts: 3,
    availableAt: now,
    startedAt: now,
    completedAt: running ? null : now,
    retryable: !running,
    failureCode: running ? null : 'retry_exhausted',
  }
  const left = running ? 'running' : 'failed'
  return {
    requestId: request.id,
    generationAttempt: 1,
    revision: '1',
    observedAt: now,
    pipelineStatus: running ? 'running' : complete ? 'completed' : 'partial',
    title: buildBrief(request).title,
    courseId: course.id,
    createdAt: now,
    completedAt: running ? null : now,
    isOutOfScope: false,
    requirementsStatus: 'completed',
    historyComplete: true,
    contentComplete: complete,
    hasCourseQuiz: complete,
    contentAvailability: complete ? 'complete' : 'partial',
    hasActiveWork: running,
    reconciliation: 'none',
    counts: {
      modules: course.modules.length,
      plansReady: course.modules.length,
      lessonsAvailable,
      lessonsExpected: lessons.length,
      jobsActive: running ? 1 : 0,
      jobsFailed: running || complete ? 0 : 1,
      jobsCompleted: lessonsAvailable,
    },
    phases: [
      { kind: 'brief_questionnaire', status: 'completed' },
      { kind: 'brief_finalize', status: 'completed' },
      { kind: 'architecture', status: 'completed' },
      { kind: 'lesson_plan', status: 'completed' },
      { kind: 'lesson_content', status: complete ? 'completed' : left },
      { kind: 'module_quiz', status: complete ? 'completed' : 'blocked' },
      { kind: 'course_quiz', status: complete ? 'completed' : 'blocked' },
    ],
    modules: course.modules.map((module, index) => ({
      id: module.id,
      title: module.title,
      order: index + 1,
      hasQuiz: complete || !module.lessons.some((lesson) => lesson === lastLesson),
      lessons: module.lessons.map((lesson, position) => ({
        id: lesson.id,
        title: lesson.title,
        order: position + 1,
        hasContent: complete || lesson !== lastLesson,
      })),
    })),
    operations: complete ? [] : [missingLesson],
  }
}

function snapshot(request: MockRequest): GenerationStatus {
  const { id, phase, version, prompt } = request
  const confirmed = phase === 'generation' || phase === 'completed'
  const draftBrief = buildBrief(request)
  const base = `/api/generations/${id}/requirements`
  return {
    requestId: id,
    initialUserPrompt: prompt,
    pipelineStatus:
      phase === 'completed'
        ? 'completed'
        : phase === 'cancelled'
          ? 'failed'
          : phase === 'questions' || phase === 'confirmation'
            ? 'awaiting_clarification'
            : 'running',
    actionRequired:
      phase === 'questions'
        ? { type: 'submit_requirements_answers', requirementsVersion: version, url: `${base}/answers` }
        : phase === 'confirmation'
          ? { type: 'confirm_requirements', requirementsVersion: version, url: `${base}/confirm` }
          : null,
    analysis: null,
    requirements: {
      version,
      status: requirementStatus[phase],
      draftBrief,
      questionnaire: phase === 'questions' ? { questions } : null,
      assumptions: draftBrief.resolution.assumptions,
      conflicts: [],
    },
    confirmedBrief: confirmed ? draftBrief : null,
  }
}

function buildBrief(request: MockRequest): Brief {
  const promptedSubject = /\b(docker|kubernetes|git|go|typescript)\b/i.exec(request.prompt)?.[0]
  const subject = promptedSubject ?? Array.from(request.prompt).slice(0, 90).join('')
  const answers = new Map(request.answers.map((answer) => [answer.questionId, answer]))
  const level = answers.get('level')?.selectedValues?.[0]
  const depth = answers.get('depth')?.selectedValues?.[0]
  const work = answers.get('work')?.boolean
  const currentLevel = level === 'advanced' || level === 'intermediate' ? level : 'beginner'
  const now = new Date(0).toISOString()
  const evidence = (
    fieldPath: string,
    source: Brief['resolution']['evidence'][number]['source'],
  ): Brief['resolution']['evidence'][number] => ({
    fieldPath,
    source,
    confidence: 'medium',
    confirmed: source === 'clarification',
    updatedAt: now,
  })
  return {
    version: 1,
    confirmedAt: null,
    title: promptedSubject ? `${subject} en pratique` : subject,
    subject,
    synopsis: 'Un parcours progressif, des notions essentielles à leur mise en pratique.',
    language: 'fr',
    currentLevel,
    targetLevel: currentLevel === 'advanced' ? 'expert' : 'intermediate',
    goals: [`Appliquer les bases de ${subject} à un cas concret.`],
    learner: {
      audience: null,
      role: null,
      context: work ? 'Usage professionnel' : 'Projet personnel',
      priorExperience: [],
      setup: null,
    },
    prerequisites: ['Savoir utiliser un terminal'],
    scope: {
      includedTopics: ['Concepts essentiels', 'Mise en pratique', 'Diagnostic des erreurs courantes'],
      excludedTopics: [],
      requiredTechnologies: promptedSubject ? [{ name: subject, version: null, usage: null }] : [],
      forbiddenTechnologies: [],
      depth: depth === 'overview' || depth === 'professional' ? depth : 'practical',
    },
    assessment: { successCriteria: [`Mener seul un premier projet avec ${subject}.`], certification: null },
    resolution: {
      confirmedByUser: false,
      needsDiagnostic: false,
      assumptions: [
        {
          field: 'targetLevel',
          value: 'Tu vises le niveau suivant',
          reason: 'ta demande ne précise pas de niveau visé',
          acceptedByUser: false,
        },
      ],
      conflicts: [],
      evidence: [
        evidence('goals', 'inferred'),
        evidence('language', 'inferred'),
        evidence('targetLevel', 'default'),
        evidence('currentLevel', level ? 'clarification' : 'default'),
        evidence('learner.context', work === undefined ? 'default' : 'clarification'),
        evidence('scope.depth', depth ? 'clarification' : 'default'),
        evidence('scope.requiredTechnologies', 'explicit'),
      ],
    },
  }
}
