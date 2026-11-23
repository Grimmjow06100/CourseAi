import { questionFixture } from '@/test/requirements-fixture'
import { applicableQuestions, questionnaireSchema, serializeAnswers } from './questionnaire-schema'

const blank = { value: '', selectedValues: [] }
it('serializes all six question types without labels or irrelevant fields', () => {
  const questions = [
    questionFixture(),
    questionFixture({ id: 'multi', type: 'multi_choice', maxAnswers: 2 }),
    ...(['free_text', 'duration', 'number', 'boolean'] as const).map((type) =>
      questionFixture({
        id: type,
        type,
        options: [],
        maxAnswers: 0,
        maxLength: type === 'free_text' ? 20 : 0,
      }),
    ),
  ]
  expect(
    serializeAnswers(questions, {
      answers: [
        { value: '', selectedValues: ['beginner'] },
        { value: '', selectedValues: ['intermediate', 'beginner'] },
        { ...blank, value: '  Linux  ' },
        { ...blank, value: '45' },
        { ...blank, value: '0' },
        { ...blank, value: 'false' },
      ],
    }),
  ).toEqual([
    { questionId: 'current-level', selectedValues: ['beginner'] },
    { questionId: 'multi', selectedValues: ['intermediate', 'beginner'] },
    { questionId: 'free_text', text: 'Linux' },
    { questionId: 'duration', durationMinutes: 45 },
    { questionId: 'number', number: 0 },
    { questionId: 'boolean', boolean: false },
  ])
})
it('omits hidden answers and propagates dependency changes to descendants', () => {
  const questions = [
    questionFixture({ id: 'parent' }),
    questionFixture({ id: 'child', dependsOn: { questionId: 'parent', allowedValues: ['beginner'] } }),
    questionFixture({ id: 'grandchild', dependsOn: { questionId: 'child', allowedValues: ['beginner'] } }),
  ]
  const answers = [
    { ...blank, selectedValues: ['intermediate'] },
    { ...blank, selectedValues: ['beginner'] },
    { ...blank, selectedValues: ['beginner'] },
  ]
  expect(applicableQuestions(questions, answers)).toEqual([true, false, false])
  expect(serializeAnswers(questions, { answers })).toEqual([
    { questionId: 'parent', selectedValues: ['intermediate'] },
  ])
})
it('supports dependencies on boolean false and rejects unknown or cyclic dependencies', () => {
  const parent = questionFixture({ id: 'parent', type: 'boolean', options: [], maxAnswers: 0 })
  const child = questionFixture({ dependsOn: { questionId: 'parent', allowedValues: ['false'] } })
  expect(applicableQuestions([parent, child], [{ ...blank, value: 'false' }, blank])).toEqual([true, true])
  expect(
    applicableQuestions(
      [{ ...parent, dependsOn: { questionId: child.id, allowedValues: ['beginner'] } }, child],
      [blank, blank],
    ),
  ).toEqual([false, false])
})
it.each([
  ['required', questionFixture(), blank],
  ['choice', questionFixture(), { ...blank, selectedValues: ['Débutant'] }],
  [
    'choice',
    questionFixture({ type: 'multi_choice' }),
    { ...blank, selectedValues: ['beginner', 'intermediate'] },
  ],
  ['length', questionFixture({ type: 'free_text', maxLength: 3 }), { ...blank, value: 'long' }],
  ['number', questionFixture({ type: 'number' }), { ...blank, value: '2.5' }],
  ['number', questionFixture({ type: 'number' }), { ...blank, value: '9007199254740992' }],
  ['duration', questionFixture({ type: 'duration' }), { ...blank, value: '0' }],
  ['boolean', questionFixture({ type: 'boolean' }), { ...blank, value: 'yes' }],
] as const)('validates %s', (code, question, answer) => {
  const result = questionnaireSchema([question]).safeParse({ answers: [answer] })
  expect(result.success).toBe(false)
  if (!result.success) expect(result.error.issues.some((issue) => issue.message === code)).toBe(true)
})
it('omits optional blanks and accepts a Unicode answer within the server character limit', () => {
  const questions = [
    questionFixture({ id: 'text', type: 'free_text', maxLength: 1 }),
    questionFixture({ required: false }),
  ]
  expect(serializeAnswers(questions, { answers: [{ ...blank, value: '😀' }, blank] })).toEqual([
    { questionId: 'text', text: '😀' },
  ])
})
