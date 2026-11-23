// Backend answers match option text, ignoring case and surrounding whitespace.
export function gradeQuizAnswer(selected: string[], expected: string[]) {
  const normalize = (answer: string) => answer.trim().toLowerCase()
  const actual = new Set(selected.map(normalize).filter(Boolean))
  const correct = new Set(expected.map(normalize).filter(Boolean))
  if (actual.size === 0) return 'unanswered'
  return actual.size === correct.size && [...actual].every((answer) => correct.has(answer))
    ? 'correct'
    : 'incorrect'
}
