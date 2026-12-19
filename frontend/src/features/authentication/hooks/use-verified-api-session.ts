import { useEffect, useState } from 'react'
import { verifyApiSession } from '../api/session-api'

export function useVerifiedApiSession(apiBaseUrl: string, token: string) {
  const [attempt, setAttempt] = useState(0)
  const [check, setCheck] = useState<{
    token: string
    attempt: number
    result: Awaited<ReturnType<typeof verifyApiSession>>
  }>()

  useEffect(() => {
    const controller = new AbortController()
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(8000)])
    void verifyApiSession(apiBaseUrl, token, signal).then(
      (result) => {
        if (!controller.signal.aborted) setCheck({ token, attempt, result })
      },
      () => {
        if (!controller.signal.aborted) setCheck({ token, attempt, result: 'unavailable' })
      },
    )
    return () => controller.abort()
  }, [apiBaseUrl, attempt, token])

  // Keep the accepted token during verification of a renewal for this principal.
  return {
    acceptedToken: check?.result === 'accepted' ? check.token : undefined,
    result: check?.token === token && check.attempt === attempt ? check.result : undefined,
    retry: () => setAttempt((previous) => previous + 1),
  }
}
