import { fireEvent, render, screen, within } from '@testing-library/react'
import { i18n } from '@/shared/i18n'
import type { Exercise, LessonSolutions, Quiz } from '@/shared/api/types'
import { LessonActivities } from './lesson-activities'

beforeEach(async () => {
  await i18n.changeLanguage('fr')
})

it('does not reveal other activities when their solutions are already in the shared response', () => {
  const exercise = (id: string): Exercise => ({
    id,
    lessonId: 'lesson',
    type: 'command_line',
    difficulty: 'beginner',
    title: id,
    objective: 'Learn',
    instructionsMarkdown: 'Do the task',
    contentMarkdown: '',
    payload: { tasks: [], resources: [], starterCode: null, expectedOutput: null, hints: [] },
    createdAt: '2026-09-06',
    updatedAt: '2026-09-06',
  })
  const reveal = vi.fn()
  render(
    <LessonActivities
      exercises={[exercise('first'), exercise('second')]}
      quizzes={[]}
      solutions={{
        lessonId: 'lesson',
        quizzes: [],
        exercises: [
          { exerciseId: 'first', correctionMarkdown: 'First secret' },
          { exerciseId: 'second', correctionMarkdown: 'Second secret' },
        ],
      }}
      onReveal={reveal}
    />,
  )
  expect(screen.queryByText('First secret')).not.toBeInTheDocument()
  const firstButton = screen.getAllByRole('button')[0]
  if (!firstButton) throw new Error('Missing reveal button')
  fireEvent.click(firstButton)
  expect(screen.getByText('First secret')).toBeVisible()
  expect(screen.queryByText('Second secret')).not.toBeInTheDocument()
  expect(reveal).toHaveBeenCalledOnce()
  expect(screen.getAllByText('Do the task')).toHaveLength(1)
  fireEvent.click(screen.getByRole('button', { name: 'Revenir à l’exercice' }))
  expect(screen.queryByText('First secret')).not.toBeInTheDocument()
  expect(screen.getAllByText('Do the task')).toHaveLength(2)
})

const quiz: Quiz = {
  id: 'quiz',
  lessonId: 'lesson',
  title: 'Test Linux',
  objective: 'Vérifier ses acquis',
  type: 'mixed',
  difficulty: 'beginner',
  createdAt: '',
  updatedAt: '',
  questions: [
    {
      order: 1,
      type: 'single_choice',
      question: 'Afficher le dossier ?',
      options: [
        { order: 1, text: 'pwd' },
        { order: 2, text: 'rm' },
      ],
    },
    {
      order: 2,
      type: 'multiple_choice',
      question: 'Commandes de lecture ?',
      options: [
        { order: 1, text: 'cat' },
        { order: 2, text: 'less' },
        { order: 3, text: 'rm' },
      ],
    },
    { order: 3, type: 'short_answer', question: 'Définir un shell', options: [] },
  ],
}
const solutions: LessonSolutions = {
  lessonId: 'lesson',
  exercises: [],
  quizzes: [
    {
      quizId: 'quiz',
      questions: [
        { order: 1, answer: { answer: 'pwd', answers: [] }, correction: 'Affiche le répertoire courant.' },
        {
          order: 2,
          answer: { answer: null, answers: ['cat', 'less'] },
          correction: 'Ces commandes lisent un fichier.',
        },
        {
          order: 3,
          answer: { answer: 'Un interpréteur de commandes', answers: [] },
          correction: 'Il exécute vos commandes.',
        },
      ],
    },
  ],
}

it('checks selected answers per question and shows an open answer for self-assessment', () => {
  const reveal = vi.fn()
  render(<LessonActivities exercises={[]} quizzes={[quiz]} solutions={solutions} onReveal={reveal} />)
  fireEvent.click(screen.getByRole('radio', { name: 'pwd' }))
  fireEvent.click(screen.getByRole('checkbox', { name: 'cat' }))
  fireEvent.change(screen.getByRole('textbox'), { target: { value: 'Mon explication' } })
  expect(screen.queryByText('Un interpréteur de commandes')).not.toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: /corriger mes réponses/i }))
  const single = screen.getByRole('group', { name: '1. Afficher le dossier ?' })
  const multiple = screen.getByRole('group', { name: '2. Commandes de lecture ?' })
  const open = screen.getByRole('group', { name: '3. Définir un shell' })
  expect(within(single).getByText('Bonne réponse')).toBeVisible()
  expect(within(multiple).getByText('Réponse incorrecte')).toBeVisible()
  expect(within(open).getByText('Un interpréteur de commandes')).toBeVisible()
  expect(within(open).queryByText('Réponse incorrecte')).not.toBeInTheDocument()
  expect(screen.getByRole('textbox')).toHaveValue('Mon explication')
  expect(reveal).toHaveBeenCalledOnce()
  fireEvent.click(screen.getByRole('button', { name: 'Réessayer le quiz' }))
  expect(screen.queryByText('Bonne réponse')).not.toBeInTheDocument()
  expect(screen.getByRole('textbox')).toHaveValue('')
  expect(screen.getByRole('radio', { name: 'pwd' })).not.toBeChecked()
})

it('keeps correction hidden while loading and marks unanswered choices after checking', () => {
  const props = { exercises: [], quizzes: [quiz], onReveal: vi.fn() }
  const { rerender } = render(<LessonActivities {...props} solutions={undefined} />)
  fireEvent.click(screen.getByRole('button', { name: /corriger mes réponses/i }))
  rerender(<LessonActivities {...props} loading solutions={undefined} />)
  expect(screen.getByRole('button')).toBeDisabled()
  expect(screen.queryByText('Un interpréteur de commandes')).not.toBeInTheDocument()
  rerender(<LessonActivities {...props} solutions={solutions} />)
  expect(screen.getAllByText('Question sans réponse')).toHaveLength(2)
})
