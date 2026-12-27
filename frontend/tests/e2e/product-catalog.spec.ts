import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'
import { courseSummary, mockCatalog, requestSummary } from './support/catalog'
import { app, mockSession } from './support/session'

async function signIn(page: Page, path = '/') {
  await mockSession(page)
  await page.goto(`${app}${path}`)
  await page.getByRole('button', { name: 'Se connecter' }).click()
}

async function expectAccessible(page: Page) {
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
}

test('welcomes a learner who has no course yet', async ({ page }) => {
  await mockCatalog(page)
  await signIn(page)
  await expect(page.getByRole('heading', { name: 'Crée ta première formation' })).toBeVisible()
  await expectAccessible(page)
  await page.getByRole('main').getByRole('link', { name: 'Nouvelle formation' }).click()
  await expect(page).toHaveURL(`${app}/generate`)
})

test('separates what is being prepared from the courses to read', async ({ page }) => {
  const writing = courseSummary(1, 'API REST en Go', { status: 'content_generating' })
  await mockCatalog(
    page,
    [
      writing,
      courseSummary(2, 'Docker en local', { progressPercent: 100 }),
      courseSummary(3, 'Git en équipe'),
    ],
    [
      requestSummary(9, 'Je veux déployer avec Terraform.', {
        title: 'Terraform pour AWS',
        pipelineStatus: 'awaiting_clarification',
        requirementsStatus: 'awaiting_answer',
      }),
      requestSummary(1, 'Je veux créer une API.', {
        title: writing.title,
        courseId: writing.id,
        requirementsStatus: 'completed',
      }),
      requestSummary(8, 'Une vieille demande.', {
        pipelineStatus: 'failed',
        requirementsStatus: 'cancelled',
      }),
    ],
  )
  await signIn(page)

  await expect(page.getByText('Attend tes réponses')).toBeVisible()
  await expect(page.getByText('Leçons en cours d’écriture')).toBeVisible()
  await expect(page.getByText('Une vieille demande.')).toHaveCount(0)
  await expect(page.getByRole('heading', { name: 'Formations (2)' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'API REST en Go' })).toHaveCount(1)
  await expect(page.getByText('Terminée')).toBeVisible()
  await expect(page.getByText('Pas commencée')).toBeVisible()
  await expectAccessible(page)
  await expect(page.getByRole('link', { name: 'Répondre : Terraform pour AWS' })).toHaveAttribute(
    'href',
    /^\/generations\/e1000000/,
  )
})

test('keeps the search, the filter and the page in the address', async ({ page }) => {
  const courses = Array.from({ length: 12 }, (_, index) => courseSummary(index + 1, `Cours ${index + 1}`))
  courses.push(courseSummary(20, 'PostgreSQL', { status: 'partial' }))
  await mockCatalog(page, courses)
  await signIn(page)

  await page.getByRole('link', { name: 'Suivantes' }).click()
  await expect(page).toHaveURL(`${app}/?page=2`)
  await expect(page.getByRole('link', { name: 'PostgreSQL' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Suivantes' })).toBeDisabled()

  const search = page.getByRole('searchbox', { name: 'Rechercher une formation' })
  await search.fill('postgre')
  await expect(page).toHaveURL(`${app}/?search=postgre`)
  await expect(page.getByRole('heading', { name: 'Résultats (1)' })).toBeVisible()
  await expect(search).toBeFocused()
  await page.getByRole('combobox', { name: 'Filtrer par état' }).selectOption('completed')
  await expect(page.getByText('Aucune formation ne correspond à ta recherche.')).toBeVisible()
  await expectAccessible(page)

  await page.getByRole('button', { name: 'Voir toutes les formations' }).click()
  await expect(page).toHaveURL(`${app}/`)
  await expect(search).toHaveValue('')
  await expect(page.getByRole('heading', { name: 'Formations (13)' })).toBeVisible()
})

test('deletes a course after a confirmation, and says when the API refuses', async ({ page }) => {
  const server = await mockCatalog(page, [courseSummary(1, 'Docker en local'), courseSummary(2, 'Git')])
  await signIn(page)
  const remove = page.getByRole('button', { name: 'Supprimer Docker en local' })
  const dialog = page.getByRole('alertdialog')

  await remove.click()
  await expect(dialog).toContainText('ta progression seront supprimés')
  await expectAccessible(page)
  await dialog.getByRole('button', { name: 'Garder' }).click()
  await expect(remove).toBeFocused()

  server.deleteStatus = 503
  await remove.click()
  await dialog.getByRole('button', { name: 'Supprimer la formation' }).click()
  await expect(dialog.getByRole('alert')).toContainText('temporairement indisponible')

  server.deleteStatus = 204
  await dialog.getByRole('button', { name: 'Supprimer la formation' }).click()
  await expect(dialog).toHaveCount(0)
  await expect(remove).toHaveCount(0)
  await expect(page.getByRole('link', { name: 'Git' })).toBeVisible()
  await expect(page.getByRole('heading', { level: 1, name: 'Mes formations' })).toBeFocused()
})
