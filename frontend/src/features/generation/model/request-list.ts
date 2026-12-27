import type { components } from '@/shared/api/schema.gen'

export type RequestSummary = components['schemas']['GenerationSummaryResponse']

interface RequestState {
  label: string
  tone: 'attention' | 'progress' | 'failure'
  action: string
}

/** What still needs the learner or the service. A request that stopped with a course is read as a course. */
export function pendingRequests(requests: RequestSummary[]) {
  return requests.filter(({ pipelineStatus, requirementsStatus, courseId }) => {
    if (requirementsStatus === 'cancelled' || requirementsStatus === 'out_of_scope') return false
    return pipelineStatus !== 'completed' && (isUnderWay(pipelineStatus) || courseId === null)
  })
}

function isUnderWay(status: RequestSummary['pipelineStatus']) {
  return status === 'queued' || status === 'running' || status === 'awaiting_clarification'
}

export function requestState(request: RequestSummary): RequestState {
  if (request.requirementsStatus === 'awaiting_answer') {
    return { label: 'Attend tes réponses', tone: 'attention', action: 'Répondre' }
  }
  if (request.requirementsStatus === 'ready_for_confirmation') {
    return { label: 'Brief à valider', tone: 'attention', action: 'Voir le brief' }
  }
  if (!isUnderWay(request.pipelineStatus)) {
    return { label: 'Échec', tone: 'failure', action: 'Voir et relancer' }
  }
  return {
    label: request.courseId ? 'Leçons en cours d’écriture' : 'En préparation',
    tone: 'progress',
    action: 'Suivre',
  }
}
