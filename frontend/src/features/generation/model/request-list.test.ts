import { pendingRequests, requestState } from './request-list'
import type { RequestSummary } from './request-list'

function request(change: Partial<RequestSummary>): RequestSummary {
  return {
    generationAttempt: 1,
    contentComplete: false,
    failureCode: null,
    requestId: 'request',
    courseId: null,
    initialUserPrompt: 'Apprendre Go',
    title: '',
    pipelineStatus: 'running',
    requirementsStatus: 'completed',
    courseStatus: null,
    currentStep: null,
    isOutOfScope: false,
    requiresUserAction: false,
    failureMessage: null,
    createdAt: '',
    updatedAt: '',
    ...change,
  }
}

test('keeps the requests under way and the failures that have no course to open', () => {
  const failed = request({ pipelineStatus: 'failed' })
  const writing = request({ courseId: 'course' })

  expect(
    pendingRequests([
      failed,
      writing,
      request({ pipelineStatus: 'completed', courseId: 'course' }),
      request({ pipelineStatus: 'partial', courseId: 'course' }),
      request({ pipelineStatus: 'failed', requirementsStatus: 'cancelled' }),
      request({ pipelineStatus: 'completed', requirementsStatus: 'out_of_scope' }),
    ]),
  ).toEqual([failed, writing])
})

test('says first what the learner has to do', () => {
  const waiting = { pipelineStatus: 'awaiting_clarification' } as const
  expect(requestState(request({ ...waiting, requirementsStatus: 'awaiting_answer' })).action).toBe('Répondre')
  expect(requestState(request({ ...waiting, requirementsStatus: 'ready_for_confirmation' })).label).toBe(
    'Brief à valider',
  )
  expect(requestState(request({ courseId: 'course' })).label).toBe('Leçons en cours d’écriture')
  expect(requestState(request({ pipelineStatus: 'failed' })).tone).toBe('failure')
})
