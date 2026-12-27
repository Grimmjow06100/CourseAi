import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'
import { lessonIds, mockCourse } from './support/course'
import { mockGeneration, prompt, requestId } from './support/generation'
import { app, mockSession } from './support/session'

async function signIn(page: Page, path: string) {
  await mockSession(page)
  await page.goto(`${app}${path}`)
  await page.getByRole('button', { name: 'Se connecter' }).click()
}

async function expectAccessible(page: Page) {
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
}

test('creates a course from the prompt to its lessons, through a lost answer and a failed lesson', async ({
  page,
}) => {
  const server = await mockGeneration(page)
  await mockCourse(page)
  await signIn(page, '/generate')
  await expect(page.getByRole('heading', { level: 1, name: 'Que veux-tu apprendre ?' })).toBeVisible()
  await expectAccessible(page)

  const input = page.getByRole('textbox', { name: 'Ta demande de formation' })
  await input.fill(prompt)
  await input.press('Enter')
  await expect(page.getByRole('alert')).toContainText('L’API est temporairement indisponible.')
  await expect(input).toHaveValue(prompt)
  await page.getByRole('button', { name: 'Envoyer ma demande' }).click()
  await expect(page).toHaveURL(`${app}/generations/${requestId}`)
  expect(server.startKeys).toHaveLength(2)
  expect(server.startKeys[0]).toBeTruthy()
  expect(server.startKeys[1]).toBe(server.startKeys[0])

  await expect(page.getByText('J’analyse ta demande')).toBeVisible()
  await expect(page.getByText(prompt)).toBeVisible()
  await page.getByRole('radio', { name: 'Non', exact: true }).click()
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Continuer', exact: true }).click()
  await page.getByRole('button', { name: 'Envoyer mes réponses' }).click()

  await expect(page.getByRole('region', { name: 'Brief de formation' })).toBeVisible()
  await page.getByRole('combobox', { name: 'Niveau visé' }).selectOption('advanced')
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Valider et lancer la génération' }).click()

  await expect(page.getByText('1 leçon prête sur 2')).toBeVisible()
  await expect(page.getByRole('alert')).toContainText('Une leçon n’a pas pu être écrite')
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Relancer la leçon' }).click()
  await expect(page.getByRole('alert')).toHaveCount(0)
  expect(server.retryKeys).toEqual([expect.stringMatching(/.+/)])

  await expect(page.getByText('Ta formation est prête.')).toBeVisible()
  await expect(page.getByText('2 leçons prêtes sur 2')).toBeVisible()
  await page.getByRole('link', { name: 'Lire : Mettre à jour sans coupure' }).click()
  await expect(page).toHaveURL(new RegExp(`/lessons/${lessonIds.rollout}$`))
})

test('finds a request again at its address and cancels it after a confirmation', async ({ page }) => {
  await mockGeneration(page, 'questions')
  await signIn(page, `/generations/${requestId}`)
  await expect(page.getByText('Pratiques-tu déjà dans un terminal ?')).toBeVisible()

  await page.getByRole('button', { name: 'Annuler la demande' }).click()
  const dialog = page.getByRole('alertdialog')
  await dialog.getByRole('button', { name: 'Continuer la demande' }).click()
  await expect(dialog).toHaveCount(0)
  await page.getByRole('button', { name: 'Annuler la demande' }).click()
  await dialog.getByRole('button', { name: 'Annuler la demande' }).click()

  await expect(page.getByText('La demande est annulée.')).toBeVisible()
  await page.getByRole('main').getByRole('link', { name: 'Nouvelle formation' }).click()
  await expect(page).toHaveURL(`${app}/generate`)
})

test('keeps the text when too many requests are already under way', async ({ page }) => {
  await page.route(`${app}/api/generations`, (route) =>
    route.fulfill({ status: 429, json: { code: 'active_generation_limit_exceeded', message: 'limit' } }),
  )
  await signIn(page, '/generate')
  const input = page.getByRole('textbox', { name: 'Ta demande de formation' })
  await input.fill(prompt)
  await input.press('Enter')

  await expect(page.getByRole('alert')).toContainText('Ton texte est conservé.')
  await expect(input).toHaveValue(prompt)
  await expect(page.getByRole('link', { name: 'Voir mes demandes' })).toHaveAttribute('href', '/')
})

test('says that an unknown request does not exist', async ({ page }) => {
  await page.route(`${app}/api/generations/${requestId}/status`, (route) =>
    route.fulfill({ status: 404, json: { code: 'not_found', message: 'not found' } }),
  )
  await signIn(page, `/generations/${requestId}`)
  await expect(page.getByRole('heading', { level: 1, name: 'Page introuvable' })).toBeVisible()
})
