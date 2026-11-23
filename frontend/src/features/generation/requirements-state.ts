import type { GenerationStatus } from '@/shared/api/types'

export function isGenerationActive(status: GenerationStatus | undefined) {
  if (!status || status.actionRequired) return false
  if (
    [
      'awaiting_answer',
      'ready_for_confirmation',
      'exhausted',
      'out_of_scope',
      'cancelled',
      'failed',
    ].includes(status.requirements.status)
  )
    return false
  return status.pipelineStatus === 'queued' || status.pipelineStatus === 'running'
}

/** Status has no revision token; never replace a newer requirements version or attempt. */
export function newestStatus(previous: GenerationStatus | undefined, incoming: GenerationStatus) {
  if (!previous) return incoming
  if (incoming.generationAttempt < previous.generationAttempt) return previous
  if (
    incoming.generationAttempt === previous.generationAttempt &&
    incoming.requirements.version < previous.requirements.version
  )
    return previous
  return incoming
}
