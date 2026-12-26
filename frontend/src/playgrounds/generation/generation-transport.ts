import type { components } from '@/shared/api/schema.gen'

type Schemas = components['schemas']
type StatusResponse = Schemas['GenerationStatusResponse']
type CourseResponse = Schemas['CourseResponse']

export type Question = Schemas['QuestionnaireQuestionResponse']
export type Questionnaire = Schemas['QuestionnaireResponse']
export type Answer = Schemas['QuestionnaireAnswerRequest']
export type Submission = Schemas['SubmitRequirementsAnswersRequest']
export type Brief = Schemas['TargetBriefResponse']
export type Requirements = Schemas['RequirementsCollectionResponse']
export type BriefOverride = Schemas['BriefOverrideRequest']

export type GenerationSnapshot = Pick<
  StatusResponse,
  | 'requestId'
  | 'pipelineStatus'
  | 'actionRequired'
  | 'analysis'
  | 'failureMessage'
  | 'courseId'
  | 'requirements'
  | 'confirmedBrief'
>

export type CoursePreview = Pick<CourseResponse, 'id' | 'title' | 'synopsis'> & {
  modules: Pick<Schemas['ModuleResponse'], 'id' | 'title' | 'order'>[]
}

export interface GenerationTransport {
  start(prompt: string, idempotencyKey: string, signal: AbortSignal): Promise<string>
  status(requestId: string, signal: AbortSignal): Promise<GenerationSnapshot>
  submit(requestId: string, submission: Submission, signal: AbortSignal): Promise<void>
  confirm(
    requestId: string,
    requirementsVersion: number,
    overrides: BriefOverride[],
    signal: AbortSignal,
  ): Promise<void>
  cancel(requestId: string, signal: AbortSignal): Promise<void>
  result(requestId: string, signal: AbortSignal): Promise<CoursePreview>
}
