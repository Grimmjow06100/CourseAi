import { useId, useState } from 'react'
import type { ReactNode, SubmitEvent } from 'react'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { quizAnswers, selectOption } from '../model/quiz'
import type { Quiz, QuizAnswer, QuizQuestion, QuizSelections } from '../model/quiz'

export function QuizForm({
  quiz,
  busy,
  submit,
  onStart,
  actions,
}: {
  quiz: Quiz
  busy: boolean
  submit: (answers: QuizAnswer[]) => void
  onStart: (() => void) | undefined
  actions: ReactNode
}) {
  const [selections, setSelections] = useState<QuizSelections>({})
  const answers = quizAnswers(quiz, selections)
  const answered = quiz.questions.filter(({ order }) => selections[order]?.length).length

  function send(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    if (answers && !busy) submit(answers)
  }

  return (
    <form onSubmit={send} className="grid gap-6">
      <ol className="grid gap-5">
        {quiz.questions.map((question) => (
          <li key={question.order}>
            <QuestionField
              question={question}
              total={quiz.questions.length}
              selected={selections[question.order] ?? []}
              disabled={busy}
              change={(optionId, checked) => {
                onStart?.()
                setSelections((previous) => selectOption(previous, question, optionId, checked))
              }}
            />
          </li>
        ))}
      </ol>
      <div className="flex flex-wrap items-center gap-3">
        <Button type="submit" disabled={!answers || busy}>
          {busy ? 'Correction…' : 'Valider mes réponses'}
        </Button>
        {actions}
        <p role="status" className="text-sm text-muted-foreground">
          {answered} sur {quiz.questions.length} questions répondues
        </p>
      </div>
    </form>
  )
}

function QuestionField({
  question,
  total,
  selected,
  disabled,
  change,
}: {
  question: QuizQuestion
  total: number
  selected: string[]
  disabled: boolean
  change: (optionId: string, checked: boolean) => void
}) {
  const id = useId()
  const multiple = question.type === 'multiple_choice'
  const rows = question.options.map((option) => {
    const optionId = `${id}-${option.id}`
    const checked = selected.includes(option.id)
    return (
      <div
        key={option.id}
        data-selected={checked}
        className="flex items-center gap-3 rounded-lg border px-3 data-[selected=true]:border-input data-[selected=true]:bg-accent data-[selected=true]:text-accent-foreground"
      >
        {multiple ? (
          <Checkbox
            id={optionId}
            checked={checked}
            disabled={disabled}
            onCheckedChange={(value) => change(option.id, value === true)}
          />
        ) : (
          <RadioGroupItem id={optionId} value={option.id} />
        )}
        <Label htmlFor={optionId} className="min-w-0 flex-1 cursor-pointer py-3 leading-normal">
          {option.text}
        </Label>
      </div>
    )
  })

  return (
    <fieldset className="grid min-w-0 gap-3 rounded-xl border bg-card p-4">
      <legend id={`${id}-question`} className="contents">
        <span className="block text-sm text-muted-foreground">
          Question {question.order} sur {total}
        </span>
        <span className="block font-semibold">{question.question}</span>
      </legend>
      {multiple ? (
        <>
          <p className="text-sm text-muted-foreground">Plusieurs réponses sont possibles.</p>
          <div className="grid gap-2">{rows}</div>
        </>
      ) : (
        <RadioGroup
          className="grid gap-2"
          aria-labelledby={`${id}-question`}
          value={selected[0] ?? ''}
          disabled={disabled}
          onValueChange={(optionId) => change(optionId, true)}
        >
          {rows}
        </RadioGroup>
      )}
    </fieldset>
  )
}
