import { ApiRequestError } from '@/shared/api/api-client'
import { wait } from '../wait'
import type {
  Answer,
  Brief,
  BriefOverride,
  GenerationSnapshot,
  GenerationTransport,
  Question,
} from './generation-transport'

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
  overrides: BriefOverride[]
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

export function createMockGenerationTransport(courseId: string): GenerationTransport {
  let request: MockRequest | undefined

  function getRequest(requestId: string) {
    if (request?.id !== requestId) {
      throw new ApiRequestError('Cette conversation de test n’est plus disponible.', 404)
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
    async start(prompt, idempotencyKey, signal) {
      await wait(240, signal)
      if (request?.key === idempotencyKey) return request.id
      request = {
        id: crypto.randomUUID(),
        key: idempotencyKey,
        prompt,
        phase: 'analysis',
        readyAt: Date.now() + 450,
        version: 1,
        answers: [],
        overrides: [],
      }
      return request.id
    },
    async status(requestId, signal) {
      await wait(80, signal)
      return snapshot(getRequest(requestId), courseId)
    },
    async submit(requestId, submission, signal) {
      await wait(240, signal)
      const current = getRequest(requestId)
      if (current.phase !== 'questions' || current.version !== submission.requirementsVersion) {
        throw new ApiRequestError('Le questionnaire a évolué. Le chat recharge son état.', 409)
      }
      current.answers = submission.answers
      current.version += 1
      current.phase = 'finalizing'
      current.readyAt = Date.now() + 700
    },
    async confirm(requestId, requirementsVersion, overrides, signal) {
      await wait(240, signal)
      const current = getRequest(requestId)
      if (current.phase !== 'confirmation' || current.version !== requirementsVersion) {
        throw new ApiRequestError('Le brief a évolué. Le chat recharge son état.', 409)
      }
      current.overrides = overrides
      current.version += 1
      current.phase = 'generation'
      current.readyAt = Date.now() + 1300
    },
    async cancel(requestId, signal) {
      await wait(160, signal)
      const current = getRequest(requestId)
      if (current.phase === 'generation' || current.phase === 'completed') {
        throw new ApiRequestError('Le brief est déjà validé.', 409)
      }
      current.version += 1
      current.phase = 'cancelled'
    },
    async result(requestId, signal) {
      await wait(100, signal)
      const current = getRequest(requestId)
      if (current.phase !== 'completed') throw new ApiRequestError('La formation est en préparation.', 409)
      const brief = buildBrief(current)
      return {
        id: courseId,
        title: brief.title,
        synopsis: brief.synopsis,
        modules: ['Prendre en main les bases', 'Passer en production'].map((title, index) => ({
          id: `${courseId}-${index}`,
          title,
          order: index + 1,
        })),
      }
    },
  }
}

function snapshot(request: MockRequest, courseId: string): GenerationSnapshot {
  const { id, phase, version } = request
  const confirmed = phase === 'generation' || phase === 'completed'
  const draftBrief = buildBrief(request)
  const base = `/api/generations/${id}/requirements`
  return {
    requestId: id,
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
    failureMessage: null,
    courseId: phase === 'completed' ? courseId : null,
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
