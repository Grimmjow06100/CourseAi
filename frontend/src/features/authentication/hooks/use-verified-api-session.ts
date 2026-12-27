import { useEffect, useState } from 'react'
import { verifyApiSession } from '../api/session-api'

export function useVerifiedApiSession(apiBaseUrl: string, token: string) {
  const [attempt, setAttempt] = useState(0)
  const [check, setCheck] = useState<{
    token: string
    attempt: number
    result: Awaited<ReturnType<typeof verifyApiSession>>
  }>()

  const [acceptedToken, setAcceptedToken] = useState<string>()

  useEffect(() => {
    const controller = new AbortController()
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(8000)])
    void verifyApiSession(apiBaseUrl, token, signal).then(
      (result) => {
        if (!controller.signal.aborted) settle(result)
      },
      () => {
        if (!controller.signal.aborted) settle('unavailable')
      },
    )
    return () => controller.abort()

    function settle(result: Awaited<ReturnType<typeof verifyApiSession>>) {
      setCheck({ token, attempt, result })
      // An outage during a renewal must not close the open page: the API still checks each request.
      setAcceptedToken((current) =>
        result === 'accepted' || (result === 'unavailable' && current !== undefined) ? token : undefined,
      )
    }
  }, [apiBaseUrl, attempt, token])

  // The accepted token stays in use while a renewal for this principal is verified.
  return {
    acceptedToken,
    result: check?.token === token && check.attempt === attempt ? check.result : undefined,
    retry: () => setAttempt((previous) => previous + 1),
  }
}
