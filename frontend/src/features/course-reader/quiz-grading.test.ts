import { gradeQuizAnswer } from './quiz-grading'

it.each([
  [[], ['Linux'], 'unanswered'],
  [['  '], ['Linux'], 'unanswered'],
  [[' linux '], ['Linux'], 'correct'],
  [['Windows'], ['Linux'], 'incorrect'],
  [['ls', 'pwd'], ['pwd', 'ls'], 'correct'],
  [['pwd'], ['pwd', 'ls'], 'incorrect'],
  [['pwd', 'ls', 'rm'], ['pwd', 'ls'], 'incorrect'],
])('grades %j against %j as %s', (selected, expected, result) => {
  expect(gradeQuizAnswer(selected, expected)).toBe(result)
})
