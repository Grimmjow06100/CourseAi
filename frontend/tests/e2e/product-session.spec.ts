import { expect, test } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'
import { mockCatalog } from './support/catalog'
import { app, mockSession } from './support/session'

test('signs in from the product, shows the navigation and signs out', async ({ page }) => {
  await mockCatalog(page)
  await mockSession(page)
  await page.goto(`${app}/`)
  await expect(page).toHaveTitle('Connexion · Course AI')
  await page.getByRole('button', { name: 'Se connecter' }).click()

  await expect(page.getByRole('heading', { level: 1, name: 'Mes formations' })).toBeVisible()
  await expect(page).toHaveURL(`${app}/`)
  await expect(page).toHaveTitle('Mes formations · Course AI')

  const menu = page.getByRole('button', { name: 'Ouvrir : Navigation principale' })
  if (await menu.isVisible()) await menu.click()
  const navigation = page.getByRole('navigation', { name: 'Navigation principale' })
  await expect(navigation.getByRole('link', { name: 'Mes formations' })).toHaveAttribute(
    'aria-current',
    'page',
  )
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])

  await page.getByRole('button', { name: 'Se déconnecter' }).click()
  await expect(page).toHaveURL(`${app}/logout`)
  await page.getByRole('button', { name: 'Se connecter' }).click()
  await expect(page).toHaveURL(`${app}/`)
})

test('comes back to the requested address after signing in', async ({ page }) => {
  await mockCatalog(page)
  await mockSession(page)
  await page.goto(`${app}/?q=docker`)
  await page.getByRole('button', { name: 'Se connecter' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Mes formations' })).toBeVisible()
  await expect(page).toHaveURL(`${app}/?q=docker`)
})
