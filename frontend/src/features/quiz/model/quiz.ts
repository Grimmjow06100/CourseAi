import type { components } from '@/shared/api/schema.gen'

type Schemas = components['schemas']

export type Quiz = Schemas['QuizResponse']
export type QuizQuestion = Schemas['QuizQuestionResponse']
export type QuizAnswer = Schemas['QuizAnswerRequest']
export type QuizAttempt = Schemas['QuizAttemptResponse']

/** Selected option ids by question order. */
export type QuizSelections = Readonly<Record<number, string[]>>

export function selectOption(
  selections: QuizSelections,
  question: QuizQuestion,
  optionId: string,
  checked: boolean,
): QuizSelections {
  const current = selections[question.order] ?? []
  const others = current.filter((selected) => selected !== optionId)
  const next = question.type !== 'multiple_choice' ? [optionId] : checked ? [...others, optionId] : others
  return { ...selections, [question.order]: next }
}

/** Returns one answer per question, or null while a question has none. The server grades them. */
export function quizAnswers(quiz: Quiz, selections: QuizSelections): QuizAnswer[] | null {
  const answers = quiz.questions.map(({ order }) => ({
    questionOrder: order,
    selectedOptionIds: selections[order] ?? [],
  }))
  return answers.every((answer) => answer.selectedOptionIds.length > 0) ? answers : null
}
