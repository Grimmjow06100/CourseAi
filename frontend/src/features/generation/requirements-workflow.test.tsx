import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import type { PropsWithChildren } from 'react'
import '@/shared/i18n'
import { i18n } from '@/shared/i18n'
import { ApiClientProvider } from '@/shared/api/context'
import {
  accepted,
  questionFixture,
  readyFixture,
  statusFixture,
  completeFixture,
  requirementsRequestId,
} from '@/test/requirements-fixture'
import { RequirementsPanel } from './requirements-panel'
import { GenerationWorkflowStatus } from './generation-workflow-status'
import { useGenerationStatus } from './api'
import { RequirementsQuestionnaire } from './requirements-questionnaire'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children }: PropsWithChildren) => <a href="/generate">{children}</a>,
}))
const server = setupServer()
let status = statusFixture()
let reads = 0
let submissions: unknown[] = []
let confirmations: unknown[] = []
const caches: QueryClient[] = []
const token = () => Promise.resolve('test-token')
function wrapper() {
  const cache = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  caches.push(cache)
  return function Wrapper({ children }: PropsWithChildren) {
    return (
      <QueryClientProvider client={cache}>
        <ApiClientProvider baseUrl="http://requirements.test" getToken={token}>
          {children}
        </ApiClientProvider>
      </QueryClientProvider>
    )
  }
}
function Workflow() {
  const query = useGenerationStatus(requirementsRequestId)
  return query.data ? (
    <>
      <GenerationWorkflowStatus status={query.data} />
      <RequirementsPanel status={query.data} />
    </>
  ) : (
    <p>Loading</p>
  )
}
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
beforeEach(async () => {
  await i18n.changeLanguage('fr')
  status = statusFixture()
  reads = 0
  submissions = []
  confirmations = []
  server.use(
    http.get('http://requirements.test/api/generations/:id/status', () => {
      reads++
      return HttpResponse.json(status)
    }),
    http.post('http://requirements.test/api/generations/:id/requirements/answers', async ({ request }) => {
      submissions.push(await request.json())
      status = readyFixture()
      return HttpResponse.json(accepted, { status: 202 })
    }),
    http.post('http://requirements.test/api/generations/:id/requirements/confirm', async ({ request }) => {
      confirmations.push(await request.json())
      status = completeFixture()
      return HttpResponse.json(accepted, { status: 202 })
    }),
  )
})
afterEach(() => {
  cleanup()
  caches.forEach((cache) => cache.clear())
  caches.length = 0
  server.resetHandlers()
})
afterAll(() => server.close())
it('validates required answers, sends option values and requires explicit version-only confirmation', async () => {
  render(<Workflow />, { wrapper: wrapper() })
  fireEvent.click(await screen.findByRole('button', { name: 'Envoyer mes réponses' }))
  expect(await screen.findByText('Répondez à cette question.')).toBeVisible()
  expect(submissions).toEqual([])
  fireEvent.click(screen.getByRole('radio', { name: 'Débutant' }))
  fireEvent.click(screen.getByRole('button', { name: 'Envoyer mes réponses' }))
  await screen.findByRole('heading', { name: 'Votre brief est prêt à confirmer' })
  expect(submissions).toEqual([
    {
      roundId: required(statusFixture().requirements.currentQuestionnaire).roundId,
      requirementsVersion: 4,
      answers: [{ questionId: 'current-level', selectedValues: ['beginner'] }],
    },
  ])
  expect(confirmations).toEqual([])
  fireEvent.click(screen.getByRole('button', { name: 'Confirmer le brief et lancer la formation' }))
  await screen.findByText('La génération est terminée.')
  expect(confirmations).toEqual([{ requirementsVersion: 6 }])
  expect(screen.queryByRole('progressbar')).not.toBeInTheDocument()
})
it('renders multi-choice options and enforces maxAnswers', async () => {
  required(status.requirements.currentQuestionnaire).questions = [
    questionFixture({ type: 'multi_choice', maxAnswers: 1 }),
  ]
  render(<Workflow />, { wrapper: wrapper() })
  fireEvent.click(await screen.findByRole('checkbox', { name: 'Débutant' }))
  expect(screen.getByRole('checkbox', { name: 'Intermédiaire' })).toBeDisabled()
  fireEvent.click(screen.getByRole('button', { name: 'Envoyer mes réponses' }))
  await waitFor(() => expect(submissions).toHaveLength(1))
  expect(submissions[0]).toMatchObject({ answers: [{ selectedValues: ['beginner'] }] })
})
it('renders text, number, duration and boolean and sends typed answers including false', async () => {
  required(status.requirements.currentQuestionnaire).questions = (
    ['free_text', 'number', 'duration', 'boolean'] as const
  ).map((type) =>
    questionFixture({
      id: type,
      type,
      question: type,
      maxAnswers: 0,
      options: [],
      maxLength: type === 'free_text' ? 40 : 0,
    }),
  )
  render(<Workflow />, { wrapper: wrapper() })
  fireEvent.change(await screen.findByRole('textbox', { name: /free_text/ }), { target: { value: 'Linux' } })
  fireEvent.change(screen.getByRole('spinbutton', { name: /number/ }), { target: { value: '0' } })
  fireEvent.change(screen.getByRole('spinbutton', { name: /duration/ }), { target: { value: '45' } })
  fireEvent.click(screen.getByRole('radio', { name: 'Non' }))
  fireEvent.click(screen.getByRole('button', { name: 'Envoyer mes réponses' }))
  await waitFor(() => expect(submissions).toHaveLength(1))
  expect(submissions[0]).toMatchObject({
    answers: [
      { questionId: 'free_text', text: 'Linux' },
      { questionId: 'number', number: 0 },
      { questionId: 'duration', durationMinutes: 45 },
      { questionId: 'boolean', boolean: false },
    ],
  })
})
it('hides dependent answers and never sends them after changing their parent', async () => {
  const questionnaire = required(status.requirements.currentQuestionnaire)
  questionnaire.questions = [
    questionFixture(),
    questionFixture({
      id: 'context',
      question: 'Votre contexte ?',
      type: 'free_text',
      options: [],
      maxAnswers: 0,
      dependsOn: { questionId: 'current-level', allowedValues: ['beginner'] },
    }),
  ]
  render(<Workflow />, { wrapper: wrapper() })
  const beginner = await screen.findByRole('radio', { name: 'Débutant' })
  expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
  fireEvent.click(beginner)
  fireEvent.change(screen.getByRole('textbox'), { target: { value: 'Hidden later' } })
  fireEvent.click(screen.getByRole('radio', { name: 'Intermédiaire' }))
  expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Envoyer mes réponses' }))
  await waitFor(() => expect(submissions).toHaveLength(1))
  expect(submissions[0]).toMatchObject({
    answers: [{ questionId: 'current-level', selectedValues: ['intermediate'] }],
  })
})
it('mounts a fresh questionnaire for the second round without reusing the first answers', async () => {
  server.use(
    http.post('http://requirements.test/api/generations/:id/requirements/answers', async ({ request }) => {
      submissions.push(await request.json())
      const next = statusFixture()
      next.requirements.version = 8
      next.requirements.currentQuestionnaire = {
        roundId: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
        version: 2,
        sequence: 2,
        questions: [questionFixture({ id: 'goal', question: 'Quel objectif ?' })],
      }
      status = next
      return HttpResponse.json(accepted, { status: 202 })
    }),
  )
  render(<Workflow />, { wrapper: wrapper() })
  fireEvent.click(await screen.findByRole('radio', { name: 'Débutant' }))
  fireEvent.click(screen.getByRole('button', { name: 'Envoyer mes réponses' }))
  await screen.findByText('Questionnaire 2')
  expect(screen.getByRole('radio', { name: 'Débutant' })).not.toBeChecked()
  fireEvent.click(screen.getByRole('radio', { name: 'Intermédiaire' }))
  fireEvent.click(screen.getByRole('button', { name: 'Envoyer mes réponses' }))
  await waitFor(() => expect(submissions).toHaveLength(2))
  expect(submissions[1]).toMatchObject({
    requirementsVersion: 8,
    roundId: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
    answers: [{ questionId: 'goal', selectedValues: ['intermediate'] }],
  })
  expect(confirmations).toEqual([])
})
it('refreshes obsolete versions on 409 without automatically confirming the new version', async () => {
  status = readyFixture()
  server.use(
    http.post('http://requirements.test/api/generations/:id/requirements/confirm', async ({ request }) => {
      confirmations.push(await request.json())
      if (confirmations.length === 1) {
        status = readyFixture()
        status.requirements.version = 8
        required(status.actionRequired).requirementsVersion = 8
        return HttpResponse.json(
          { code: 'requirements_version_conflict', message: 'Stale version' },
          { status: 409 },
        )
      }
      status = completeFixture()
      status.requirements.version = 9
      return HttpResponse.json(accepted, { status: 202 })
    }),
  )
  render(<Workflow />, { wrapper: wrapper() })
  fireEvent.click(await screen.findByRole('button', { name: /Confirmer le brief et lancer/ }))
  await screen.findByText(/Ce questionnaire ou ce brief a changé/)
  expect(confirmations).toEqual([{ requirementsVersion: 6 }])
  fireEvent.click(screen.getByRole('button', { name: /Confirmer le brief et lancer/ }))
  await waitFor(() => expect(confirmations).toEqual([{ requirementsVersion: 6 }, { requirementsVersion: 8 }]))
})
it('shows assumptions, conflicts, missing fields and the latest analysis warning', async () => {
  status.requirements.assumptions = [
    { field: 'language', value: 'French', reason: 'Demande en français', acceptedByUser: false },
  ]
  status.requirements.conflicts = [
    { fields: ['schedule.pace'], message: 'Rythme à ajuster', resolved: false },
  ]
  required(status.analysis).warningMessage = 'Versions à vérifier'
  render(<Workflow />, { wrapper: wrapper() })
  expect(await screen.findByText('Demande en français')).toBeVisible()
  expect(screen.getByText('Rythme à ajuster')).toBeVisible()
  expect(screen.getByText('Versions à vérifier')).toBeVisible()
  expect(screen.getByText('Informations encore nécessaires')).toBeVisible()
})
it.each(['out_of_scope', 'exhausted'] as const)(
  'shows functional %s outcomes without confirmation or questionnaire',
  async (state) => {
    status.requirements.status = state
    status.requirements.currentQuestionnaire = null
    status.pipelineStatus = state === 'out_of_scope' ? 'completed' : 'failed'
    status.actionRequired = null
    status.failureMessage = 'generation failed; retry the operation or contact support with the request id'
    if (state === 'exhausted') status.requirements.stopReason = 'max_questions_reached'
    render(<Workflow />, { wrapper: wrapper() })
    expect(await screen.findByRole('link', { name: 'Créer une nouvelle demande' })).toBeVisible()
    expect(screen.queryByText(status.failureMessage)).not.toBeInTheDocument()
    if (state === 'exhausted') {
      expect(screen.getByText(/Le nombre maximal de questions de clarification/)).toBeVisible()
    }
    expect(
      screen.queryByRole('button', { name: /Confirmer le brief|Envoyer mes réponses/ }),
    ).not.toBeInTheDocument()
  },
)
it('polls active analysis and stops when user input is needed', async () => {
  const collecting = statusFixture()
  collecting.pipelineStatus = 'running'
  collecting.actionRequired = null
  collecting.requirements.status = 'collecting'
  collecting.requirements.currentQuestionnaire = null
  status = collecting
  render(<Workflow />, { wrapper: wrapper() })
  await screen.findByText('Analyse de vos réponses en attente ou en cours.')
  status = statusFixture()
  await screen.findByRole('button', { name: 'Envoyer mes réponses' }, { timeout: 4000 })
  const stoppedAt = reads
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 2200))
  })
  expect(reads).toBe(stoppedAt)
}, 10000)
it('renders the questionnaire in English', async () => {
  await i18n.changeLanguage('en')
  render(
    <RequirementsQuestionnaire
      questionnaire={required(status.requirements.currentQuestionnaire)}
      version={4}
      pending={false}
      onSubmit={vi.fn()}
    />,
  )
  expect(screen.getByRole('heading', { name: 'A few questions' })).toBeVisible()
  expect(screen.getByRole('button', { name: 'Send my answers' })).toBeVisible()
})

function required<T>(value: T | null | undefined): T {
  if (value == null) throw new Error('Missing fixture value')
  return value
}
