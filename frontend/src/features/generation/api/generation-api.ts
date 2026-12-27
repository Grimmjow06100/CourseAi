import { createApiClient, requestError, withTimeout } from '@/shared/api/api-client'
import type { Confirmation, GenerationStatus, RetryOperation, Submission } from '../model/generation'
import type { RequestSummary } from '../model/request-list'
import type { Tracking } from '../model/tracking'

/** The newest ones. The API only lets a few be under way at once. */
const listedRequests = 100

export interface GenerationTransport {
  /** Returns the identifier of the request. The same key never creates a second one. */
  start(prompt: string, idempotencyKey: string): Promise<string>
  status(requestId: string, signal: AbortSignal): Promise<GenerationStatus>
  submit(requestId: string, submission: Submission): Promise<void>
  confirm(requestId: string, confirmation: Confirmation): Promise<void>
  cancel(requestId: string): Promise<void>
  tracking(requestId: string, signal: AbortSignal): Promise<Tracking>
  retry(requestId: string, operations: RetryOperation[], idempotencyKey: string): Promise<void>
  list(signal: AbortSignal): Promise<RequestSummary[]>
  remove(requestId: string): Promise<void>
}

export function createApiGenerationTransport(baseUrl: string, accessToken: string): GenerationTransport {
  const api = createApiClient(baseUrl, accessToken)

  return {
    async start(prompt, idempotencyKey) {
      const { data, error, response } = await api.POST('/api/generations', {
        body: { prompt },
        headers: { 'Idempotency-Key': idempotencyKey },
        signal: withTimeout(),
      })
      if (!data || !response.ok) throw requestError(response.status, error)
      return data.requestId
    },
    async status(requestID, signal) {
      const { data, error, response } = await api.GET('/api/generations/{requestID}/status', {
        params: { path: { requestID } },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status, error)
      return data
    },
    async submit(requestID, body) {
      const { error, response } = await api.POST('/api/generations/{requestID}/requirements/answers', {
        params: { path: { requestID } },
        body,
        signal: withTimeout(),
      })
      if (!response.ok) throw requestError(response.status, error)
    },
    async confirm(requestID, body) {
      const { error, response } = await api.POST('/api/generations/{requestID}/requirements/confirm', {
        params: { path: { requestID } },
        body,
        signal: withTimeout(),
      })
      if (!response.ok) throw requestError(response.status, error)
    },
    async cancel(requestID) {
      const { error, response } = await api.POST('/api/generations/{requestID}/requirements/cancel', {
        params: { path: { requestID } },
        signal: withTimeout(),
      })
      if (!response.ok) throw requestError(response.status, error)
    },
    async tracking(requestID, signal) {
      const { data, error, response } = await api.GET('/api/generations/{requestID}/tracking', {
        params: { path: { requestID } },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status, error)
      return data
    },
    async retry(requestID, operations, idempotencyKey) {
      const { error, response } = await api.POST('/api/generations/{requestID}/retry-failed', {
        params: { path: { requestID }, header: { 'Idempotency-Key': idempotencyKey } },
        body: { operations },
        signal: withTimeout(),
      })
      if (!response.ok) throw requestError(response.status, error)
    },
    async list(signal) {
      const { data, error, response } = await api.GET('/api/generations', {
        params: { query: { pageSize: listedRequests } },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status, error)
      return data.items
    },
    async remove(requestID) {
      const { error, response } = await api.DELETE('/api/generations/{requestID}', {
        params: { path: { requestID } },
        signal: withTimeout(),
      })
      if (!response.ok) throw requestError(response.status, error)
    },
  }
}
