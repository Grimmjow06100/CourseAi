import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { Brief, Requirements } from '../model/generation'
import { BriefReview } from './brief-review'

const draftBrief: Brief = {
  version: 1,
  confirmedAt: null,
  title: 'Docker en pratique',
  subject: 'Docker',
  synopsis: '',
  language: 'fr',
  currentLevel: 'beginner',
  targetLevel: 'intermediate',
  goals: ['Conteneuriser une application'],
  learner: { audience: null, role: null, context: null, priorExperience: [], setup: null },
  prerequisites: [],
  scope: {
    includedTopics: [],
    excludedTopics: [],
    requiredTechnologies: [{ name: 'Docker', version: null, usage: null }],
    forbiddenTechnologies: [],
    depth: 'practical',
  },
  assessment: { successCriteria: [], certification: null },
  resolution: {
    confirmedByUser: false,
    needsDiagnostic: false,
    assumptions: [],
    conflicts: [],
    evidence: [],
  },
}

const requirements: Requirements = {
  version: 2,
  status: 'ready_for_confirmation',
  draftBrief,
  questionnaire: null,
  assumptions: [
    { field: 'targetLevel', value: 'Tu vises le niveau suivant', reason: '', acceptedByUser: false },
  ],
  conflicts: [],
}

test('sends only the corrected closed fields and refuses an inconsistent brief', async () => {
  const user = userEvent.setup()
  const confirm = vi.fn()
  render(<BriefReview requirements={requirements} warning={null} busy={false} confirm={confirm} />)
  const submit = screen.getByRole('button', { name: 'Valider et lancer la génération' })

  await user.click(submit)
  expect(confirm).toHaveBeenLastCalledWith([])
  expect(screen.getByText(/Tu vises le niveau suivant/)).toBeVisible()

  await user.selectOptions(screen.getByRole('combobox', { name: 'Niveau actuel' }), 'advanced')
  expect(submit).toBeDisabled()
  await user.selectOptions(screen.getByRole('combobox', { name: 'Niveau visé' }), 'expert')
  expect(submit).toBeEnabled()
  expect(screen.queryByText(/Tu vises le niveau suivant/)).not.toBeInTheDocument()

  const forbidden = screen.getByRole('group', { name: 'Technologies exclues' })
  await user.type(within(forbidden).getByRole('textbox'), 'docker{Enter}')
  expect(within(forbidden).getByRole('alert')).toHaveTextContent('déjà exigée')
  await user.clear(within(forbidden).getByRole('textbox'))
  await user.type(within(forbidden).getByRole('textbox'), 'Podman{Enter}')

  await user.click(submit)
  expect(confirm).toHaveBeenLastCalledWith([
    { fieldPath: 'currentLevel', value: 'advanced' },
    { fieldPath: 'targetLevel', value: 'expert' },
    { fieldPath: 'scope.forbiddenTechnologies', value: ['Podman'] },
  ])
})
