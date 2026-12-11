import { useEffect, useId, useRef, useState } from 'react'
import { ArrowLeft, ArrowRight, Send } from 'lucide-react'
import type { SubmitEvent } from 'react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Textarea } from '@/components/ui/textarea'
import { ChatBubble } from './chat-bubble'
import type { Answer, Question, Questionnaire } from './generation-transport'
import { answerFor, nextQuestion, selectionLimit } from './questionnaire'
import type { AnswerStep } from './questionnaire'
import type { ConversationMessage } from './use-generation-conversation'

interface QuestionnaireChatProps {
  questionnaire: Questionnaire
  busy: boolean
  submit: (questionnaire: Questionnaire, answers: Answer[], transcript: ConversationMessage[]) => void
}

export function QuestionnaireChat({ questionnaire, busy, submit }: QuestionnaireChatProps) {
  const [steps, setSteps] = useState<AnswerStep[]>([])
  const [edited, setEdited] = useState<AnswerStep>()
  const cursorRef = useRef<HTMLDivElement>(null)
  const current = nextQuestion(questionnaire.questions, steps)
  const answers = steps.flatMap((step) => (step.response ? [step.response.answer] : []))
  const currentId = current?.id

  useEffect(() => {
    cursorRef.current?.focus({ preventScroll: true })
  }, [currentId])

  function record(question: Question, response: AnswerStep['response']) {
    setSteps((previous) => [...previous, { question, response }])
    setEdited(undefined)
  }

  function goBack() {
    const previous = steps.at(-1)
    if (!previous) return
    setEdited(previous)
    setSteps(steps.slice(0, -1))
  }

  function send() {
    if (!answers.length || busy) return
    const transcript = steps.flatMap<ConversationMessage>(({ question, response }) => [
      { id: `${questionnaire.roundId}:${question.id}:question`, role: 'assistant', text: question.question },
      {
        id: `${questionnaire.roundId}:${question.id}:answer`,
        role: 'learner',
        text: response?.label ?? 'Question passée',
      },
    ])
    submit(questionnaire, answers, transcript)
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
              initial={edited?.question.id === current.id ? edited.response?.answer : undefined}
              position={steps.length + 1}
              sequence={questionnaire.sequence}
              canGoBack={steps.length > 0}
              goBack={goBack}
              record={(response) => record(current, response)}
            />
          ) : (
            <div className="gen-round-submit">
              <p className="gen-bubble-title">Prêt à envoyer tes réponses ?</p>
              <p className="gen-subtle">
                {answers.length === 0
                  ? 'Réponds à au moins une question pour continuer.'
                  : 'Tu peux revenir en arrière ou transmettre ce tour à l’assistant.'}
              </p>
              <div className="gen-actions">
                {steps.length > 0 && (
                  <Button type="button" variant="ghost" size="sm" onClick={goBack} disabled={busy}>
                    <ArrowLeft size={16} aria-hidden="true" />
                    Revenir
                  </Button>
                )}
                <Button type="button" onClick={send} disabled={busy || !answers.length}>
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
  sequence,
  canGoBack,
  goBack,
  record,
}: {
  question: Question
  initial: Answer | undefined
  position: number
  sequence: number
  canGoBack: boolean
  goBack: () => void
  record: (response: AnswerStep['response']) => void
}) {
  const fieldId = useId()
  const [selections, setSelections] = useState(
    () => initial?.selectedValues ?? (typeof initial?.boolean === 'boolean' ? [String(initial.boolean)] : []),
  )
  const [value, setValue] = useState(() => {
    const text = initial?.text ?? initial?.durationMinutes ?? initial?.number
    return text == null ? '' : String(text)
  })
  const [error, setError] = useState('')
  const multi = question.type === 'multi_choice'
  const choices =
    question.type === 'boolean'
      ? [
          { value: 'true', label: 'Oui' },
          { value: 'false', label: 'Non' },
        ]
      : question.options
  const choiceQuestion = multi || question.type === 'single_choice' || question.type === 'boolean'
  const limit = selectionLimit(question)
  const questionLabel = `${fieldId}-question`
  const errorId = error ? `${fieldId}-error` : undefined

  function send(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const response = answerFor(question, { selections, value })
    if ('error' in response) {
      setError(response.error)
      return
    }
    record(response)
  }

  function toggleChoice(option: string, checked: boolean) {
    setSelections((previous) => {
      if (!checked) return previous.filter((selected) => selected !== option)
      if (previous.includes(option) || previous.length >= limit) return previous
      return [...previous, option]
    })
    setError('')
  }

  const choiceRows = choices.map((option, index) => {
    const optionId = `${fieldId}-option-${index}`
    const checked = selections.includes(option.value)
    const disabled = multi && !checked && selections.length >= limit
    return (
      <div className="gen-choice" key={option.value} data-selected={checked}>
        {multi ? (
          <Checkbox
            id={optionId}
            checked={checked}
            disabled={disabled}
            aria-invalid={Boolean(error)}
            onCheckedChange={(selected) => toggleChoice(option.value, selected === true)}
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
      <p className="gen-question-meta">
        Tour {sequence} · Question {position}
      </p>
      <fieldset aria-describedby={errorId}>
        <legend id={questionLabel} className="gen-bubble-title">
          {question.question}
        </legend>
        {multi && <p className="gen-subtle">Jusqu’à {limit} réponses.</p>}
        {choiceQuestion ? (
          multi ? (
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
          )
        ) : (
          <div className="gen-answer-label">
            <Label htmlFor={fieldId} className="sr-only">
              {question.type === 'duration' ? 'Durée en minutes' : 'Ta réponse'}
            </Label>
            {question.type === 'free_text' ? (
              <Textarea
                id={fieldId}
                rows={2}
                aria-invalid={Boolean(error)}
                value={value}
                placeholder="Écris ici…"
                onChange={(event) => {
                  setValue(event.currentTarget.value)
                  setError('')
                }}
              />
            ) : (
              <div className="gen-number-answer">
                <Input
                  id={fieldId}
                  type="number"
                  step={1}
                  min={question.type === 'duration' ? 1 : undefined}
                  aria-invalid={Boolean(error)}
                  value={value}
                  onChange={(event) => {
                    setValue(event.currentTarget.value)
                    setError('')
                  }}
                />
                {question.type === 'duration' && <span aria-hidden="true">minutes</span>}
              </div>
            )}
          </div>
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
        <Button type="submit" disabled={choiceQuestion ? !selections.length : !value.trim()}>
          Continuer
          <ArrowRight size={16} aria-hidden="true" />
        </Button>
      </div>
    </form>
  )
}
