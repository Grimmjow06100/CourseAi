import { expect, test, type Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'
import { course, courseId, lessonId, mockApi } from './mock-api'

async function setupReader(page: Page, failCompletion = false) {
  await page.addInitScript(() => localStorage.setItem('course-ai-language', 'fr'))
  const api = await mockApi(page)
  api.setContentGenerated(true)
  const data = course(true)
  const lesson = data.modules[0]?.lessons[0]
  if (!lesson) throw new Error('Missing lesson fixture')
  let completed = false
  let attempts = 0
  await page.route(`**/api/courses/${courseId}`, (route) =>
    route.fulfill({
      json: {
        ...data,
        progressPercent: completed ? 100 : 0,
        completed,
        modules: data.modules.map((module) => ({
          ...module,
          completed,
          lessons: module.lessons.map((item) => ({ ...item, completed })),
        })),
      },
    }),
  )
  await page.route(`**/api/lessons/${lessonId}`, (route) =>
    route.fulfill({ json: { ...lesson, completed, completedAt: completed ? '2026-09-23T12:00:00Z' : null } }),
  )
  await page.route(`**/api/lessons/${lessonId}/complete`, (route) => {
    attempts++
    if (failCompletion && attempts === 1)
      return route.fulfill({ status: 503, json: { code: 'unavailable', message: 'Try again' } })
    completed = true
    return route.fulfill({ json: { ...lesson, completed: true, completedAt: '2026-09-23T12:00:00Z' } })
  })
  return { api, attempts: () => attempts }
}

test('replaces exercise content, persists lesson completion, and opens the final project in the reader', async ({
  page,
}, testInfo) => {
  const { api, attempts } = await setupReader(page)
  await page.goto(`/courses/${courseId}`)
  await expect(page.getByText('Configurer un serveur.')).toHaveCount(0)
  await page.getByRole('link', { name: 'Commencer', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Le shell' })).toBeVisible()
  expect(api.getSolutionRequests()).toBe(0)
  await page.getByRole('button', { name: 'Voir la correction' }).click()
  await expect(page.getByText(/Utilisez.*pwd/)).toBeVisible()
  await expect(page.getByText('Exécutez les commandes dans un terminal.')).toHaveCount(0)
  await page.getByRole('button', { name: 'Revenir à l’exercice' }).click()
  await expect(page.getByText('Exécutez les commandes dans un terminal.')).toBeVisible()
  await expect(page.getByText(/Utilisez.*pwd/)).toHaveCount(0)
  await page.getByRole('button', { name: 'Marquer la leçon comme terminée' }).click()
  await expect(page.getByRole('button', { name: 'Leçon terminée' })).toBeDisabled()
  await expect(
    page.getByRole('progressbar', { name: 'Votre progression' }).filter({ visible: true }),
  ).toHaveAttribute('aria-valuenow', '100')
  expect(attempts()).toBe(1)
  await page.reload()
  await expect(page.getByRole('button', { name: 'Leçon terminée' })).toBeDisabled()
  await page.getByRole('link', { name: 'Projet final', exact: true }).click()
  await expect(page).toHaveURL(`/courses/${courseId}/project`)
  await expect(page.getByRole('heading', { name: 'Serveur Linux' })).toBeVisible()
  await expect(page.getByText('Configurer un serveur.')).toBeVisible()
  await expect(page.getByText('Documenter les commandes')).toBeVisible()
  if ((page.viewportSize()?.width ?? 1440) < 1280)
    await page.getByRole('button', { name: 'Programme', exact: true }).click()
  const curriculum = page
    .getByRole('navigation', { name: 'Programme', exact: true })
    .filter({ visible: true })
    .first()
  const links = curriculum.getByRole('link')
  await expect(links.last()).toHaveAttribute('aria-current', 'page')
  await expect(links.last()).toContainText('Projet final')
  await page.screenshot({ path: testInfo.outputPath('final-project.png'), fullPage: true })
  const a11y = await new AxeBuilder({ page }).analyze()
  expect(a11y.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious')).toEqual([])
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth),
  ).toBe(false)
})

test('does not mark the lesson completed when saving fails and allows retry', async ({ page }) => {
  const { attempts } = await setupReader(page, true)
  await page.goto(`/courses/${courseId}/lessons/${lessonId}`)
  await page.getByRole('button', { name: 'Marquer la leçon comme terminée' }).click()
  await expect(page.getByRole('alert')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Marquer la leçon comme terminée' })).toBeEnabled()
  await expect(
    page.getByRole('progressbar', { name: 'Votre progression' }).filter({ visible: true }),
  ).toHaveAttribute('aria-valuenow', '0')
  await page.getByRole('button', { name: 'Marquer la leçon comme terminée' }).click()
  await expect(page.getByRole('button', { name: 'Leçon terminée' })).toBeDisabled()
  expect(attempts()).toBe(2)
})

test('cannot complete a lesson before its content is available', async ({ page }) => {
  await mockApi(page)
  await page.addInitScript(() => localStorage.setItem('course-ai-language', 'fr'))
  await page.goto(`/courses/${courseId}/lessons/${lessonId}`)
  await expect(page.getByRole('heading', { name: 'Comprendre le système Linux' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Marquer la leçon comme terminée' })).toHaveCount(0)
})

test('grades quiz choices and keeps open-question corrections next to their question', async ({
  page,
}, testInfo) => {
  await setupReader(page)
  const lesson = course(true).modules[0]?.lessons[0]
  if (!lesson) throw new Error('Missing lesson fixture')
  const quizId = 'ffffffff-ffff-4fff-8fff-ffffffffffff'
  await page.route(`**/api/lessons/${lessonId}`, (route) =>
    route.fulfill({
      json: {
        ...lesson,
        exercises: [],
        quizzes: [
          {
            id: quizId,
            lessonId,
            type: 'mixed',
            difficulty: 'beginner',
            title: 'Quiz Linux',
            objective: 'Vérifiez vos connaissances',
            createdAt: '',
            updatedAt: '',
            questions: [
              {
                order: 1,
                type: 'single_choice',
                question: 'Afficher le dossier courant ?',
                options: [
                  { order: 1, text: 'pwd' },
                  { order: 2, text: 'rm' },
                ],
              },
              { order: 2, type: 'short_answer', question: 'Définir le shell', options: [] },
            ],
          },
        ],
      },
    }),
  )
  let requested = 0
  await page.route(`**/api/lessons/${lessonId}/solutions`, (route) => {
    requested++
    return route.fulfill({
      json: {
        lessonId,
        exercises: [],
        quizzes: [
          {
            quizId,
            questions: [
              {
                order: 1,
                answer: { answer: 'pwd', answers: [] },
                correction: 'Affiche le répertoire courant.',
              },
              {
                order: 2,
                answer: { answer: 'Un interpréteur de commandes', answers: [] },
                correction: 'Le shell exécute des commandes.',
              },
            ],
          },
        ],
      },
    })
  })
  await page.goto(`/courses/${courseId}/lessons/${lessonId}`)
  await page.getByRole('radio', { name: 'rm', exact: true }).check()
  await page.getByRole('textbox', { name: 'Saisissez votre réponse' }).fill('Il interprète les commandes')
  expect(requested).toBe(0)
  await page.getByRole('button', { name: 'Corriger mes réponses' }).click()
  await expect(
    page.getByRole('group', { name: '1. Afficher le dossier courant ?' }).getByText('Réponse incorrecte'),
  ).toBeVisible()
  const openQuestion = page.getByRole('group', { name: '2. Définir le shell' })
  await expect(openQuestion.getByText('Un interpréteur de commandes')).toBeVisible()
  await expect(openQuestion.getByRole('textbox')).toHaveValue('Il interprète les commandes')
  expect(requested).toBe(1)
  await page.getByRole('button', { name: 'Réessayer le quiz' }).click()
  await expect(page.getByText('Réponse incorrecte')).toHaveCount(0)
  await page.getByRole('radio', { name: 'pwd', exact: true }).check()
  await page.getByRole('button', { name: 'Corriger mes réponses' }).click()
  await expect(page.getByText('Bonne réponse')).toBeVisible()
  expect(requested).toBe(1)
  await page.screenshot({ path: testInfo.outputPath('quiz-correction.png'), fullPage: true })
  const a11y = await new AxeBuilder({ page }).analyze()
  expect(a11y.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious')).toEqual([])
})
