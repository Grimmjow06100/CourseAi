import { expect, test } from '@playwright/test'
import { app, mockSession } from './support/session'

test('signs in with PKCE and waits for the API before opening the workbench', async ({ page }) => {
  const session = await mockSession(page, 503)

  await page.goto(`${app}/playground`)
  await page.getByRole('button', { name: 'Se connecter' }).click()
  await expect(page.getByRole('alert')).toHaveText('L’API est temporairement indisponible.')
  await expect(page.getByRole('heading', { name: 'Que veux-tu apprendre ?' })).toHaveCount(0)
  session.apiStatus = 204
  await page.getByRole('button', { name: 'Réessayer' }).click()
  await expect(page).toHaveURL(`${app}/playground`)
  await expect(page.getByRole('heading', { name: 'Que veux-tu apprendre ?' })).toBeVisible()
  expect(session.authorization).toBe('Bearer fixture-access-token')
  await expect(page.getByRole('button', { name: 'API', exact: true })).toHaveAttribute('aria-pressed', 'true')

  await page.getByRole('button', { name: 'Données mock' }).click()
  await expect(page.getByRole('button', { name: 'Données mock' })).toHaveAttribute('aria-pressed', 'true')

  await page.getByRole('button', { name: 'Se déconnecter' }).click()
  await expect(page).toHaveURL(`${app}/logout`)
  await expect(page.getByRole('button', { name: 'Se connecter' })).toBeVisible()
})

test('opens mock mode without authentication even when Cognito is configured in development', async ({
  page,
}) => {
  await page.goto(`${app}/playground?source=mock`)
  await expect(page.getByRole('heading', { name: 'Que veux-tu apprendre ?' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Données mock' })).toHaveAttribute('aria-pressed', 'true')
  const theme = page.getByRole('combobox', { name: 'Thème de l’application' })
  await theme.selectOption('dark')
  await page.getByRole('link', { name: 'API · Se connecter' }).click()
  const mockLink = page.getByRole('link', { name: 'Ouvrir le playground en mode mock' })
  await expect(mockLink).toHaveAttribute('href', '/playground?source=mock')
  await expect(theme).toHaveValue('dark')
  await expect(page.locator('html')).toHaveCSS('color-scheme', 'dark')
})
