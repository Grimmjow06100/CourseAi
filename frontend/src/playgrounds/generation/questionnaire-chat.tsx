import { useEffect, useId, useRef, useState } from 'react'
import { ArrowLeft, ArrowRight, Send } from 'lucide-react'
import type { SubmitEvent } from 'react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { ChatBubble } from './chat-bubble'
import type { Answer, Question, Questionnaire } from './generation-transport'
import {
  answerFor,
  levelError,
  nextQuestion,
  rememberAnswer,
  selectionLimit,
  toggleSelection,
} from './questionnaire'
import type { AnswerMemory, AnswerStep } from './questionnaire'
import type { ConversationMessage } from './use-generation-conversation'

interface QuestionnaireChatProps {
  questionnaire: Questionnaire
  busy: boolean
  submit: (answers: Answer[], transcript: ConversationMessage[]) => void
}

export function QuestionnaireChat({ questionnaire, busy, submit }: QuestionnaireChatProps) {
  const { questions } = questionnaire
  const [steps, setSteps] = useState<AnswerStep[]>([])
  const [memory, setMemory] = useState<AnswerMemory>({})
  const cursorRef = useRef<HTMLDivElement>(null)
  const current = nextQuestion(questions, steps)
  const answers = steps.flatMap((step) => (step.response ? [step.response.answer] : []))
  const currentId = current?.id

  useEffect(() => {
    cursorRef.current?.focus({ preventScroll: true })
  }, [currentId])

  function record(question: Question, response: AnswerStep['response']) {
    setSteps((previous) => [...previous, { question, response }])
    setMemory((previous) => rememberAnswer(questions, previous, question.id, response))
  }

  function goBack() {
    setSteps(steps.slice(0, -1))
  }

  function send() {
    if (busy) return
    const transcript = steps.flatMap<ConversationMessage>(({ question, response }) => [
      { id: `${question.id}:question`, role: 'assistant', text: question.question },
      { id: `${question.id}:answer`, role: 'learner', text: response?.label ?? 'Question passée' },
    ])
    submit(answers, transcript)
  }

  return (
    <>
      {steps.map(({ question, response }) => (
        <div className="gen-question-exchange" key={question.id}>
          <ChatBubble>
            <p>{question.question}</p>
          </ChatBubble>
          <ChatBubble role="learner">
            <p>{response?.label ?? 'Question passée'}</p>
          </ChatBubble>
        </div>
      ))}
      <div
        ref={cursorRef}
        role="group"
        tabIndex={-1}
        aria-label={current ? current.question : 'Envoi des réponses'}
      >
        <ChatBubble>
          {current ? (
            <QuestionEditor
              key={current.id}
              question={current}
              initial={memory[current.id]?.answer}
              position={steps.length + 1}
              canGoBack={steps.length > 0}
              goBack={goBack}
              check={(answer) => levelError(steps, current, answer)}
              record={(response) => record(current, response)}
            />
          ) : (
            <div className="gen-round-submit">
              <p className="gen-bubble-title">Prêt à envoyer tes réponses ?</p>
              <p className="gen-subtle">
                Tu ne pourras plus les modifier ensuite. Je prépare le brief dès l’envoi.
              </p>
              <div className="gen-actions">
                {steps.length > 0 && (
                  <Button type="button" variant="ghost" size="sm" onClick={goBack} disabled={busy}>
                    <ArrowLeft size={16} aria-hidden="true" />
                    Revenir
                  </Button>
                )}
                <Button type="button" onClick={send} disabled={busy}>
                  {busy ? 'Envoi des réponses…' : 'Envoyer mes réponses'}
                  <Send size={15} aria-hidden="true" />
                </Button>
              </div>
            </div>
          )}
        </ChatBubble>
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
  position: number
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
      <div className="gen-choice" key={option.value} data-selected={checked}>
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
        <Label htmlFor={optionId} className="min-w-0 flex-1 cursor-pointer self-stretch leading-normal">
          {option.label}
        </Label>
      </div>
    )
  })

  return (
    <form onSubmit={send} className="gen-question">
      <p className="gen-question-meta">Question {position}</p>
      <fieldset aria-describedby={errorId}>
        <legend id={questionLabel} className="gen-bubble-title">
          {question.question}
        </legend>
        {multi && <p className="gen-subtle">Jusqu’à {limit} réponses.</p>}
        {multi ? (
          <div className="gen-choices">{choiceRows}</div>
        ) : (
          <RadioGroup
            className="gen-choices"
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
      <div className="gen-actions">
        {canGoBack && (
          <Button type="button" variant="ghost" size="sm" onClick={goBack}>
            <ArrowLeft size={16} aria-hidden="true" />
            Revenir
          </Button>
        )}
        {!question.required && (
          <Button type="button" variant="ghost" size="sm" onClick={() => record(null)}>
            Passer
          </Button>
        )}
        <Button type="submit" disabled={!selections.length}>
          Continuer
          <ArrowRight size={16} aria-hidden="true" />
        </Button>
      </div>
    </form>
  )
}
