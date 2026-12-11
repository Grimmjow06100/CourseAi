import type { components } from '@/shared/api/schema.gen'

type Schemas = components['schemas']
type StatusResponse = Schemas['GenerationStatusResponse']
type RequirementsResponse = Schemas['RequirementsCollectionResponse']
type BriefResponse = Schemas['TargetBriefResponse']
type CourseResponse = Schemas['CourseResponse']

export type Question = Schemas['QuestionnaireQuestionResponse']
export type Questionnaire = Schemas['ActiveQuestionnaireResponse']
export type Answer = Schemas['QuestionnaireAnswerRequest']
export type Submission = Schemas['SubmitRequirementsAnswersRequest']

export type Brief = Pick<
  BriefResponse,
  'title' | 'synopsis' | 'subject' | 'primaryGoal' | 'currentLevel' | 'targetLevel' | 'language'
> & {
  scope: Pick<BriefResponse['scope'], 'includedTopics'>
  schedule: Pick<BriefResponse['schedule'], 'weeklyAvailabilityMinutes' | 'sessionDurationMinutes'>
}

export type GenerationSnapshot = Pick<
  StatusResponse,
  'requestId' | 'pipelineStatus' | 'actionRequired' | 'analysis' | 'failureMessage' | 'courseId'
> & {
  requirements: Pick<
    RequirementsResponse,
    'version' | 'status' | 'currentQuestionnaire' | 'assumptions' | 'conflicts' | 'stopReason'
  > & { draftBrief: Brief }
  confirmedBrief: Brief | null
}

export type CoursePreview = Pick<CourseResponse, 'id' | 'title' | 'synopsis'> & {
  modules: Pick<Schemas['ModuleResponse'], 'id' | 'title' | 'order'>[]
}

export interface GenerationTransport {
  start(prompt: string, idempotencyKey: string, signal: AbortSignal): Promise<string>
  status(requestId: string, signal: AbortSignal): Promise<GenerationSnapshot>
  submit(requestId: string, submission: Submission, signal: AbortSignal): Promise<void>
  confirm(requestId: string, requirementsVersion: number, signal: AbortSignal): Promise<void>
  result(requestId: string, signal: AbortSignal): Promise<CoursePreview>
}

export class GenerationRequestError extends Error {
  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }

  readonly status: number
}
