import { useEffect, useRef } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiRequestError, retryRead } from '@/shared/api/api-client'
import { courseQueryKeys, generationQueryKeys } from '@/shared/api/query-keys'
import type { GenerationTransport } from '../api/generation-api'
import { requestStage } from '../model/generation'
import type { Confirmation, RequestStage, RetryOperation, Submission } from '../model/generation'
import { pendingRequests, requestState } from '../model/request-list'
import { isTrackingActive } from '../model/tracking'

export type { GenerationTransport }

const pollInterval = 2_500
const outageInterval = 15_000
const listInterval = 10_000

const waitingStages: ReadonlySet<RequestStage> = new Set(['analysis', 'finalizing'])

export function useStartGeneration(transport: GenerationTransport) {
  const keyFor = useIdempotencyKey()
  return useMutation({
    retry: false,
    mutationFn: (prompt: string) => transport.start(prompt, keyFor(prompt)),
  })
}

/** The request before its generation: its state, and the three answers the learner can give. */
export function useGenerationRequest(transport: GenerationTransport, requestId: string) {
  const status = useQuery({
    queryKey: generationQueryKeys.status(requestId),
    queryFn: ({ signal }) => transport.status(requestId, signal),
    retry: retryRead,
    refetchInterval: ({ state }) =>
      pollDelay(state.error, !state.data || waitingStages.has(requestStage(state.data))),
  })
  // A conflict or a lost response may mean the server already moved on, so the state is always read again.
  const onSettled = useRefresh(generationQueryKeys.status(requestId))
  const submit = useMutation({
    retry: false,
    mutationFn: (submission: Submission) => transport.submit(requestId, submission),
    onSettled,
  })
  const confirm = useMutation({
    retry: false,
    mutationFn: (confirmation: Confirmation) => transport.confirm(requestId, confirmation),
    onSettled,
  })
  const cancel = useMutation({
    retry: false,
    mutationFn: () => transport.cancel(requestId),
    onSettled,
  })
  return { status, submit, confirm, cancel }
}

export function useGenerationTracking(transport: GenerationTransport, requestId: string) {
  const client = useQueryClient()
  const keyFor = useIdempotencyKey()
  const tracking = useQuery({
    queryKey: generationQueryKeys.tracking(requestId),
    queryFn: ({ signal }) => transport.tracking(requestId, signal),
    retry: retryRead,
    refetchInterval: ({ state }) => pollDelay(state.error, !state.data || isTrackingActive(state.data)),
  })
  // A retry can bring the request back to its brief, so its state is read again too.
  const retry = useMutation({
    retry: false,
    mutationFn: (operations: RetryOperation[]) =>
      transport.retry(requestId, operations, keyFor(JSON.stringify(operations))),
    onSettled: useRefresh(generationQueryKeys.request(requestId)),
  })

  const courseId = tracking.data?.courseId
  const lessonsAvailable = tracking.data?.counts.lessonsAvailable
  const pipelineStatus = tracking.data?.pipelineStatus
  useEffect(() => {
    if (courseId) void client.invalidateQueries({ queryKey: courseQueryKeys.detail(courseId) })
  }, [client, courseId, lessonsAvailable, pipelineStatus])

  return { tracking, retry }
}

/** The requests to show before the courses, read again while the service works on one of them. */
export function usePendingRequests(transport: GenerationTransport) {
  return useQuery({
    queryKey: generationQueryKeys.list,
    queryFn: ({ signal }) => transport.list(signal),
    select: pendingRequests,
    retry: retryRead,
    refetchInterval: ({ state }) =>
      pollDelay(
        state.error,
        pendingRequests(state.data ?? []).some((request) => requestState(request).tone === 'progress'),
        listInterval,
      ),
  })
}

/** Keeps following through an outage, but stops once the server gave a definitive answer. */
function pollDelay(error: Error | null, waiting: boolean, interval = pollInterval) {
  if (error) return error instanceof ApiRequestError && error.status < 500 ? false : outageInterval
  return waiting ? interval : false
}

/** A mutation stays pending until the new state is there, so that an old form cannot be sent twice. */
function useRefresh(queryKey: readonly unknown[]) {
  const client = useQueryClient()
  return () => client.invalidateQueries({ queryKey })
}

/** Sending the same content again after a lost response must not do the work twice. */
function useIdempotencyKey() {
  const last = useRef<{ content: string; key: string } | null>(null)
  return (content: string) => {
    if (last.current?.content !== content) last.current = { content, key: crypto.randomUUID() }
    return last.current.key
  }
}
