import createClient from 'openapi-fetch'
import type { paths } from '@/shared/api/schema.gen'

export async function verifyApiSession(apiBaseUrl: string, accessToken: string, signal: AbortSignal) {
  const api = createClient<paths>({ baseUrl: apiBaseUrl })
  const { response } = await api.GET('/api/session', {
    headers: { Authorization: `Bearer ${accessToken}` },
    cache: 'no-store',
    redirect: 'error',
    signal,
  })
  if (response.status === 204) return 'accepted'
  if (response.status === 401) return 'rejected'
  return 'unavailable'
}
