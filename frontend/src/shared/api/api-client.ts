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

export class ApiRequestError extends Error {
  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }

  readonly status: number
}

export function createApiClient(baseUrl: string, accessToken: string) {
  return createClient<paths>({
    baseUrl,
    headers: { Authorization: `Bearer ${accessToken}` },
    cache: 'no-store',
    redirect: 'error',
  })
}

export function withTimeout(signal: AbortSignal) {
  return AbortSignal.any([signal, AbortSignal.timeout(requestTimeout)])
}

export function requestError(status: number) {
  return new ApiRequestError(statusMessages[status] ?? 'La requête a échoué. Tu peux réessayer.', status)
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
