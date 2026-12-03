import { render, screen } from '@testing-library/react'
import { ComponentWorkbench } from './component-workbench'

test('renders the empty component workbench', () => {
  render(<ComponentWorkbench />)

  expect(screen.getByRole('main')).toBeVisible()
  expect(screen.getByRole('heading', { level: 1, name: 'Atelier de composants' })).toBeVisible()
})
