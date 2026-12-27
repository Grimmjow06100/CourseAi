import { useMemo, useState } from 'react'
import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { AuthConfigurationError, CognitoSession } from '@/features/authentication/components/cognito-session'
import { readApplicationMode } from '@/features/authentication/model/auth-config'
import type { VerifiedApiSession } from '@/features/authentication/model/verified-session'
import { createApiCatalogTransport } from '@/features/catalog/api/catalog-api'
import { createApiCourseTransport } from '@/features/course-reader/api/course-api'
import { createApiGenerationTransport } from '@/features/generation/api/generation-api'
import { createApiQuizTransport } from '@/features/quiz/api/quiz-api'
import { isSessionRejected } from '@/shared/api/api-client'
import { usePageFocus } from './page-focus'
import { ProductContext } from './product-context'

export function ProductLayout() {
  const mode = readApplicationMode({ ...import.meta.env, DEV: false }, window.location.origin)
  if (mode.kind !== 'authenticated') return <AuthConfigurationError />

  return (
    <CognitoSession config={mode.config} mockHref={undefined}>
      {(session) => <ProductSession session={session} />}
    </CognitoSession>
  )
}

/** CognitoSession mounts this once per user, so a cache never outlives the user it belongs to. */
function ProductSession({ session }: { session: VerifiedApiSession }) {
  const { apiBaseUrl, accessToken, signOut, expire } = session
  usePageFocus()
  const [client] = useState(() => {
    const onError = (error: Error) => {
      if (isSessionRejected(error)) expire()
    }
    return new QueryClient({
      queryCache: new QueryCache({ onError }),
      mutationCache: new MutationCache({ onError }),
    })
  })
  const transports = useMemo(
    () => ({
      catalog: createApiCatalogTransport(apiBaseUrl, accessToken),
      courses: createApiCourseTransport(apiBaseUrl, accessToken),
      quizzes: createApiQuizTransport(apiBaseUrl, accessToken),
      generations: createApiGenerationTransport(apiBaseUrl, accessToken),
    }),
    [apiBaseUrl, accessToken],
  )

  return (
    <QueryClientProvider client={client}>
      <ProductContext value={{ ...transports, signOut }}>
        <Outlet />
      </ProductContext>
    </QueryClientProvider>
  )
}
