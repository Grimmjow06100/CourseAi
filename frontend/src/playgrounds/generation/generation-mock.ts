import { GenerationRequestError } from './generation-transport'
import type {
  Answer,
  Brief,
  GenerationSnapshot,
  GenerationTransport,
  Question,
  Questionnaire,
} from './generation-transport'

const questionDefaults = {
  required: true,
  priority: 1,
  options: [],
  dependsOn: null,
  maxAnswers: 0,
  maxLength: 0,
} satisfies Omit<Question, 'id' | 'question' | 'type' | 'targetFields'>

const rounds: readonly [Question[], Question[]] = [
  [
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
      id: 'project',
      type: 'boolean',
      question: 'Veux-tu travailler sur un projet fil rouge ?',
      targetFields: ['pedagogy.projectBased'],
    },
    {
      ...questionDefaults,
      id: 'project-idea',
      type: 'free_text',
      question: 'Quel projet aimerais-tu réaliser ?',
      targetFields: ['useCase'],
      dependsOn: { questionId: 'project', allowedValues: ['true'] },
      maxLength: 280,
    },
  ],
  [
    {
      ...questionDefaults,
      id: 'learning-modes',
      type: 'multi_choice',
      question: 'Quels formats t’aident le plus à apprendre ?',
      targetFields: ['pedagogy.learningModes'],
      options: [
        { value: 'guided_practice', label: 'Exercices guidés' },
        { value: 'quiz', label: 'Quiz rapides' },
        { value: 'project', label: 'Projet concret' },
      ],
      maxAnswers: 2,
    },
    {
      ...questionDefaults,
      id: 'session-minutes',
      type: 'duration',
      question: 'Combien de minutes peux-tu consacrer à une séance ?',
      targetFields: ['schedule.sessionDurationMinutes'],
    },
    {
      ...questionDefaults,
      id: 'sessions',
      type: 'number',
      question: 'Combien de séances par semaine souhaites-tu suivre ?',
      targetFields: ['schedule.weeklyAvailabilityMinutes'],
      required: false,
    },
  ],
]

type MockPhase = 'analysis' | 'questions' | 'confirmation' | 'generation' | 'completed'

interface MockRequest {
  id: string
  courseId: string
  key: string
  prompt: string
  phase: MockPhase
  readyAt: number
  round: 0 | 1 | 2
  roundIds: [string, string]
  version: number
  answers: Answer[]
}

export function createMockGenerationTransport(): GenerationTransport {
  let request: MockRequest | undefined

  function getRequest(requestId: string) {
    if (request?.id !== requestId) {
      throw new GenerationRequestError('Cette conversation de test n’est plus disponible.', 404)
    }

    if (Date.now() >= request.readyAt) {
      if (request.phase === 'analysis') {
        request.phase = request.round === rounds.length ? 'confirmation' : 'questions'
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
        courseId: crypto.randomUUID(),
        key: idempotencyKey,
        prompt,
        phase: 'analysis',
        readyAt: Date.now() + 450,
        round: 0,
        roundIds: [crypto.randomUUID(), crypto.randomUUID()],
        version: 1,
        answers: [],
      }
      return request.id
    },
    async status(requestId, signal) {
      await wait(80, signal)
      return snapshot(getRequest(requestId))
    },
    async submit(requestId, submission, signal) {
      await wait(240, signal)
      const current = getRequest(requestId)
      if (
        current.phase !== 'questions' ||
        questionnaire(current)?.roundId !== submission.roundId ||
        current.version !== submission.requirementsVersion
      ) {
        throw new GenerationRequestError('Le questionnaire a évolué. Le chat recharge son état.', 409)
      }
      current.answers = [...current.answers, ...submission.answers]
      current.round = current.round === 0 ? 1 : 2
      current.version += 1
      current.phase = 'analysis'
      current.readyAt = Date.now() + 450
    },
    async confirm(requestId, requirementsVersion, signal) {
      await wait(240, signal)
      const current = getRequest(requestId)
      if (current.phase !== 'confirmation' || current.version !== requirementsVersion) {
        throw new GenerationRequestError('Le brief a évolué. Le chat recharge son état.', 409)
      }
      current.version += 1
      current.phase = 'generation'
      current.readyAt = Date.now() + 1300
    },
    async result(requestId, signal) {
      await wait(100, signal)
      const current = getRequest(requestId)
      if (current.phase !== 'completed')
        throw new GenerationRequestError('La formation est en préparation.', 409)
      const brief = buildBrief(current)
      return {
        id: current.courseId,
        title: brief.title,
        synopsis: brief.synopsis,
        modules: [
          'Les bases et l’environnement',
          'Mise en pratique guidée',
          'Application à un cas concret',
        ].map((title, index) => ({ id: `${current.courseId}-${index}`, title, order: index + 1 })),
      }
    },
  }
}

function questionnaire(request: MockRequest): Questionnaire | null {
  const index = request.round
  if (index === 2 || request.phase !== 'questions') return null
  return { roundId: request.roundIds[index], sequence: index + 1, version: 1, questions: rounds[index] }
}

function snapshot(request: MockRequest): GenerationSnapshot {
  const currentQuestionnaire = questionnaire(request)
  const awaitingConfirmation = request.phase === 'confirmation'
  const confirmed = request.phase === 'generation' || request.phase === 'completed'
  const awaiting = Boolean(currentQuestionnaire) || awaitingConfirmation
  let actionRequired: GenerationSnapshot['actionRequired'] = null
  if (currentQuestionnaire) {
    actionRequired = {
      type: 'submit_requirements_answers',
      roundId: currentQuestionnaire.roundId,
      requirementsVersion: request.version,
      url: `/api/generations/${request.id}/requirements/answers`,
    }
  } else if (awaitingConfirmation) {
    actionRequired = {
      type: 'confirm_requirements',
      roundId: null,
      requirementsVersion: request.version,
      url: `/api/generations/${request.id}/requirements/confirm`,
    }
  }
  const draftBrief = buildBrief(request)
  return {
    requestId: request.id,
    pipelineStatus:
      request.phase === 'completed' ? 'completed' : awaiting ? 'awaiting_clarification' : 'running',
    actionRequired,
    analysis: null,
    failureMessage: null,
    courseId: request.phase === 'completed' ? request.courseId : null,
    requirements: {
      version: request.version,
      status: currentQuestionnaire
        ? 'awaiting_answer'
        : awaitingConfirmation
          ? 'ready_for_confirmation'
          : confirmed
            ? 'completed'
            : 'collecting',
      draftBrief,
      currentQuestionnaire,
      assumptions: [],
      conflicts: [],
      stopReason: confirmed ? 'user_confirmed' : null,
    },
    confirmedBrief: confirmed ? draftBrief : null,
  }
}

function buildBrief(request: MockRequest): Brief {
  const promptedSubject = /\b(docker|kubernetes|git|go|typescript)\b/i.exec(request.prompt)?.[0]
  const subject = promptedSubject ?? Array.from(request.prompt).slice(0, 90).join('')
  const answers = new Map(request.answers.map((answer) => [answer.questionId, answer]))
  const selectedLevel = answers.get('level')?.selectedValues?.[0]
  const project = answers.get('project-idea')?.text
  const sessionMinutes = answers.get('session-minutes')?.durationMinutes ?? 0
  const sessions = Math.max(0, answers.get('sessions')?.number ?? 0)
  return {
    title: promptedSubject ? `${subject} en pratique` : subject,
    subject,
    synopsis: 'Un parcours progressif, des notions essentielles à leur mise en pratique.',
    primaryGoal: project ?? `Appliquer les bases de ${subject} à un cas concret.`,
    currentLevel:
      selectedLevel === 'advanced' || selectedLevel === 'intermediate' ? selectedLevel : 'beginner',
    targetLevel: selectedLevel === 'advanced' ? 'expert' : 'intermediate',
    language: 'fr',
    scope: { includedTopics: ['Concepts essentiels', 'Exercices pratiques', 'Application à un cas concret'] },
    schedule: {
      sessionDurationMinutes: sessionMinutes,
      weeklyAvailabilityMinutes: sessionMinutes * sessions,
    },
  }
}

function wait(delay: number, signal: AbortSignal) {
  return new Promise<void>((resolve, reject) => {
    if (signal.aborted) {
      reject(new DOMException('Request cancelled', 'AbortError'))
      return
    }
    const timer = setTimeout(() => {
      signal.removeEventListener('abort', abort)
      resolve()
    }, delay)
    function abort() {
      clearTimeout(timer)
      reject(new DOMException('Request cancelled', 'AbortError'))
    }
    signal.addEventListener('abort', abort, { once: true })
  })
}
