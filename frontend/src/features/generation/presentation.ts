import type { GenerationSummary } from '@/shared/api/types'

type GenerationState = Pick<
  GenerationSummary,
  'pipelineStatus' | 'courseStatus' | 'courseId' | 'contentComplete'
>

export function hasCompleteCourse(state: GenerationState) {
  return Boolean(state.courseId) && state.contentComplete
}

export function generationLabel(state: GenerationSummary) {
  if (state.requirementsStatus === 'out_of_scope') return 'requirements.states.outOfScope'
  if (state.requirementsStatus === 'exhausted') return 'requirements.states.exhausted'
  if (state.requirementsStatus === 'cancelled') return 'requirements.states.cancelled'
  if (state.requirementsStatus === 'ready_for_confirmation') return 'requirements.states.ready'
  if (state.requiresUserAction) return 'requirements.states.awaiting'
  if (hasCompleteCourse(state) && state.pipelineStatus !== 'completed') return 'generation.contentAvailable'
  return `generation.status.${state.pipelineStatus}`
}

export function shouldPollGenerations(states: GenerationSummary[]) {
  return states.some(
    (state) =>
      !state.requiresUserAction &&
      ![
        'awaiting_answer',
        'ready_for_confirmation',
        'out_of_scope',
        'exhausted',
        'cancelled',
        'failed',
      ].includes(state.requirementsStatus) &&
      (state.pipelineStatus === 'running' || state.pipelineStatus === 'queued'),
  )
}
