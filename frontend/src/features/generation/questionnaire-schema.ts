import { z } from 'zod'
import type { RequirementAnswer, RequirementQuestion } from '@/shared/api/types'

const draftAnswer = z.object({ value: z.string(), selectedValues: z.array(z.string()) })
export type DraftAnswer = z.infer<typeof draftAnswer>
export interface QuestionnaireValues {
  answers: DraftAnswer[]
}

/** Applicability propagates through parents so hidden stale answers cannot activate descendants. */
export function applicableQuestions(questions: RequirementQuestion[], answers: DraftAnswer[]) {
  const applicable = (index: number, seen = new Set<number>()): boolean => {
    const question = questions[index]
    if (!question || seen.has(index)) return false
    if (!question.dependsOn) return true
    seen.add(index)
    const parent = questions.findIndex((q) => q.id === question.dependsOn?.questionId)
    if (!applicable(parent, seen)) return false
    const answer = answers[parent]
    const values =
      questions[parent]?.type === 'boolean' ? [answer?.value ?? ''] : (answer?.selectedValues ?? [])
    return values.some((value) => question.dependsOn?.allowedValues.includes(value))
  }
  return questions.map((_, index) => applicable(index))
}

export function answerLimit(question: RequirementQuestion) {
  return question.type === 'single_choice' ? 1 : Math.min(question.maxAnswers || question.options.length, 5)
}

export function questionnaireSchema(questions: RequirementQuestion[]) {
  return z.object({ answers: z.array(draftAnswer).length(questions.length) }).superRefine((data, ctx) => {
    const applicable = applicableQuestions(questions, data.answers)
    let count = 0
    questions.forEach((q, index) => {
      if (!applicable[index]) return
      const answer = data.answers[index]
      if (!answer) return
      const choice = q.type === 'single_choice' || q.type === 'multi_choice'
      const empty = choice ? answer.selectedValues.length === 0 : answer.value.trim() === ''
      const issue = (message: string) =>
        ctx.addIssue({ code: 'custom', message, path: ['answers', index, 'value'] })
      if (empty) {
        if (q.required) issue('required')
        return
      }
      count++
      if (choice) {
        if (
          answer.selectedValues.length > answerLimit(q) ||
          new Set(answer.selectedValues).size !== answer.selectedValues.length ||
          answer.selectedValues.some((value) => !q.options.some((option) => option.value === value))
        )
          issue('choice')
      } else if (q.type === 'free_text') {
        if (Array.from(answer.value.trim()).length > Math.min(q.maxLength || 2000, 2000)) issue('length')
      } else if (q.type === 'boolean') {
        if (!['true', 'false'].includes(answer.value)) issue('boolean')
      } else if (
        !Number.isSafeInteger(Number(answer.value)) ||
        (q.type === 'duration' && Number(answer.value) <= 0)
      )
        issue(q.type === 'duration' ? 'duration' : 'number')
    })
    if (!count) ctx.addIssue({ code: 'custom', message: 'atLeastOne', path: ['root'] })
  })
}

export function serializeAnswers(
  questions: RequirementQuestion[],
  values: QuestionnaireValues,
): RequirementAnswer[] {
  const valid = questionnaireSchema(questions).parse(values)
  const applicable = applicableQuestions(questions, valid.answers)
  return questions.flatMap<RequirementAnswer>((q, index) => {
    if (!applicable[index]) return []
    const answer = valid.answers[index]
    if (!answer) return []
    if (!answer.value.trim() && !answer.selectedValues.length) return []
    const base = { questionId: q.id }
    switch (q.type) {
      case 'single_choice':
      case 'multi_choice':
        return [{ ...base, selectedValues: answer.selectedValues }]
      case 'free_text':
        return [{ ...base, text: answer.value.trim() }]
      case 'duration':
        return [{ ...base, durationMinutes: Number(answer.value) }]
      case 'number':
        return [{ ...base, number: Number(answer.value) }]
      case 'boolean':
        return [{ ...base, boolean: answer.value === 'true' }]
    }
  })
}
