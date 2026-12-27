import { useEffect, useRef } from 'react'
import type { ReactNode } from 'react'
import { BookOpen, Check, CircleCheck, CircleX, RotateCcw, X } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { cn } from '@/shared/lib/cn'
import type { Quiz, QuizAttempt, QuizQuestion } from '../model/quiz'

type QuestionResult = QuizAttempt['questions'][number]

export function QuizResults({
  quiz,
  attempt,
  restarting,
  restart,
  openLesson,
  actions,
}: {
  quiz: Quiz
  attempt: QuizAttempt
  restarting: boolean
  restart: () => void
  openLesson: (lessonId: string) => void
  actions: ReactNode
}) {
  const heading = useRef<HTMLHeadingElement>(null)
  useEffect(() => heading.current?.focus(), [])
  const results = new Map(attempt.questions.map((result) => [result.order, result]))

  return (
    <section aria-label="Résultat du quiz" className="grid gap-5">
      <div
        className={cn(
          'grid gap-2 rounded-xl border p-5',
          attempt.passed ? 'border-success/40 bg-success/8' : 'border-warning/40 bg-warning/8',
        )}
      >
        <h2 ref={heading} tabIndex={-1} className="text-lg font-semibold outline-none">
          {attempt.passed ? 'Quiz réussi' : 'Pas encore réussi'} : {attempt.scorePercent} %
        </h2>
        <p>
          {attempt.correctCount} {attempt.correctCount > 1 ? 'bonnes réponses' : 'bonne réponse'} sur{' '}
          {quiz.questions.length}. Il faut {attempt.passingScorePercent} % pour réussir.
        </p>
        <div className="mt-2 flex flex-wrap items-center gap-2">
          {attempt.passed && actions}
          <Button
            type="button"
            variant={attempt.passed ? 'outline' : 'default'}
            disabled={restarting}
            onClick={restart}
          >
            <RotateCcw aria-hidden="true" />
            Refaire le quiz
          </Button>
          {!attempt.passed && actions}
        </div>
      </div>
      <ol className="grid gap-4">
        {quiz.questions.map((question) => {
          const result = results.get(question.order)
          return (
            result && (
              <li key={question.order}>
                <CorrectedQuestion question={question} result={result} openLesson={openLesson} />
              </li>
            )
          )
        })}
      </ol>
    </section>
  )
}

function CorrectedQuestion({
  question,
  result,
  openLesson,
}: {
  question: QuizQuestion
  result: QuestionResult
  openLesson: (lessonId: string) => void
}) {
  const lesson = result.lessonToReview
  return (
    <div className="grid gap-3 rounded-xl border bg-card p-4">
      <div className="flex items-start gap-2">
        {result.correct ? (
          <CircleCheck className="mt-0.5 size-5 flex-none text-success" aria-label="Bonne réponse" />
        ) : (
          <CircleX className="mt-0.5 size-5 flex-none text-destructive" aria-label="Mauvaise réponse" />
        )}
        <h3 className="font-semibold">{question.question}</h3>
      </div>
      <ul className="grid gap-2">
        {question.options.map((option) => {
          const right = result.correctOptionIds.includes(option.id)
          const chosen = result.selectedOptionIds.includes(option.id)
          return (
            <li
              key={option.id}
              className={cn(
                'flex flex-wrap items-center gap-2 rounded-lg border px-3 py-2',
                right && 'border-success/50 bg-success/8',
                chosen && !right && 'border-destructive/50 bg-destructive/8',
              )}
            >
              <span className="min-w-0 flex-1">{option.text}</span>
              {chosen && <Badge variant="outline">Ta réponse</Badge>}
              {right && (
                <Badge variant="outline" className="border-success/50 text-success">
                  <Check aria-hidden="true" />
                  Bonne réponse
                </Badge>
              )}
              {chosen && !right && <X className="size-4 text-destructive" aria-hidden="true" />}
            </li>
          )
        })}
      </ul>
      <p className="text-sm">
        <span className="font-semibold">Explication : </span>
        {result.explanation}
      </p>
      {lesson && (
        <div>
          <Button
            type="button"
            variant="link"
            className="h-auto p-0 text-left whitespace-normal"
            onClick={() => openLesson(lesson.id)}
          >
            <BookOpen aria-hidden="true" />
            Leçon à revoir : {lesson.title}
          </Button>
        </div>
      )}
    </div>
  )
}
