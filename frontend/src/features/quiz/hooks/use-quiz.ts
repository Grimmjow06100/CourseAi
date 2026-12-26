import { useEffect, useRef } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { retryRead } from '@/shared/api/api-client'
import { quizQueryKeys } from '@/shared/api/query-keys'
import type { QuizTransport } from '../api/quiz-api'
import type { QuizAnswer } from '../model/quiz'

/**
 * The server shuffles the options on every read, so the quiz is never reloaded while the learner
 * answers it. A new attempt reads it again.
 */
export function useQuiz(transport: QuizTransport, quizId: string, onAttempt: () => void) {
  const controller = useRef<AbortController | null>(null)
  useEffect(() => () => controller.current?.abort(), [])

  const quiz = useQuery({
    queryKey: quizQueryKeys.detail(quizId),
    queryFn: ({ signal }) => transport.quiz(quizId, signal),
    retry: retryRead,
    staleTime: Infinity,
    gcTime: 0,
  })
  const attempt = useMutation({
    retry: false,
    mutationFn(answers: QuizAnswer[]) {
      controller.current = new AbortController()
      return transport.attempt(quizId, answers, controller.current.signal)
    },
    onSuccess: onAttempt,
  })

  async function restart() {
    await quiz.refetch()
    attempt.reset()
  }

  return { quiz, attempt, restart }
}
