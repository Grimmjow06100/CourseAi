import { Checkbox } from '@/components/ui/checkbox'
import { Card, CardContent } from '@/components/ui/card'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { ChevronDown, Lightbulb, LockKeyhole } from 'lucide-react'
import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { Exercise, LessonSolutions, Quiz } from '@/shared/api/types'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Markdown } from '@/shared/ui/markdown'
import { gradeQuizAnswer } from './quiz-grading'

function ExerciseBlock({
  exercise,
  solutions,
  reveal,
  loading,
}: {
  exercise: Exercise
  solutions: LessonSolutions | undefined
  reveal: () => void
  loading: boolean
}) {
  const { t } = useTranslation()
  const [hintsOpen, setHintsOpen] = useState(false)
  const hintsId = useId()
  const [revealed, setRevealed] = useState(false)
  const correction = revealed
    ? solutions?.exercises.find((item) => item.exerciseId === exercise.id)
    : undefined
  return (
    <Card>
      <CardContent>
        <p className="font-mono text-xs uppercase text-muted-foreground">
          {t(`lesson.activityType.${exercise.type}`)} · {t(`design.${exercise.difficulty}`)}
        </p>
        <h3 className="mt-2 text-lg font-semibold">{exercise.title}</h3>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">{exercise.objective}</p>
        <div aria-live="polite">
          {correction ? (
            <div className="mt-5">
              <h4 className="mb-3 text-sm font-semibold">{t('lesson.solution')}</h4>
              <Markdown>{correction.correctionMarkdown}</Markdown>
            </div>
          ) : (
            <>
              <div className="mt-5">
                <Markdown>{exercise.instructionsMarkdown}</Markdown>
              </div>
              {exercise.contentMarkdown ? (
                <div className="mt-5">
                  <Markdown>{exercise.contentMarkdown}</Markdown>
                </div>
              ) : null}
              {exercise.payload.tasks.length ? (
                <div className="mt-5">
                  <h4 className="text-sm font-semibold">{t('lesson.tasks')}</h4>
                  <ol className="mt-2 list-decimal space-y-2 pl-5 text-sm text-muted-foreground">
                    {exercise.payload.tasks.map((task) => (
                      <li key={task}>{task}</li>
                    ))}
                  </ol>
                </div>
              ) : null}
              {exercise.payload.starterCode ? (
                <div className="mt-5">
                  <Markdown>{`\`\`\`\n${exercise.payload.starterCode}\n\`\`\``}</Markdown>
                </div>
              ) : null}
              {exercise.payload.expectedOutput ? (
                <div className="mt-5 rounded-md border border-border bg-muted p-3">
                  <h4 className="mb-2 text-sm font-semibold">{t('lesson.expectedOutput')}</h4>
                  <pre className="overflow-x-auto font-mono text-xs">{exercise.payload.expectedOutput}</pre>
                </div>
              ) : null}
              {exercise.payload.resources.length ? (
                <div className="mt-5">
                  <h4 className="text-sm font-semibold">{t('lesson.resources')}</h4>
                  <ul className="mt-2 list-disc space-y-1 pl-5 text-sm text-muted-foreground">
                    {exercise.payload.resources.map((resource) => (
                      <li key={resource}>{resource}</li>
                    ))}
                  </ul>
                </div>
              ) : null}
              {exercise.payload.hints.length ? (
                <div className="mt-5">
                  <Button
                    variant="ghost"
                    size="sm"
                    aria-expanded={hintsOpen}
                    aria-controls={hintsOpen ? hintsId : undefined}
                    onClick={() => setHintsOpen((value) => !value)}
                  >
                    <Lightbulb className="size-4" />
                    {t('lesson.showHints')}
                    <ChevronDown className={`size-4 transition ${hintsOpen ? 'rotate-180' : ''}`} />
                  </Button>
                  {hintsOpen ? (
                    <ul
                      id={hintsId}
                      className="mt-3 space-y-2 border-l-2 border-border pl-4 text-sm text-muted-foreground"
                    >
                      {exercise.payload.hints.map((hint) => (
                        <li key={hint}>{hint}</li>
                      ))}
                    </ul>
                  ) : null}
                </div>
              ) : null}
            </>
          )}
        </div>
        <div className="mt-6 border-t border-border pt-4">
          <Button
            variant="secondary"
            disabled={loading && revealed}
            onClick={() => {
              if (correction) setRevealed(false)
              else {
                setRevealed(true)
                reveal()
              }
            }}
          >
            <LockKeyhole className="size-4" />
            {t(
              correction
                ? 'learning.backExercise'
                : loading && revealed
                  ? 'common.loading'
                  : 'lesson.revealSolution',
            )}
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}

function QuestionCorrection({
  questionType,
  selected,
  solution,
}: {
  questionType: string
  selected: string[]
  solution: LessonSolutions['quizzes'][number]['questions'][number]
}) {
  const { t } = useTranslation()
  const expected = [solution.answer.answer, ...solution.answer.answers].filter((answer): answer is string =>
    Boolean(answer),
  )
  const result = questionType === 'short_answer' ? 'referenceAnswer' : gradeQuizAnswer(selected, expected)
  return (
    <div role="status" className="mt-3 border-l-2 border-border bg-muted px-3 py-3 text-sm">
      <p className="font-semibold">{t(`learning.${result}`)}</p>
      <p className="mt-2">
        {questionType !== 'short_answer' ? `${t('learning.expectedAnswer')} : ` : null}
        {expected.join(', ')}
      </p>
      <div className="mt-2 text-muted-foreground">
        <Markdown>{solution.correction}</Markdown>
      </div>
    </div>
  )
}

function QuizBlock({
  quiz,
  solutions,
  reveal,
  loading,
}: {
  quiz: Quiz
  solutions: LessonSolutions | undefined
  reveal: () => void
  loading: boolean
}) {
  const { t } = useTranslation()
  const [answers, setAnswers] = useState<Record<number, string[]>>({})
  const [revealed, setRevealed] = useState(false)
  const solution = revealed ? solutions?.quizzes.find((item) => item.quizId === quiz.id) : undefined
  return (
    <Card>
      <CardContent>
        <p className="font-mono text-xs uppercase text-muted-foreground">
          {t(`lesson.activityType.${quiz.type}`)} · {t(`design.${quiz.difficulty}`)}
        </p>
        <h3 className="mt-2 text-lg font-semibold">{quiz.title}</h3>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">{quiz.objective}</p>
        <div className="mt-6 space-y-7">
          {quiz.questions.map((question) => {
            const questionSolution = solution?.questions.find((item) => item.order === question.order)
            const multiple = question.type === 'multiple_choice'
            return (
              <fieldset key={question.order} disabled={revealed}>
                <legend className="text-sm font-semibold">
                  {question.order}. {question.question}
                </legend>
                {question.type === 'short_answer' ? (
                  <Input
                    className="mt-3"
                    aria-label={t('lesson.shortAnswer')}
                    value={answers[question.order]?.[0] ?? ''}
                    onChange={(event) =>
                      setAnswers((current) => ({ ...current, [question.order]: [event.target.value] }))
                    }
                  />
                ) : multiple ? (
                  <div className="mt-3 space-y-2">
                    {question.options.map((option) => {
                      const checked = answers[question.order]?.includes(option.text) ?? false
                      return (
                        <label
                          key={option.order}
                          className="flex cursor-pointer min-h-11 items-center gap-3 text-sm"
                        >
                          <Checkbox
                            disabled={revealed}
                            checked={checked}
                            onCheckedChange={(next) =>
                              setAnswers((current) => ({
                                ...current,
                                [question.order]:
                                  next === true
                                    ? [...(current[question.order] ?? []), option.text]
                                    : (current[question.order] ?? []).filter(
                                        (value) => value !== option.text,
                                      ),
                              }))
                            }
                          />
                          {option.text}
                        </label>
                      )
                    })}
                  </div>
                ) : (
                  <RadioGroup
                    disabled={revealed}
                    aria-label={question.question}
                    className="mt-3 space-y-2"
                    value={answers[question.order]?.[0] ?? ''}
                    onValueChange={(value) =>
                      setAnswers((current) => ({ ...current, [question.order]: [value] }))
                    }
                  >
                    {question.options.map((option) => (
                      <label
                        key={option.order}
                        className="flex cursor-pointer min-h-11 items-center gap-3 text-sm"
                      >
                        <RadioGroupItem value={option.text} />
                        {option.text}
                      </label>
                    ))}
                  </RadioGroup>
                )}
                {questionSolution ? (
                  <QuestionCorrection
                    questionType={question.type}
                    selected={answers[question.order] ?? []}
                    solution={questionSolution}
                  />
                ) : null}
              </fieldset>
            )
          })}
        </div>
        <Button
          className="mt-6"
          variant="secondary"
          disabled={loading && revealed}
          onClick={() => {
            if (solution) {
              setRevealed(false)
              setAnswers({})
            } else {
              setRevealed(true)
              reveal()
            }
          }}
        >
          <LockKeyhole className="size-4" />
          {t(
            solution ? 'learning.retryQuiz' : loading && revealed ? 'common.loading' : 'lesson.checkAnswers',
          )}
        </Button>
      </CardContent>
    </Card>
  )
}

export function LessonActivities({
  exercises,
  quizzes,
  solutions,
  onReveal,
  loading = false,
}: {
  exercises: Exercise[]
  quizzes: Quiz[]
  solutions: LessonSolutions | undefined
  onReveal: () => void
  loading?: boolean
}) {
  const { t } = useTranslation()
  if (exercises.length === 0 && quizzes.length === 0) return null
  return (
    <div className="mt-12 space-y-10">
      {exercises.length ? (
        <section>
          <h2 className="mb-4 text-xl font-semibold">{t('lesson.exercises')}</h2>
          <div className="space-y-5">
            {exercises.map((exercise) => (
              <ExerciseBlock
                key={exercise.id}
                exercise={exercise}
                solutions={solutions}
                reveal={onReveal}
                loading={loading}
              />
            ))}
          </div>
        </section>
      ) : null}
      {quizzes.length ? (
        <section>
          <h2 className="mb-4 text-xl font-semibold">{t('lesson.quizzes')}</h2>
          <div className="space-y-5">
            {quizzes.map((quiz) => (
              <QuizBlock
                key={quiz.id}
                quiz={quiz}
                solutions={solutions}
                reveal={onReveal}
                loading={loading}
              />
            ))}
          </div>
        </section>
      ) : null}
    </div>
  )
}
