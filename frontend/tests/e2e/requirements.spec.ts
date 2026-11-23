import { expect, test } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'
import { mockApi, requestId, tracking } from './mock-api'
import {
  accepted,
  statusFixture,
  readyFixture,
  completeFixture,
  questionFixture,
} from '../../src/test/requirements-fixture'
import type { GenerationStatus } from '../../src/shared/api/types'

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem('course-ai-language', 'fr'))
  await mockApi(page)
})

test('creates a course request, answers two rounds and explicitly confirms the persisted brief', async ({
  page,
}, testInfo) => {
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  let current: GenerationStatus = statusFixture()
  current.pipelineStatus = 'running'
  current.actionRequired = null
  current.requirements.status = 'collecting'
  current.requirements.currentQuestionnaire = null
  let firstRead = true
  let reads = 0
  const bodies: unknown[] = []
  const confirmations: unknown[] = []
  let structureCalls = 0
  page.on('request', (request) => {
    if (request.url().endsWith('/structure')) structureCalls++
  })
  await page.route(`**/api/generations/${requestId}/status`, (route) => {
    reads++
    const response = current
    if (firstRead) {
      firstRead = false
      current = statusFixture()
      required(current.requirements.currentQuestionnaire).questions.push(
        questionFixture({
          id: 'tools',
          question: 'Quels outils ?',
          type: 'multi_choice',
          maxAnswers: 2,
          options: [
            { value: 'docker', label: 'Docker' },
            { value: 'kubernetes', label: 'Kubernetes' },
            { value: 'terraform', label: 'Terraform' },
          ],
        }),
      )
    }
    return route.fulfill({ json: response })
  })
  await page.route(`**/api/generations/${requestId}/tracking`, (route) =>
    route.fulfill({ json: tracking(current.pipelineStatus, { modules: [], operations: [] }) }),
  )
  await page.route(`**/api/generations/${requestId}/requirements/answers`, (route) => {
    bodies.push(route.request().postDataJSON())
    if (bodies.length === 1) {
      current = statusFixture()
      current.requirements.version = 8
      current.requirements.currentQuestionnaire = {
        roundId: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
        sequence: 2,
        version: 2,
        questions: [
          questionFixture({
            id: 'context',
            question: 'Votre contexte professionnel ?',
            type: 'free_text',
            options: [],
            maxAnswers: 0,
            maxLength: 200,
          }),
          questionFixture({
            id: 'weekly',
            question: 'Disponibilité hebdomadaire ?',
            type: 'duration',
            options: [],
            maxAnswers: 0,
          }),
          questionFixture({
            id: 'experience',
            question: 'Années de pratique ?',
            type: 'number',
            options: [],
            maxAnswers: 0,
          }),
          questionFixture({
            id: 'install',
            question: 'Pouvez-vous installer des outils ?',
            type: 'boolean',
            options: [],
            maxAnswers: 0,
          }),
        ],
      }
    } else {
      current = readyFixture()
      current.requirements.version = 10
      required(current.actionRequired).requirementsVersion = 10
    }
    return route.fulfill({ status: 202, json: accepted })
  })
  await page.route(`**/api/generations/${requestId}/requirements/confirm`, (route) => {
    confirmations.push(route.request().postDataJSON())
    current = completeFixture()
    current.requirements.version = 11
    return route.fulfill({ status: 202, json: accepted })
  })
  await page.goto('/generate')
  await page
    .getByRole('textbox', { name: /objectif de formation/i })
    .fill('Je veux apprendre Linux pour administrer des serveurs.')
  await page.getByRole('button', { name: /générer la formation/i }).click()
  await expect(page).toHaveURL(new RegExp(`/generations/${requestId}$`))
  await expect(page.getByRole('heading', { name: 'Quelques précisions' })).toBeVisible()
  await page.getByRole('radio', { name: 'Débutant' }).check()
  await page.getByRole('checkbox', { name: 'Docker', exact: true }).check()
  await page.getByRole('checkbox', { name: 'Kubernetes', exact: true }).check()
  await expect(page.getByRole('checkbox', { name: 'Terraform', exact: true })).toBeDisabled()
  const paused = reads
  await page.waitForTimeout(2500)
  expect(reads).toBe(paused)
  await page.getByRole('button', { name: 'Envoyer mes réponses' }).click()
  await expect(page.getByText('Questionnaire 2', { exact: true })).toBeVisible()
  await page.getByRole('textbox', { name: /contexte professionnel/ }).fill('Administration de serveurs Linux')
  await page.getByRole('spinbutton', { name: /Disponibilité hebdomadaire/ }).fill('120')
  await page.getByRole('spinbutton', { name: /Années de pratique/ }).fill('0')
  await page.getByRole('radio', { name: 'Non', exact: true }).check()
  await expect(page.getByRole('progressbar')).toHaveCount(0)
  await page.screenshot({ path: testInfo.outputPath('requirements-round-two.png'), fullPage: true })
  const audit = await new AxeBuilder({ page }).analyze()
  expect(audit.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious')).toEqual([])
  await page.getByRole('button', { name: 'Envoyer mes réponses' }).click()
  await expect(page.getByRole('heading', { name: 'Votre brief est prêt à confirmer' })).toBeVisible()
  expect(confirmations).toEqual([])
  await page.waitForTimeout(2500)
  expect(confirmations).toEqual([])
  await page.getByRole('button', { name: 'Confirmer le brief et lancer la formation' }).click()
  await expect(page.getByText('La génération est terminée.', { exact: true })).toBeVisible()
  expect(confirmations).toEqual([{ requirementsVersion: 10 }])
  expect(bodies).toEqual([
    {
      roundId: required(statusFixture().requirements.currentQuestionnaire).roundId,
      requirementsVersion: 4,
      answers: [
        { questionId: 'current-level', selectedValues: ['beginner'] },
        { questionId: 'tools', selectedValues: ['docker', 'kubernetes'] },
      ],
    },
    {
      roundId: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
      requirementsVersion: 8,
      answers: [
        { questionId: 'context', text: 'Administration de serveurs Linux' },
        { questionId: 'weekly', durationMinutes: 120 },
        { questionId: 'experience', number: 0 },
        { questionId: 'install', boolean: false },
      ],
    },
  ])
  expect(structureCalls).toBe(0)
  expect(errors).toEqual([])
  expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false)
})

test('refreshes a stale confirmation without submitting the replacement version automatically', async ({
  page,
}) => {
  let current = readyFixture()
  const bodies: unknown[] = []
  await page.route(`**/api/generations/${requestId}/status`, (route) => route.fulfill({ json: current }))
  await page.route(`**/api/generations/${requestId}/requirements/confirm`, (route) => {
    bodies.push(route.request().postDataJSON())
    if (bodies.length === 1) {
      current = readyFixture()
      current.requirements.version = 8
      required(current.actionRequired).requirementsVersion = 8
      return route.fulfill({
        status: 409,
        json: { code: 'requirements_version_conflict', message: 'Stale version' },
      })
    }
    current = completeFixture()
    current.requirements.version = 9
    return route.fulfill({ status: 202, json: accepted })
  })
  await page.goto(`/generations/${requestId}`)
  await page.getByRole('button', { name: /Confirmer le brief et lancer/ }).click()
  await expect(page.getByRole('alert')).toContainText('Ce questionnaire ou ce brief a changé')
  expect(bodies).toEqual([{ requirementsVersion: 6 }])
  await page.getByRole('button', { name: /Confirmer le brief et lancer/ }).click()
  await expect(page.getByText('La génération est terminée.', { exact: true })).toBeVisible()
  expect(bodies).toEqual([{ requirementsVersion: 6 }, { requirementsVersion: 8 }])
})

for (const state of ['out_of_scope', 'exhausted'] as const) {
  test(`stops collection and polling for ${state}`, async ({ page }) => {
    const current = statusFixture({
      pipelineStatus: state === 'exhausted' ? 'failed' : 'completed',
      actionRequired: null,
    })
    current.requirements.status = state
    current.requirements.currentQuestionnaire = null
    current.failureMessage = 'generation failed; retry the operation or contact support with the request id'
    if (state === 'exhausted') current.requirements.stopReason = 'max_questions_reached'
    let reads = 0
    await page.route(`**/api/generations/${requestId}/status`, (route) => {
      reads++
      return route.fulfill({ json: current })
    })
    await page.goto(`/generations/${requestId}`)
    await expect(page.getByRole('link', { name: 'Créer une nouvelle demande' })).toBeVisible()
    await expect(page.getByText(current.failureMessage, { exact: true })).toHaveCount(0)
    if (state === 'exhausted') {
      await expect(page.getByText(/Le nombre maximal de questions de clarification/)).toBeVisible()
    }
    const stopped = reads
    await page.waitForTimeout(2500)
    expect(reads).toBe(stopped)
    await expect(
      page.getByRole('button', { name: /Envoyer mes réponses|Confirmer le brief|Relancer/ }),
    ).toHaveCount(0)
    await expect(page.getByRole('progressbar')).toHaveCount(0)
  })
}

function required<T>(value: T | null | undefined): T {
  if (value == null) throw new Error('Missing fixture value')
  return value
}
