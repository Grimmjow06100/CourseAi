import createClient from 'openapi-fetch'
import type { paths } from '@/shared/api/schema.gen'
import { GenerationRequestError } from './generation-transport'
import type { GenerationTransport } from './generation-transport'

const requestTimeout = 12_000

const statusMessages: Partial<Record<number, string>> = {
  400: 'L’API a refusé la demande. Vérifie les informations saisies.',
  401: 'Ta session n’est plus valide. Reconnecte-toi pour continuer.',
  403: 'Ta session n’a pas accès à cette demande.',
  404: 'Cette demande n’est plus accessible avec cette session.',
  409: 'La demande a évolué. Le chat recharge son état.',
  429: 'Trop de requêtes successives. Attends un instant puis réessaie.',
  503: 'L’API est temporairement indisponible. Réessaie dans un instant.',
}

export function createApiGenerationTransport(baseUrl: string, accessToken: string): GenerationTransport {
  const api = createClient<paths>({
    baseUrl,
    headers: { Authorization: `Bearer ${accessToken}` },
    cache: 'no-store',
    redirect: 'error',
  })

  return {
    async start(prompt, idempotencyKey, signal) {
      const { data, response } = await api.POST('/api/generations', {
        body: { prompt },
        headers: { 'Idempotency-Key': idempotencyKey },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status)
      return data.requestId
    },
    async status(requestID, signal) {
      const { data, response } = await api.GET('/api/generations/{requestID}/status', {
        params: { path: { requestID } },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status)
      return data
    },
    async submit(requestID, body, signal) {
      const { response } = await api.POST('/api/generations/{requestID}/requirements/answers', {
        params: { path: { requestID } },
        body,
        signal: withTimeout(signal),
      })
      if (!response.ok) throw requestError(response.status)
    },
    async confirm(requestID, requirementsVersion, signal) {
      const { response } = await api.POST('/api/generations/{requestID}/requirements/confirm', {
        params: { path: { requestID } },
        body: { requirementsVersion },
        signal: withTimeout(signal),
      })
      if (!response.ok) throw requestError(response.status)
    },
    async result(requestID, signal) {
      const { data, response } = await api.GET('/api/generations/{requestID}/result', {
        params: { path: { requestID } },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status)

      const { id, title, synopsis, modules } = data.course
      return { id, title, synopsis, modules: modules.map(({ id, title, order }) => ({ id, title, order })) }
    },
  }
}

function withTimeout(signal: AbortSignal) {
  return AbortSignal.any([signal, AbortSignal.timeout(requestTimeout)])
}

function requestError(status: number) {
  return new GenerationRequestError(
    statusMessages[status] ?? 'La requête a échoué. Tu peux réessayer.',
    status,
  )
}
