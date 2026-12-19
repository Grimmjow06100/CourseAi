import { z } from 'zod'
import type { Answer, Question } from './generation-transport'

export interface AnswerStep {
  question: Question
  response: { answer: Answer; label: string } | null
}

export interface AnswerDraft {
  selections: string[]
  value: string
}

const promptLimit = 4000

export const generationPrompt = z
  .string()
  .trim()
  .min(1, 'Décris la formation que tu veux créer.')
  .refine(
    (value) => Array.from(value).length <= promptLimit,
    'La demande doit faire 4 000 caractères maximum.',
  )

export function selectionLimit(question: Question) {
  return question.type === 'multi_choice' ? Math.min(question.maxAnswers || question.options.length, 5) : 1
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

export function answerFor(
  question: Question,
  draft: AnswerDraft,
): NonNullable<AnswerStep['response']> | { error: string } {
  const questionId = question.id
  switch (question.type) {
    case 'single_choice':
    case 'multi_choice': {
      const selectedValues = [...new Set(draft.selections)]
      const selected = question.options.filter((option) => selectedValues.includes(option.value))
      if (
        selected.length !== selectedValues.length ||
        !selected.length ||
        selected.length > selectionLimit(question)
      ) {
        return { error: 'Choisis une réponse parmi les options proposées.' }
      }
      return {
        answer: { questionId, selectedValues },
        label: selected.map((option) => option.label).join(', '),
      }
    }
    case 'boolean': {
      const selected = draft.selections[0]
      if (selected !== 'true' && selected !== 'false') return { error: 'Choisis oui ou non.' }
      return {
        answer: { questionId, boolean: selected === 'true' },
        label: selected === 'true' ? 'Oui' : 'Non',
      }
    }
    case 'free_text': {
      const max = Math.min(question.maxLength || 2000, 2000)
      const text = draft.value.trim()
      if (!text || Array.from(text).length > max)
        return { error: `Écris une réponse de 1 à ${max} caractères.` }
      return { answer: { questionId, text }, label: text }
    }
    case 'duration':
    case 'number': {
      const value = draft.value.trim()
      const parsed = z.int().safeParse(value ? Number(value) : Number.NaN)
      if (question.type === 'duration') {
        if (!parsed.success || parsed.data <= 0)
          return { error: 'Indique une durée positive en minutes entières.' }
        return { answer: { questionId, durationMinutes: parsed.data }, label: `${parsed.data} min` }
      }
      if (!parsed.success) return { error: 'Indique un nombre entier.' }
      return { answer: { questionId, number: parsed.data }, label: String(parsed.data) }
    }
  }
}
