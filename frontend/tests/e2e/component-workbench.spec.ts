import { expect, test } from '@playwright/test'

test('opens the component workbench without a session', async ({ page }) => {
  await page.goto('/')

  const workbench = page.getByRole('main')
  await expect(workbench.getByRole('heading', { level: 1, name: 'Atelier de composants' })).toBeVisible()
})
