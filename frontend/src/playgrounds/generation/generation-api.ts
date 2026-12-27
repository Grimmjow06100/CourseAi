import { createApiClient, requestError, withTimeout } from '@/shared/api/api-client'
import type { GenerationTransport } from './generation-transport'

export function createApiGenerationTransport(baseUrl: string, accessToken: string): GenerationTransport {
  const api = createApiClient(baseUrl, accessToken)

  return {
    async start(prompt, idempotencyKey, signal) {
      const { data, error, response } = await api.POST('/api/generations', {
        body: { prompt },
        headers: { 'Idempotency-Key': idempotencyKey },
        signal: withTimeout(signal),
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
    async submit(requestID, body, signal) {
      const { error, response } = await api.POST('/api/generations/{requestID}/requirements/answers', {
        params: { path: { requestID } },
        body,
        signal: withTimeout(signal),
      })
      if (!response.ok) throw requestError(response.status, error)
    },
    async confirm(requestID, requirementsVersion, overrides, signal) {
      const { error, response } = await api.POST('/api/generations/{requestID}/requirements/confirm', {
        params: { path: { requestID } },
        body: { requirementsVersion, overrides },
        signal: withTimeout(signal),
      })
      if (!response.ok) throw requestError(response.status, error)
    },
    async cancel(requestID, signal) {
      const { error, response } = await api.POST('/api/generations/{requestID}/requirements/cancel', {
        params: { path: { requestID } },
        signal: withTimeout(signal),
      })
      if (!response.ok) throw requestError(response.status, error)
    },
    async result(requestID, signal) {
      const { data, error, response } = await api.GET('/api/generations/{requestID}/result', {
        params: { path: { requestID } },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status, error)

      const { id, title, synopsis, modules } = data.course
      return { id, title, synopsis, modules: modules.map(({ id, title, order }) => ({ id, title, order })) }
    },
  }
}
