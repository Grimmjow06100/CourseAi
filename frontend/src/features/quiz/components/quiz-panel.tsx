import type { ReactNode } from 'react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { ApiRequestError, requestErrorMessage } from '@/shared/api/api-client'
import { useQuiz } from '../hooks/use-quiz'
import { QuizForm } from './quiz-form'
import { QuizResults } from './quiz-results'
import type { QuizAttempt } from '../model/quiz'

type Transport = Parameters<typeof useQuiz>[0]

export function QuizPanel({
  quizId,
  transport,
  onAttempt,
  openLesson,
  onStart,
  actions,
}: {
  quizId: string
  transport: Transport
  /** A graded attempt can unlock a quiz or complete a module: the caller reloads the course. */
  onAttempt: () => void
  openLesson: (lessonId: string) => void
  /** The first answer is given: leaving now would lose it. */
  onStart?: () => void
  /** Ways out of the quiz, shown beside its own buttons. */
  actions?: (attempt: QuizAttempt | undefined) => ReactNode
}) {
  const { quiz, attempt, restart } = useQuiz(transport, quizId, onAttempt)

  if (!quiz.data) {
    if (!quiz.isError) return <p role="status">Chargement du quiz…</p>
    const locked = quiz.error instanceof ApiRequestError && quiz.error.status === 409
    return (
      <QuizAlert
        message={
          locked
            ? 'Ce quiz est encore verrouillé. Termine d’abord les étapes précédentes.'
            : requestErrorMessage(quiz.error)
        }
        retry={() => void quiz.refetch()}
      />
    )
  }

  const { title, objective, passed, passingScorePercent } = quiz.data
  return (
    <div className="grid gap-5">
      <header className="grid gap-2">
        <div className="flex flex-wrap items-center gap-2">
          <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
          {(passed || attempt.data?.passed) && <Badge variant="secondary">Réussi</Badge>}
        </div>
        <p className="text-muted-foreground">{objective}</p>
        <p className="text-sm text-muted-foreground">
          {passingScorePercent} % de bonnes réponses pour réussir, sans limite de tentatives.
        </p>
      </header>
      {attempt.data ? (
        <QuizResults
          quiz={quiz.data}
          attempt={attempt.data}
          restarting={quiz.isFetching}
          restart={() => void restart()}
          openLesson={openLesson}
          actions={actions?.(attempt.data)}
        />
      ) : (
        <QuizForm
          quiz={quiz.data}
          busy={attempt.isPending}
          submit={(answers) => attempt.mutate(answers)}
          onStart={onStart}
          actions={actions?.(undefined)}
        />
      )}
      {attempt.isError && <QuizAlert message={requestErrorMessage(attempt.error)} />}
    </div>
  )
}

function QuizAlert({ message, retry }: { message: string; retry?: () => void }) {
  return (
    <Alert variant="destructive">
      <AlertDescription>
        <p>{message}</p>
        {retry && (
          <Button type="button" variant="link" className="h-auto p-0 text-current" onClick={retry}>
            Réessayer
          </Button>
        )}
      </AlertDescription>
    </Alert>
  )
}
