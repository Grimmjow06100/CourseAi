import { generationLabel, hasCompleteCourse, shouldPollGenerations } from './presentation'
import type { GenerationSummary } from '@/shared/api/types'

const failed: GenerationSummary = {
  requestId: 'request',
  generationAttempt: 1,
  failureCode: null,
  requirementsStatus: 'completed',
  requiresUserAction: false,
  courseId: 'course',
  courseStatus: 'failed',
  pipelineStatus: 'failed',
  initialUserPrompt: '',
  title: '',
  currentStep: null,
  isOutOfScope: false,
  failureMessage: null,
  createdAt: '',
  updatedAt: '',
  contentComplete: false,
}

it('does not infer completion from a course id or a stale course status', () => {
  expect(hasCompleteCourse(failed)).toBe(false)
  expect(hasCompleteCourse({ ...failed, courseStatus: 'completed' })).toBe(false)
  expect(generationLabel(failed)).toBe('generation.status.failed')
})

it('shows availability separately and stops polling terminal generations', () => {
  const complete = { ...failed, contentComplete: true }
  expect(generationLabel(complete)).toBe('generation.contentAvailable')
  expect(shouldPollGenerations([complete])).toBe(false)
})

it('labels confirmation separately and stops list polling for user actions', () => {
  const ready = {
    ...failed,
    pipelineStatus: 'queued' as const,
    requirementsStatus: 'ready_for_confirmation' as const,
    requiresUserAction: true,
  }
  expect(generationLabel(ready)).toBe('requirements.states.ready')
  expect(shouldPollGenerations([ready])).toBe(false)
  expect(
    shouldPollGenerations([{ ...failed, pipelineStatus: 'running', requirementsStatus: 'collecting' }]),
  ).toBe(true)
})
