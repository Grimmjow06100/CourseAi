import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'
import { expectAccessible } from './support/accessibility'
import { courseFixture, courseId, lessonIds, mockCourse, quizIds } from './support/course'
import { app, mockSession } from './support/session'

const outlineName = 'Sommaire de la formation'

async function openOutline(page: Page) {
  const toggle = page.getByRole('button', { name: `Ouvrir : ${outlineName}` })
  if (await toggle.isVisible()) await toggle.click()
  return page.getByRole('navigation', { name: outlineName })
}

async function signIn(page: Page, path: string) {
  await mockSession(page)
  await page.goto(`${app}${path}`)
  await page.getByRole('button', { name: 'Se connecter' }).click()
}

test('reads a course from its page to a passed quiz', async ({ page }) => {
  await mockCourse(page)
  await signIn(page, `/courses/${courseId}`)

  await expect(
    page.getByRole('heading', { level: 1, name: 'Kubernetes pour le développeur backend' }),
  ).toBeVisible()
  await expect(page).toHaveTitle('Kubernetes pour le développeur backend · Course AI')
  await expect(page.getByText('Débutant vers intermédiaire')).toBeVisible()
  await expectAccessible(page)

  await page.getByRole('link', { name: 'Commencer' }).click()
  await expect(page).toHaveURL(`${app}/courses/${courseId}/lessons/${lessonIds.probes}`)
  await expect(page.getByRole('heading', { level: 1, name: 'Configurer les sondes de santé' })).toBeVisible()
  await expect(page.getByRole('main')).toBeFocused()
  await expectAccessible(page)

  await page.getByRole('link', { name: 'Passer le quiz de la leçon' }).click()
  await page.getByRole('radio', { name: 'liveness' }).click()
  await page.getByRole('button', { name: 'Valider mes réponses' }).click()
  await expect(page.getByRole('heading', { name: 'Pas encore réussi : 0 %' })).toBeFocused()

  await page.getByRole('button', { name: 'Refaire le quiz' }).click()
  await page.getByRole('radio', { name: 'readiness' }).click()
  await page.getByRole('button', { name: 'Valider mes réponses' }).click()
  await expect(page.getByRole('heading', { name: 'Quiz réussi : 100 %' })).toBeVisible()
  await page.getByRole('link', { name: 'Continuer : Mettre à jour sans coupure' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Mettre à jour sans coupure' })).toBeVisible()

  const outline = await openOutline(page)
  await expect(outline.getByText('25 % terminé')).toBeVisible()
  await expect(outline.getByRole('link', { name: 'Mettre à jour sans coupure' })).toHaveAttribute(
    'aria-current',
    'page',
  )
  await expect(outline.getByRole('button', { name: /^Quiz du module/ })).toBeDisabled()
  await expectAccessible(page)
  await outline.getByRole('link', { name: /Configurer les sondes/ }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Configurer les sondes de santé' })).toBeVisible()
  await expect(page.getByRole('main')).toBeFocused()
})

test('asks before losing the answers of a started quiz', async ({ page }) => {
  await mockCourse(page)
  await signIn(page, `/courses/${courseId}/quizzes/${quizIds.probes}`)
  const quizUrl = `${app}/courses/${courseId}/quizzes/${quizIds.probes}`
  await page.getByRole('radio', { name: 'liveness' }).click()

  await page.getByRole('link', { name: 'Revoir la leçon' }).click()
  const dialog = page.getByRole('alertdialog', { name: 'Quitter ce quiz ?' })
  await expect(dialog).toBeVisible()
  await expectAccessible(page)
  await dialog.getByRole('button', { name: 'Continuer le quiz' }).click()
  await expect(page).toHaveURL(quizUrl)
  await expect(page.getByRole('radio', { name: 'liveness' })).toBeChecked()

  await page.getByRole('link', { name: 'Revoir la leçon' }).click()
  await dialog.getByRole('button', { name: 'Quitter' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Configurer les sondes de santé' })).toBeVisible()
})

test('tells a lesson being written from a lesson that failed', async ({ page }) => {
  const course = courseFixture()
  const lesson = course.modules[0]?.lessons[1]
  if (!lesson) throw new Error('The fixture needs two lessons')
  lesson.content = null
  course.status = 'content_generating'
  await mockCourse(page, course)
  await signIn(page, `/courses/${courseId}/lessons/${lesson.id}`)
  await expect(page.getByText(/en cours d’écriture/)).toBeVisible()

  course.status = 'partial'
  await page.reload()
  await expect(page.getByText('Cette leçon n’a pas pu être écrite.')).toBeVisible()
})

test('asks to sign in again when the API refuses the session, then comes back', async ({ page }) => {
  await mockCourse(page)
  await signIn(page, `/courses/${courseId}`)
  await expect(page.getByRole('link', { name: 'Commencer' })).toBeVisible()

  await page.route(`${app}/api/quizzes/${quizIds.probes}`, (route) =>
    route.fulfill({ status: 401, json: { code: 'unauthorized', message: 'refused' } }),
  )
  await page.goto(`${app}/courses/${courseId}/quizzes/${quizIds.probes}`)
  await expect(page.getByRole('heading', { name: 'Ta session a expiré' })).toBeVisible()
  await page.unroute(`${app}/api/quizzes/${quizIds.probes}`)
  await mockCourse(page)
  await page.getByRole('button', { name: 'Se reconnecter' }).click()
  await expect(page.getByRole('radio', { name: 'readiness' })).toBeVisible()
  await expect(page).toHaveURL(`${app}/courses/${courseId}/quizzes/${quizIds.probes}`)
})

test('explains an address that does not exist', async ({ page }) => {
  await page.route(`${app}/api/courses/${courseId}`, (route) =>
    route.fulfill({ status: 404, json: { code: 'course_not_found', message: 'course not found' } }),
  )
  await signIn(page, `/courses/${courseId}`)
  await expect(page.getByRole('heading', { name: 'Page introuvable' })).toBeVisible()
  await page.getByRole('link', { name: 'Revenir à mes formations' }).click()
  await expect(page.getByRole('heading', { name: 'Mes formations' })).toBeVisible()
})

test('reports a lesson that can only be shown as plain Markdown', async ({ page }) => {
  const course = courseFixture()
  const lesson = course.modules[0]?.lessons[0]
  if (lesson) lesson.content = '<Unknown />\n\nLe texte reste lisible.'
  await mockCourse(page, course)
  const reports: string[] = []
  await page.route(`${app}/api/lessons/*/markdown-fallbacks`, async (route) => {
    reports.push(route.request().url())
    await route.fulfill({ status: 204 })
  })
  await signIn(page, `/courses/${courseId}/lessons/${lessonIds.probes}`)

  await expect(page.getByText('Le texte reste lisible.')).toBeVisible()
  await expect.poll(() => reports.length).toBeGreaterThan(0)
  expect(reports[0]).toContain(lessonIds.probes)
})
