import type {
  GenerationStatus,
  RequirementQuestion,
  TargetBrief,
  GenerationStarted,
} from '../shared/api/types'
export const requirementsRequestId = 'd8c1571f-380e-44da-be06-9de1f8ba2aff'
export const roundId = '9de7e45a-4e1b-4f94-90a7-2633fe9b0f86'
export const accepted: GenerationStarted = {
  requestId: requirementsRequestId,
  jobId: 'eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee',
  status: 'queued',
  jobStatus: 'queued',
  statusUrl: '',
  jobStatusUrl: '',
  resultUrl: '',
}
export function briefFixture(): TargetBrief {
  return {
    version: 0,
    confirmedAt: null,
    title: 'Linux de zéro à autonome',
    synopsis: 'Un parcours Linux pratique.',
    subject: 'Linux',
    currentLevel: 'unknown',
    targetLevel: 'intermediate',
    goals: ['Administrer Linux'],
    primaryGoal: 'Administrer Linux',
    secondaryGoals: [],
    language: 'fr',
    targetAudience: null,
    targetRole: null,
    professionalContext: null,
    useCase: null,
    priorExperience: [],
    prerequisites: [],
    scope: {
      includedTopics: [],
      excludedTopics: [],
      requiredTechnologies: [],
      forbiddenTechnologies: [],
      depth: '',
    },
    schedule: {
      mode: '',
      weeklyAvailabilityMinutes: 0,
      sessionDurationMinutes: 0,
      deadline: null,
      pace: '',
    },
    pedagogy: {
      format: '',
      theoryPracticeRatio: null,
      learningModes: [],
      projectBased: false,
      includeQuizzes: false,
      includeExercises: false,
      includeCodeLabs: false,
      feedbackMode: '',
    },
    environment: null,
    assessment: {
      methods: [],
      successCriteria: [],
      passingCriteria: [],
      finalAssessmentRequired: false,
      certification: null,
    },
    finalProject: null,
    constraints: {
      allowedTools: [],
      forbiddenTools: [],
      accessibilityNeeds: [],
      securityConstraints: [],
      productionContext: false,
      privacyConstraints: [],
      other: [],
    },
    freshness: {
      requiresCurrentInformation: false,
      referenceDate: null,
      officialSourcesOnly: false,
      targetRelease: null,
    },
    resolution: {
      confirmedByUser: false,
      needsDiagnostic: false,
      assumptions: [],
      conflicts: [],
      evidence: [],
    },
  }
}
export function questionFixture(overrides: Partial<RequirementQuestion> = {}): RequirementQuestion {
  return {
    id: 'current-level',
    targetFields: ['currentLevel'],
    type: 'single_choice',
    question: 'Quel est votre niveau actuel ?',
    required: true,
    priority: 0,
    options: [
      { value: 'beginner', label: 'Débutant' },
      { value: 'intermediate', label: 'Intermédiaire' },
    ],
    dependsOn: null,
    maxAnswers: 1,
    maxLength: 0,
    ...overrides,
  }
}
export function statusFixture(overrides: Partial<GenerationStatus> = {}): GenerationStatus {
  return {
    requestId: requirementsRequestId,
    courseId: null,
    pipelineStatus: 'awaiting_clarification',
    courseStatus: null,
    currentStep: 'awaiting_clarification',
    contentComplete: false,
    generationAttempt: 1,
    failureCode: null,
    failureMessage: null,
    analysis: {
      version: 1,
      decision: 'ask_questions',
      fieldsToClarify: ['currentLevel'],
      outOfScopeReason: null,
      warningMessage: null,
    },
    requirements: {
      version: 4,
      stopReason: null,
      status: 'awaiting_answer',
      draftBrief: briefFixture(),
      missingRequiredFields: ['currentLevel'],
      assumptions: [],
      conflicts: [],
      currentQuestionnaire: { roundId, sequence: 1, version: 1, questions: [questionFixture()] },
    },
    confirmedBrief: null,
    actionRequired: {
      type: 'submit_requirements_answers',
      url: `/api/generations/${requirementsRequestId}/requirements/answers`,
      requirementsVersion: 4,
      roundId,
    },
    ...overrides,
  }
}
export function readyFixture(): GenerationStatus {
  const status = statusFixture()
  return {
    ...status,
    currentStep: 'awaiting_brief_confirmation',
    analysis: { ...required(status.analysis), decision: 'ready_for_confirmation' },
    requirements: {
      ...status.requirements,
      version: 6,
      status: 'ready_for_confirmation',
      missingRequiredFields: [],
      currentQuestionnaire: null,
    },
    actionRequired: {
      type: 'confirm_requirements',
      url: `/api/generations/${requirementsRequestId}/requirements/confirm`,
      requirementsVersion: 6,
      roundId: null,
    },
  }
}
export function completeFixture(): GenerationStatus {
  const status = readyFixture()
  return {
    ...status,
    pipelineStatus: 'completed',
    courseId: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
    courseStatus: 'completed',
    currentStep: 'generation_completed',
    contentComplete: true,
    requirements: { ...status.requirements, version: 7, status: 'completed' },
    confirmedBrief: { ...status.requirements.draftBrief, confirmedAt: '2026-10-07T10:00:00Z', version: 6 },
    actionRequired: null,
  }
}

function required<T>(value: T | null | undefined): T {
  if (value == null) throw new Error('Missing fixture value')
  return value
}
