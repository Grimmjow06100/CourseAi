import createClient from 'openapi-fetch'
import type { paths } from './schema.gen'

const requestTimeout = 12_000

const statusMessages: Partial<Record<number, string>> = {
  400: 'L’API a refusé la demande. Vérifie les informations saisies.',
  401: 'Ta session n’est plus valide. Reconnecte-toi pour continuer.',
  403: 'Ta session n’a pas accès à cette ressource.',
  404: 'Cette ressource n’est plus accessible avec cette session.',
  409: 'L’état a évolué. Il va être rechargé.',
  429: 'Trop de requêtes successives. Attends un instant puis réessaie.',
  503: 'L’API est temporairement indisponible. Réessaie dans un instant.',
}

/** The stable `code` of the API says more than the HTTP status, so it is read first. */
const codeMessages: Partial<Record<string, string>> = {
  active_generation_limit_exceeded:
    'Tu as déjà atteint la limite de formations en préparation. Attends la fin d’une génération, ou annule une demande qui attend tes réponses.',
  daily_generation_limit_exceeded: 'Tu as atteint la limite de demandes sur 24 heures. Réessaie plus tard.',
  rate_limit_exceeded: 'Trop de requêtes successives. Attends un instant puis réessaie.',
  generation_queue_saturated:
    'Trop de formations sont en préparation en ce moment. Réessaie dans quelques minutes.',
}

export class ApiRequestError extends Error {
  constructor(message: string, status: number, code?: string) {
    super(message)
    this.status = status
    this.code = code
  }

  readonly status: number
  readonly code: string | undefined
}

export function createApiClient(baseUrl: string, accessToken: string) {
  return createClient<paths>({
    baseUrl,
    headers: { Authorization: `Bearer ${accessToken}` },
    cache: 'no-store',
    redirect: 'error',
  })
}

export function withTimeout(signal?: AbortSignal) {
  const timeout = AbortSignal.timeout(requestTimeout)
  return signal ? AbortSignal.any([signal, timeout]) : timeout
}

/** The body is unknown: a proxy can answer in place of the API, without its error format. */
export function requestError(status: number, body?: unknown) {
  const code = errorCode(body)
  const message = (code && codeMessages[code]) ?? statusMessages[status]
  return new ApiRequestError(message ?? 'La requête a échoué. Tu peux réessayer.', status, code)
}

function errorCode(body: unknown) {
  return typeof body === 'object' && body !== null && 'code' in body && typeof body.code === 'string'
    ? body.code
    : undefined
}

export function isSessionRejected(error: Error) {
  return error instanceof ApiRequestError && error.status === 401
}

export function requestErrorMessage(error: Error) {
  return error instanceof ApiRequestError
    ? error.message
    : 'La connexion a échoué. Vérifie que le service est disponible puis réessaie.'
}

/** Reads are retried once, except when the server already gave a definitive answer. */
export function retryRead(failureCount: number, error: Error) {
  return failureCount < 1 && (!(error instanceof ApiRequestError) || error.status >= 500)
}
