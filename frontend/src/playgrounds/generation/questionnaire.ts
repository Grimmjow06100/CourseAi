import { z } from 'zod'
import { levelsAreOrdered } from './brief'
import type { Answer, Question } from './generation-transport'

export interface AnswerStep {
  question: Question
  response: { answer: Answer; label: string } | null
}

/** Answers by question, kept while the learner moves back and forth. */
export type AnswerMemory = Readonly<Record<string, AnswerStep['response']>>

const promptLimit = 4000

/** Reserved by the worker for "no preference": never combined with another option. */
const neutralOptions = new Set(['no_preference', 'unknown', 'none'])

export const generationPrompt = z
  .string()
  .trim()
  .min(1, 'Décris la formation que tu veux créer.')
  .refine(
    (value) => Array.from(value).length <= promptLimit,
    'La demande doit faire 4 000 caractères maximum.',
  )

export function selectionLimit(question: Question) {
  return question.type === 'multi_choice' ? question.maxAnswers || question.options.length : 1
}

export function toggleSelection(question: Question, selections: string[], value: string, checked: boolean) {
  if (!checked) return selections.filter((selected) => selected !== value)
  if (neutralOptions.has(value)) return [value]
  const kept = selections.filter((selected) => !neutralOptions.has(selected) && selected !== value)
  return kept.length < selectionLimit(question) ? [...kept, value] : selections
}

export function nextQuestion(questions: Question[], steps: AnswerStep[]) {
  const stepsById = new Map(steps.map((step) => [step.question.id, step.response]))
  return questions.find((question) => {
    if (stepsById.has(question.id)) return false
    const condition = question.dependsOn
    if (!condition) return true
    const parentAnswer = stepsById.get(condition.questionId)?.answer
    if (!parentAnswer) return false
    return (
      Boolean(parentAnswer.selectedValues?.some((value) => condition.allowedValues.includes(value))) ||
      (typeof parentAnswer.boolean === 'boolean' &&
        condition.allowedValues.includes(String(parentAnswer.boolean)))
    )
  })
}

/** Remembers an answer and forgets those of its follow-up questions when it changed. */
export function rememberAnswer(
  questions: Question[],
  memory: AnswerMemory,
  questionId: string,
  response: AnswerStep['response'],
): AnswerMemory {
  if (JSON.stringify(memory[questionId]?.answer) === JSON.stringify(response?.answer)) {
    return { ...memory, [questionId]: response }
  }
  const stale = new Set([questionId])
  // A question always comes after the one it depends on.
  for (const question of questions) {
    if (question.dependsOn && stale.has(question.dependsOn.questionId)) stale.add(question.id)
  }
  const kept = Object.entries(memory).filter(([id]) => !stale.has(id))
  return { ...Object.fromEntries(kept), [questionId]: response }
}

export function answerFor(
  question: Question,
  selections: string[],
): NonNullable<AnswerStep['response']> | { error: string } {
  const questionId = question.id
  if (question.type === 'boolean') {
    const selected = selections[0]
    if (selected !== 'true' && selected !== 'false') return { error: 'Choisis oui ou non.' }
    return {
      answer: { questionId, boolean: selected === 'true' },
      label: selected === 'true' ? 'Oui' : 'Non',
    }
  }
  const selectedValues = [...new Set(selections)]
  const selected = question.options.filter((option) => selectedValues.includes(option.value))
  if (
    selected.length !== selectedValues.length ||
    !selected.length ||
    selected.length > selectionLimit(question)
  ) {
    return { error: 'Choisis une réponse parmi les options proposées.' }
  }
  return { answer: { questionId, selectedValues }, label: selected.map((option) => option.label).join(', ') }
}

/** The server refuses a target level below the current one: tell the learner at once. */
export function levelError(steps: AnswerStep[], question: Question, answer: Answer) {
  const level = (field: string) => {
    const step = [...steps, { question, response: { answer, label: '' } }].find((candidate) =>
      candidate.question.targetFields.includes(field),
    )
    return step?.response?.answer.selectedValues?.[0] ?? ''
  }
  return levelsAreOrdered(level('currentLevel'), level('targetLevel'))
    ? undefined
    : 'Le niveau visé ne peut pas être inférieur à ton niveau actuel.'
}
