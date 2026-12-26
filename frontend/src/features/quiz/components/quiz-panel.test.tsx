import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { ApiRequestError } from '@/shared/api/api-client'
import type { Quiz, QuizAttempt } from '../model/quiz'
import { QuizPanel } from './quiz-panel'

type QuizTransport = Parameters<typeof QuizPanel>[0]['transport']

const quiz: Quiz = {
  id: 'quiz',
  courseId: 'course',
  moduleId: 'module',
  lessonId: null,
  scope: 'module',
  title: 'Quiz du module',
  objective: 'Vérifier les acquis.',
  passingScorePercent: 80,
  passed: false,
  questions: [
    {
      order: 1,
      type: 'single_choice',
      question: 'Une seule ?',
      options: [
        { id: 'a', text: 'Oui' },
        { id: 'b', text: 'Non' },
      ],
    },
    {
      order: 2,
      type: 'multiple_choice',
      question: 'Plusieurs ?',
      options: [
        { id: 'a', text: 'Lire' },
        { id: 'b', text: 'Écrire' },
        { id: 'c', text: 'Exécuter' },
      ],
    },
  ],
}

const attempt: QuizAttempt = {
  id: 'attempt',
  quizId: 'quiz',
  scorePercent: 50,
  passingScorePercent: 80,
  passed: false,
  correctCount: 1,
  createdAt: '2026-12-26T09:00:00Z',
  questions: [
    {
      order: 1,
      correct: true,
      selectedOptionIds: ['a'],
      correctOptionIds: ['a'],
      explanation: 'Une seule suffit.',
      lessonToReview: { id: 'lesson-1', title: 'Première leçon' },
    },
    {
      order: 2,
      correct: false,
      selectedOptionIds: ['a'],
      correctOptionIds: ['a', 'c'],
      explanation: 'Il en manquait une.',
      lessonToReview: { id: 'lesson-2', title: 'Deuxième leçon' },
    },
  ],
}

function show(transport: QuizTransport) {
  const onAttempt = vi.fn()
  const openLesson = vi.fn()
  render(
    <QueryClientProvider client={new QueryClient()}>
      <QuizPanel quizId="quiz" transport={transport} onAttempt={onAttempt} openLesson={openLesson} />
    </QueryClientProvider>,
  )
  return { onAttempt, openLesson, user: userEvent.setup() }
}

test('submits one answer per question, then shows the correction and the lesson to review', async () => {
  const transport = {
    quiz: vi.fn(() => Promise.resolve(quiz)),
    attempt: vi.fn(() => Promise.resolve(attempt)),
  }
  const { onAttempt, openLesson, user } = show(transport)

  const submit = await screen.findByRole('button', { name: 'Valider mes réponses' })
  await user.click(screen.getByRole('radio', { name: 'Non' }))
  await user.click(screen.getByRole('radio', { name: 'Oui' }))
  expect(submit).toBeDisabled()
  await user.click(screen.getByRole('checkbox', { name: 'Lire' }))
  await user.click(screen.getByRole('checkbox', { name: 'Écrire' }))
  await user.click(screen.getByRole('checkbox', { name: 'Écrire' }))
  await user.click(submit)

  const results = await screen.findByRole('region', { name: 'Résultat du quiz' })
  expect(transport.attempt).toHaveBeenCalledWith(
    'quiz',
    [
      { questionOrder: 1, selectedOptionIds: ['a'] },
      { questionOrder: 2, selectedOptionIds: ['a'] },
    ],
    expect.any(AbortSignal),
  )
  expect(onAttempt).toHaveBeenCalledTimes(1)
  expect(within(results).getByRole('heading', { name: /Pas encore réussi : 50 %/ })).toHaveFocus()
  expect(within(results).getByText('Il en manquait une.')).toBeVisible()
  expect(within(results).getByText('Exécuter').parentElement).toHaveTextContent('Bonne réponse')
  await user.click(within(results).getByRole('button', { name: /Deuxième leçon/ }))
  expect(openLesson).toHaveBeenCalledWith('lesson-2')

  // The quiz is only read again for a new attempt.
  expect(transport.quiz).toHaveBeenCalledTimes(1)
  await user.click(within(results).getByRole('button', { name: 'Refaire le quiz' }))
  expect(await screen.findByRole('button', { name: 'Valider mes réponses' })).toBeDisabled()
  expect(transport.quiz).toHaveBeenCalledTimes(2)
})

test('explains that a quiz is locked', async () => {
  const locked = show({
    quiz: () => Promise.reject(new ApiRequestError('conflit', 409)),
    attempt: () => Promise.resolve(attempt),
  })
  expect(await screen.findByText(/encore verrouillé/)).toBeVisible()
  expect(locked.onAttempt).not.toHaveBeenCalled()
})

test('keeps the answers when the submission fails', async () => {
  const { onAttempt, user } = show({
    quiz: () => Promise.resolve(quiz),
    attempt: () => Promise.reject(new ApiRequestError('Service indisponible.', 503)),
  })
  await user.click(await screen.findByRole('radio', { name: 'Oui' }))
  await user.click(screen.getByRole('checkbox', { name: 'Lire' }))
  await user.click(screen.getByRole('button', { name: 'Valider mes réponses' }))

  expect(await screen.findByText('Service indisponible.')).toBeVisible()
  expect(screen.getByRole('radio', { name: 'Oui' })).toBeChecked()
  expect(onAttempt).not.toHaveBeenCalled()
})
