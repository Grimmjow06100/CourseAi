import { useEffect, useId, useRef, useState } from 'react'
import { ArrowLeft, ArrowRight, Send } from 'lucide-react'
import type { SubmitEvent } from 'react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import type { Answer, Question, Questionnaire } from '../model/generation'
import {
  answerFor,
  levelError,
  nextQuestion,
  rememberAnswer,
  selectionLimit,
  toggleSelection,
} from '../model/questionnaire'
import type { AnswerMemory, AnswerStep } from '../model/questionnaire'
import { LearnerMessage } from './messages'

export function QuestionnaireForm({
  questionnaire,
  busy,
  submit,
}: {
  questionnaire: Questionnaire
  busy: boolean
  submit: (answers: Answer[]) => void
}) {
  const { questions } = questionnaire
  const [steps, setSteps] = useState<AnswerStep[]>([])
  const [memory, setMemory] = useState<AnswerMemory>({})
  const cursor = useRef<HTMLDivElement>(null)
  const current = nextQuestion(questions, steps)
  const currentId = current?.id

  useEffect(() => {
    cursor.current?.focus({ preventScroll: true })
    cursor.current?.scrollIntoView({ block: 'nearest' })
  }, [currentId])

  function record(question: Question, response: AnswerStep['response']) {
    setSteps((previous) => [...previous, { question, response }])
    setMemory((previous) => rememberAnswer(questions, previous, question.id, response))
  }

  function goBack() {
    setSteps(steps.slice(0, -1))
  }

  return (
    <>
      {steps.map(({ question, response }) => (
        <div className="grid gap-3" key={question.id}>
          <p className="text-[0.9375rem] leading-relaxed">{question.question}</p>
          <LearnerMessage>{response?.label ?? 'Question passée'}</LearnerMessage>
        </div>
      ))}
      <div
        ref={cursor}
        role="group"
        tabIndex={-1}
        className="outline-none"
        aria-label={current ? current.question : 'Envoi des réponses'}
      >
        {current ? (
          <QuestionEditor
            key={current.id}
            question={current}
            initial={memory[current.id]?.answer}
            position={`Question ${steps.length + 1} sur ${questions.length} au plus`}
            canGoBack={steps.length > 0}
            goBack={goBack}
            check={(answer) => levelError(steps, current, answer)}
            record={(response) => record(current, response)}
          />
        ) : (
          <div className="grid gap-4">
            <div className="grid gap-1">
              <p className="text-[1.0625rem] font-semibold">Prêt à envoyer tes réponses ?</p>
              <p className="text-sm text-muted-foreground">
                Tu ne pourras plus les modifier ensuite. Je prépare le brief dès l’envoi.
              </p>
            </div>
            <div className="flex flex-wrap gap-2">
              {steps.length > 0 && (
                <Button type="button" variant="ghost" onClick={goBack} disabled={busy}>
                  <ArrowLeft aria-hidden="true" />
                  Revenir
                </Button>
              )}
              <Button
                type="button"
                disabled={busy}
                onClick={() => submit(steps.flatMap(({ response }) => (response ? [response.answer] : [])))}
              >
                {busy ? 'Envoi des réponses…' : 'Envoyer mes réponses'}
                <Send aria-hidden="true" />
              </Button>
            </div>
          </div>
        )}
      </div>
    </>
  )
}

function QuestionEditor({
  question,
  initial,
  position,
  canGoBack,
  goBack,
  check,
  record,
}: {
  question: Question
  initial: Answer | undefined
  position: string
  canGoBack: boolean
  goBack: () => void
  check: (answer: Answer) => string | undefined
  record: (response: AnswerStep['response']) => void
}) {
  const fieldId = useId()
  const [selections, setSelections] = useState(
    () => initial?.selectedValues ?? (typeof initial?.boolean === 'boolean' ? [String(initial.boolean)] : []),
  )
  const [error, setError] = useState('')
  const multi = question.type === 'multi_choice'
  const choices =
    question.type === 'boolean'
      ? [
          { value: 'true', label: 'Oui' },
          { value: 'false', label: 'Non' },
        ]
      : question.options
  const limit = selectionLimit(question)
  const questionLabel = `${fieldId}-question`
  const errorId = error ? `${fieldId}-error` : undefined

  function send(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const response = answerFor(question, selections)
    const problem = 'error' in response ? response.error : check(response.answer)
    if (problem || 'error' in response) {
      setError(problem ?? '')
      return
    }
    record(response)
  }

  const choiceRows = choices.map((option, index) => {
    const optionId = `${fieldId}-option-${index}`
    const checked = selections.includes(option.value)
    const disabled =
      multi && !checked && !toggleSelection(question, selections, option.value, true).includes(option.value)
    return (
      <div
        key={option.value}
        className={`flex min-h-11 items-center gap-3 rounded-lg border px-3.5 ${checked ? 'border-input bg-accent' : 'bg-card'}`}
      >
        {multi ? (
          <Checkbox
            id={optionId}
            checked={checked}
            disabled={disabled}
            aria-invalid={Boolean(error)}
            onCheckedChange={(selected) => {
              setSelections((previous) =>
                toggleSelection(question, previous, option.value, selected === true),
              )
              setError('')
            }}
          />
        ) : (
          <RadioGroupItem id={optionId} value={option.value} />
        )}
        <Label
          htmlFor={optionId}
          className="min-w-0 flex-1 cursor-pointer self-stretch py-2.5 text-[0.9375rem] leading-normal font-normal"
        >
          {option.label}
        </Label>
      </div>
    )
  })

  return (
    <form onSubmit={send} className="grid gap-4">
      <fieldset aria-describedby={errorId} className="min-w-0">
        <legend className="mb-3">
          <span className="block text-[0.8125rem] text-muted-foreground">{position}</span>
          <span id={questionLabel} className="text-[1.0625rem] leading-snug font-semibold">
            {question.question}
          </span>
        </legend>
        {multi && <p className="mb-2 text-sm text-muted-foreground">Jusqu’à {limit} réponses.</p>}
        {multi ? (
          <div className="grid gap-2">{choiceRows}</div>
        ) : (
          <RadioGroup
            className="grid gap-2"
            name={fieldId}
            value={selections[0] ?? ''}
            aria-labelledby={questionLabel}
            aria-invalid={Boolean(error)}
            onValueChange={(selected) => {
              setSelections([selected])
              setError('')
            }}
          >
            {choiceRows}
          </RadioGroup>
        )}
      </fieldset>
      {error && (
        <Alert id={errorId} variant="destructive" className="py-2">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}
      <div className="flex flex-wrap gap-2">
        {canGoBack && (
          <Button type="button" variant="ghost" onClick={goBack}>
            <ArrowLeft aria-hidden="true" />
            Revenir
          </Button>
        )}
        {!question.required && (
          <Button type="button" variant="ghost" onClick={() => record(null)}>
            Passer
          </Button>
        )}
        <Button type="submit" disabled={!selections.length}>
          Continuer
          <ArrowRight aria-hidden="true" />
        </Button>
      </div>
    </form>
  )
}
