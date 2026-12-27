import { render, screen } from '@testing-library/react'
import { ComponentWorkbench } from './component-workbench'

test('opens the generation chat with mock data when there is no verified session', () => {
  render(<ComponentWorkbench />)

  expect(screen.getByRole('main')).toBeVisible()
  expect(screen.getByRole('heading', { level: 1, name: 'Que veux-tu apprendre ?' })).toBeVisible()
  expect(screen.getByRole('button', { name: 'Données mock' })).toHaveAttribute('aria-pressed', 'true')
  expect(screen.getByRole('button', { name: 'API' })).toBeDisabled()
})
