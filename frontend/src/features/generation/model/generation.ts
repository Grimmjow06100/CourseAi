import type { components } from '@/shared/api/schema.gen'

type Schemas = components['schemas']

export type Question = Schemas['QuestionnaireQuestionResponse']
export type Questionnaire = Schemas['QuestionnaireResponse']
export type Answer = Schemas['QuestionnaireAnswerRequest']
export type Submission = Schemas['SubmitRequirementsAnswersRequest']
export type Brief = Schemas['TargetBriefResponse']
export type Requirements = Schemas['RequirementsCollectionResponse']
export type Confirmation = Required<Schemas['ConfirmRequirementsRequest']>
export type BriefOverride = Schemas['BriefOverrideRequest']
export type RetryOperation = Schemas['RetryOperation']

export type GenerationStatus = Pick<
  Schemas['GenerationStatusResponse'],
  | 'requestId'
  | 'initialUserPrompt'
  | 'pipelineStatus'
  | 'actionRequired'
  | 'analysis'
  | 'requirements'
  | 'confirmedBrief'
>

export type RequestStage =
  'analysis' | 'questions' | 'finalizing' | 'brief' | 'tracking' | 'out-of-scope' | 'cancelled'

/** Until the brief is confirmed, the learner can drop the request. */
export const cancellableStages: ReadonlySet<RequestStage> = new Set([
  'analysis',
  'questions',
  'finalizing',
  'brief',
])

/** The server owns the lifecycle: this only picks the view that matches its answer. */
export function requestStage(status: GenerationStatus): RequestStage {
  const { analysis, requirements, pipelineStatus, confirmedBrief, actionRequired } = status
  if (analysis?.decision === 'out_of_scope' || requirements.status === 'out_of_scope') return 'out-of-scope'
  if (requirements.status === 'cancelled') return 'cancelled'
  if (confirmedBrief || ['completed', 'failed', 'partial'].includes(pipelineStatus)) return 'tracking'
  if (actionRequired?.type === 'confirm_requirements') return 'brief'
  if (actionRequired?.type === 'submit_requirements_answers' && requirements.questionnaire) return 'questions'
  return requirements.status === 'finalizing' ? 'finalizing' : 'analysis'
}

export function requestTitle({ confirmedBrief, requirements }: GenerationStatus) {
  const { title, subject } = confirmedBrief ?? requirements.draftBrief
  return title || subject || 'Nouvelle formation'
}
