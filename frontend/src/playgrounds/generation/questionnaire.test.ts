import type { Question } from './generation-transport'
import {
  answerFor,
  generationPrompt,
  levelError,
  nextQuestion,
  rememberAnswer,
  selectionLimit,
  toggleSelection,
} from './questionnaire'

const parent: Question = {
  id: 'work',
  type: 'boolean',
  question: 'Pour ton travail ?',
  targetFields: ['learner.context'],
  required: true,
  priority: 1,
  options: [],
  dependsOn: null,
  maxAnswers: 1,
}

const followUp: Question = {
  ...parent,
  id: 'usage',
  type: 'multi_choice',
  question: 'Quels usages ?',
  targetFields: ['goals'],
  dependsOn: { questionId: parent.id, allowedValues: ['true'] },
  options: [
    { value: 'local', label: 'Local' },
    { value: 'production', label: 'Production' },
    { value: 'debug', label: 'Diagnostic' },
    { value: 'no_preference', label: 'Sans préférence' },
  ],
  maxAnswers: 2,
}

const detail: Question = {
  ...followUp,
  id: 'detail',
  dependsOn: { questionId: followUp.id, allowedValues: ['production'] },
}

const yes = { answer: { questionId: parent.id, boolean: true }, label: 'Oui' }
const no = { answer: { questionId: parent.id, boolean: false }, label: 'Non' }
const usage = { answer: { questionId: followUp.id, selectedValues: ['production'] }, label: 'Production' }
const detailed = { answer: { questionId: detail.id, selectedValues: ['local'] }, label: 'Local' }

test('asks a dependent question only when the previous answer enables it', () => {
  const questions = [parent, followUp]

  expect(nextQuestion(questions, [])?.id).toBe(parent.id)
  expect(nextQuestion(questions, [{ question: parent, response: yes }])?.id).toBe(followUp.id)
  expect(nextQuestion(questions, [{ question: parent, response: no }])).toBeUndefined()
})

test('forgets the answers of every follow-up question when their parent changes', () => {
  const questions = [parent, followUp, detail]
  const memory = { work: yes, usage, detail: detailed }

  expect(rememberAnswer(questions, memory, 'work', yes)).toEqual(memory)
  expect(rememberAnswer(questions, memory, 'work', no)).toEqual({ work: no })
  expect(rememberAnswer(questions, memory, 'detail', null)).toEqual({ work: yes, usage, detail: null })
})

test('keeps API answer types when turning selections into messages', () => {
  expect(answerFor(parent, ['false'])).toEqual(no)
  expect(answerFor(followUp, ['production', 'local'])).toEqual({
    answer: { questionId: 'usage', selectedValues: ['production', 'local'] },
    label: 'Local, Production',
  })
  expect(answerFor(followUp, ['missing'])).toHaveProperty('error')
  expect(answerFor(followUp, [])).toHaveProperty('error')
  expect(selectionLimit({ ...followUp, maxAnswers: 0 })).toBe(4)
})

test('never combines a neutral option with another one and respects the limit', () => {
  expect(toggleSelection(followUp, ['local'], 'production', true)).toEqual(['local', 'production'])
  expect(toggleSelection(followUp, ['local', 'production'], 'debug', true)).toEqual(['local', 'production'])
  expect(toggleSelection(followUp, ['local', 'production'], 'no_preference', true)).toEqual(['no_preference'])
  expect(toggleSelection(followUp, ['no_preference'], 'local', true)).toEqual(['local'])
  expect(toggleSelection(followUp, ['local'], 'local', false)).toEqual([])
})

test('refuses a target level below the current one', () => {
  const level = (id: string, field: string): Question => ({
    ...parent,
    id,
    type: 'single_choice',
    targetFields: [field],
  })
  const current = level('current', 'currentLevel')
  const target = level('target', 'targetLevel')
  const steps = [
    {
      question: current,
      response: { answer: { questionId: 'current', selectedValues: ['advanced'] }, label: 'Avancé' },
    },
  ]

  expect(levelError(steps, target, { questionId: 'target', selectedValues: ['beginner'] })).toBeDefined()
  expect(levelError(steps, target, { questionId: 'target', selectedValues: ['expert'] })).toBeUndefined()
  expect(levelError(steps, target, { questionId: 'target', selectedValues: ['unknown'] })).toBeUndefined()
})

test('normalizes the prompt and counts Unicode characters for the backend limit', () => {
  expect(generationPrompt.parse('  Apprendre Go  ')).toBe('Apprendre Go')
  expect(generationPrompt.safeParse(' ').success).toBe(false)
  expect(generationPrompt.safeParse('🔧'.repeat(4000)).success).toBe(true)
  expect(generationPrompt.safeParse('🔧'.repeat(4001)).success).toBe(false)
})
