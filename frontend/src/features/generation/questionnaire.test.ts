import type { Question } from './generation-transport'
import { answerFor, generationPrompt, nextQuestion, selectionLimit } from './questionnaire'

const parent: Question = {
  id: 'project',
  type: 'boolean',
  question: 'Un projet ?',
  targetFields: ['pedagogy.projectBased'],
  required: true,
  priority: 1,
  options: [],
  dependsOn: null,
  maxAnswers: 0,
  maxLength: 0,
}

const followUp: Question = {
  ...parent,
  id: 'idea',
  type: 'free_text',
  question: 'Quel projet ?',
  targetFields: ['useCase'],
  dependsOn: { questionId: parent.id, allowedValues: ['true'] },
  maxLength: 3,
}

test('asks a dependent question only when the previous answer enables it', () => {
  const questions = [parent, followUp]

  expect(nextQuestion(questions, [])?.id).toBe(parent.id)
  expect(
    nextQuestion(questions, [
      { question: parent, response: { answer: { questionId: parent.id, boolean: true }, label: 'Oui' } },
    ])?.id,
  ).toBe(followUp.id)
  expect(
    nextQuestion(questions, [
      { question: parent, response: { answer: { questionId: parent.id, boolean: false }, label: 'Non' } },
    ]),
  ).toBeUndefined()
})

test('keeps API answer types and bounds when turning editor values into messages', () => {
  expect(answerFor(parent, { selections: ['false'], value: '' })).toEqual({
    answer: { questionId: parent.id, boolean: false },
    label: 'Non',
  })
  expect(answerFor(followUp, { selections: [], value: '  API  ' })).toEqual({
    answer: { questionId: followUp.id, text: 'API' },
    label: 'API',
  })
  expect(answerFor(followUp, { selections: [], value: 'trop long' })).toHaveProperty('error')
  const duration: Question = { ...parent, type: 'duration' }
  expect(answerFor(duration, { selections: [], value: '45' })).toHaveProperty('answer.durationMinutes', 45)
  expect(answerFor(duration, { selections: [], value: '0' })).toHaveProperty('error')
  expect(answerFor(duration, { selections: [], value: '4.5' })).toHaveProperty('error')
  const number: Question = { ...parent, type: 'number' }
  expect(answerFor(number, { selections: [], value: '0' })).toHaveProperty('answer.number', 0)
  expect(selectionLimit({ ...parent, type: 'multi_choice', maxAnswers: 8 })).toBe(5)
})

test('normalizes the prompt and counts Unicode characters for the backend limit', () => {
  expect(generationPrompt.parse('  Apprendre Go  ')).toBe('Apprendre Go')
  expect(generationPrompt.safeParse(' ').success).toBe(false)
  expect(generationPrompt.safeParse('🔧'.repeat(4000)).success).toBe(true)
  expect(generationPrompt.safeParse('🔧'.repeat(4001)).success).toBe(false)
})
