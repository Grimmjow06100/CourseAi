import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { BriefReview } from './generation-brief'
import type { Requirements } from './generation-transport'
import { createMockGenerationTransport } from './generation-mock'

async function readyRequirements(): Promise<Requirements> {
  const transport = createMockGenerationTransport('course')
  const { signal } = new AbortController()
  const id = await transport.start('Apprendre Docker sans question', 'key', signal)
  return vi.waitFor(async () => {
    const { requirements } = await transport.status(id, signal)
    expect(requirements.status).toBe('ready_for_confirmation')
    return requirements
  })
}

test('sends only the corrected closed fields and refuses an inconsistent brief', async () => {
  const user = userEvent.setup()
  const confirm = vi.fn()
  render(
    <BriefReview requirements={await readyRequirements()} warning={null} busy={false} confirm={confirm} />,
  )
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
