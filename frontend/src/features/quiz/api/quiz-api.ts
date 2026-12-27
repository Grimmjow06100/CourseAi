import { createApiClient, requestError, withTimeout } from '@/shared/api/api-client'
import type { Quiz, QuizAnswer, QuizAttempt } from '../model/quiz'

export interface QuizTransport {
  quiz(quizId: string, signal: AbortSignal): Promise<Quiz>
  attempt(quizId: string, answers: QuizAnswer[], signal: AbortSignal): Promise<QuizAttempt>
}

export function createApiQuizTransport(baseUrl: string, accessToken: string): QuizTransport {
  const api = createApiClient(baseUrl, accessToken)
  return {
    async quiz(quizID, signal) {
      const { data, error, response } = await api.GET('/api/quizzes/{quizID}', {
        params: { path: { quizID } },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status, error)
      return data
    },
    async attempt(quizID, answers, signal) {
      const { data, error, response } = await api.POST('/api/quizzes/{quizID}/attempts', {
        params: { path: { quizID } },
        body: { answers },
        signal: withTimeout(signal),
      })
      if (!data || !response.ok) throw requestError(response.status, error)
      return data
    },
  }
}
