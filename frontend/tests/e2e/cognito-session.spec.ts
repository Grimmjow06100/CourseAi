import { expect, test } from '@playwright/test'
import type { components } from '../../src/shared/api/schema.gen'

type Schemas = components['schemas']

const app = 'http://127.0.0.1:4181'
const issuer = 'https://issuer.identity.test/pool'
const login = 'https://login.identity.test'
const clientId = 'test-spa-client'
const cors = { 'Access-Control-Allow-Origin': app }
const requestId = '8a443e38-41ba-40f3-aa0b-9b2b2838de7a'
const courseId = '8054030e-5a3f-4f48-8201-e21d0c077132'

test('signs in with PKCE and runs the generation chat through the API contract', async ({ page }) => {
  let state: string | null = null
  let nonce: string | null = null
  let accessToken: string | undefined
  let apiStatus = 503
  await page.route(`${issuer}/.well-known/openid-configuration`, (route) =>
    route.fulfill({
      headers: cors,
      json: {
        issuer,
        authorization_endpoint: `${login}/oauth2/authorize`,
        token_endpoint: `${login}/oauth2/token`,
        revocation_endpoint: `${login}/oauth2/revoke`,
      },
    }),
  )
  await page.route(`${login}/oauth2/authorize?**`, async (route) => {
    const request = new URL(route.request().url())
    state = request.searchParams.get('state')
    nonce = request.searchParams.get('nonce')
    expect(request.searchParams.get('code_challenge_method')).toBe('S256')
    expect(request.searchParams.get('code_challenge')).toBeTruthy()
    expect(request.searchParams.get('client_id')).toBe(clientId)
    expect(request.searchParams.get('redirect_uri')).toBe(`${app}/callback`)
    const redirect = new URL(`${app}/callback`)
    redirect.searchParams.set('code', 'fixture-code')
    redirect.searchParams.set('state', state ?? '')
    await route.fulfill({ status: 302, headers: { Location: redirect.href } })
  })
  await page.route(`${login}/oauth2/token`, async (route) => {
    const body = new URLSearchParams(route.request().postData() ?? '')
    expect(body.get('code')).toBe('fixture-code')
    expect(body.get('code_verifier')).toBeTruthy()
    expect(state).toBeTruthy()
    const now = Math.floor(Date.now() / 1000)
    const header = Buffer.from(JSON.stringify({ alg: 'RS256', typ: 'JWT' })).toString('base64url')
    const payload = Buffer.from(
      JSON.stringify({ iss: issuer, aud: clientId, sub: 'fixture-user', iat: now, exp: now + 600, nonce }),
    ).toString('base64url')
    await route.fulfill({
      headers: cors,
      json: {
        token_type: 'Bearer',
        id_token: `${header}.${payload}.fixture`,
        access_token: 'fixture-access-token',
        refresh_token: 'fixture-refresh-token',
        expires_in: 600,
      },
    })
  })
  await page.route(`${app}/api/session`, async (route) => {
    accessToken = route.request().headers().authorization
    await route.fulfill({ status: apiStatus })
  })
  await page.route(`${login}/oauth2/revoke`, (route) => route.fulfill({ status: 200, headers: cors }))
  await page.route(`${login}/logout?**`, async (route) => {
    const request = new URL(route.request().url())
    expect(request.searchParams.get('logout_uri')).toBe(`${app}/logout`)
    await route.fulfill({ status: 302, headers: { Location: `${app}/logout` } })
  })

  let step: 'questions' | 'brief' | 'completed' = 'questions'
  let statusReads = 0
  const startKeys: (string | undefined)[] = []
  const brief: Schemas['TargetBriefResponse'] = {
    version: 1,
    confirmedAt: null,
    title: 'Apprendre Go',
    synopsis: 'Construire et tester des services HTTP.',
    subject: 'Go',
    goals: ['Écrire une API Go.'],
    currentLevel: 'beginner',
    targetLevel: 'intermediate',
    language: 'fr',
    learner: { audience: null, role: null, context: null, priorExperience: [], setup: null },
    prerequisites: [],
    scope: {
      includedTopics: ['HTTP et tests'],
      excludedTopics: [],
      requiredTechnologies: [{ name: 'Go', version: null, usage: null }],
      forbiddenTechnologies: [],
      depth: 'practical',
    },
    assessment: { successCriteria: ['Livrer une API testée.'], certification: null },
    resolution: {
      confirmedByUser: false,
      needsDiagnostic: false,
      assumptions: [],
      conflicts: [],
      evidence: [],
    },
  }
  await page.route(`${app}/api/generations`, async (route) => {
    expect(route.request().method()).toBe('POST')
    expect(route.request().headers().authorization).toBe('Bearer fixture-access-token')
    expect(route.request().postDataJSON()).toEqual({ prompt: 'Je veux apprendre Go.' })
    startKeys.push(route.request().headers()['idempotency-key'])
    if (startKeys.length === 1) {
      await route.fulfill({ status: 503, json: { code: 'unavailable', message: 'Indisponible' } })
      return
    }
    await route.fulfill({ status: 202, json: { requestId } })
  })

  await page.route(`${app}/api/generations/${requestId}/status`, async (route) => {
    expect(route.request().headers().authorization).toBe('Bearer fixture-access-token')
    statusReads += 1
    const firstPoll = statusReads === 1
    const questions = step === 'questions' && !firstPoll
    const confirmation = step === 'brief'
    const complete = step === 'completed'
    const requirementsVersion = questions ? 4 : confirmation ? 8 : complete ? 9 : 1
    const json: Schemas['GenerationStatusResponse'] = {
      requestId,
      generationAttempt: 1,
      contentComplete: complete,
      failureCode: null,
      courseStatus: null,
      currentStep: null,
      pipelineStatus: complete ? 'completed' : firstPoll ? 'running' : 'awaiting_clarification',
      courseId: complete ? courseId : null,
      failureMessage: null,
      analysis: null,
      requirements: {
        version: requirementsVersion,
        status: questions
          ? 'awaiting_answer'
          : confirmation
            ? 'ready_for_confirmation'
            : complete
              ? 'completed'
              : 'analyzing',
        draftBrief: brief,
        assumptions: [],
        conflicts: [],
        questionnaire: questions
          ? {
              questions: [
                {
                  id: 'terminal',
                  type: 'boolean',
                  question: 'Pratiques-tu déjà dans un terminal ?',
                  required: true,
                  options: [],
                  dependsOn: null,
                  maxAnswers: 0,
                  targetFields: ['learner.priorExperience'],
                  priority: 1,
                },
              ],
            }
          : null,
      },
      confirmedBrief: complete ? brief : null,
      actionRequired: questions
        ? {
            type: 'submit_requirements_answers',
            requirementsVersion,
            url: `/api/generations/${requestId}/requirements/answers`,
          }
        : confirmation
          ? {
              type: 'confirm_requirements',
              requirementsVersion,
              url: `/api/generations/${requestId}/requirements/confirm`,
            }
          : null,
    }
    await route.fulfill({ json })
  })

  await page.route(`${app}/api/generations/${requestId}/requirements/answers`, async (route) => {
    expect(route.request().method()).toBe('POST')
    expect(route.request().headers().authorization).toBe('Bearer fixture-access-token')
    expect(route.request().postDataJSON()).toEqual({
      requirementsVersion: 4,
      answers: [{ questionId: 'terminal', boolean: false }],
    })
    step = 'brief'
    await route.fulfill({ status: 202, json: { requestId } })
  })
  await page.route(`${app}/api/generations/${requestId}/requirements/confirm`, async (route) => {
    expect(route.request().method()).toBe('POST')
    expect(route.request().headers().authorization).toBe('Bearer fixture-access-token')
    expect(route.request().postDataJSON()).toEqual({
      requirementsVersion: 8,
      overrides: [{ fieldPath: 'targetLevel', value: 'advanced' }],
    })
    step = 'completed'
    await route.fulfill({ status: 202, json: { requestId } })
  })
  await page.route(`${app}/api/generations/${requestId}/result`, async (route) => {
    expect(route.request().headers().authorization).toBe('Bearer fixture-access-token')
    expect(step).toBe('completed')
    await route.fulfill({
      json: {
        course: {
          id: courseId,
          title: brief.title,
          synopsis: brief.synopsis,
          modules: [{ id: 'module-1', title: 'Le serveur HTTP', order: 1 }],
        },
      },
    })
  })

  await page.goto(`${app}/playground`)
  await page.getByRole('button', { name: 'Se connecter' }).click()
  await expect(page.getByRole('alert')).toHaveText('L’API est temporairement indisponible.')
  await expect(page.getByRole('heading', { name: 'Chat de génération' })).toHaveCount(0)
  apiStatus = 204
  await page.getByRole('button', { name: 'Réessayer' }).click()
  await expect(page).toHaveURL(`${app}/callback`)
  await expect(page.getByRole('heading', { name: 'Chat de génération' })).toBeVisible()
  expect(accessToken).toBe('Bearer fixture-access-token')
  await expect(page.getByRole('button', { name: 'API', exact: true })).toHaveAttribute('aria-pressed', 'true')

  const input = page.getByRole('textbox', { name: 'Ta demande de formation' })
  const send = page.getByRole('button', { name: 'Envoyer ma demande' })
  await input.fill('Je veux apprendre Go.')
  await send.click()
  await expect(page.getByRole('alert')).toContainText('L’API est temporairement indisponible.')
  await expect(input).toHaveValue('Je veux apprendre Go.')
  await send.click()
  await page.getByRole('radio', { name: 'Non', exact: true }).click()
  expect(startKeys).toHaveLength(2)
  expect(startKeys[0]).toBeTruthy()
  expect(startKeys[1]).toBe(startKeys[0])

  await page.getByRole('button', { name: 'Continuer', exact: true }).click()
  await page.getByRole('button', { name: 'Envoyer mes réponses' }).click()
  await expect(page.getByRole('region', { name: 'Brief de formation' })).toBeVisible()
  await page.getByRole('combobox', { name: 'Niveau visé' }).selectOption('advanced')
  await page.getByRole('button', { name: 'Valider et lancer la génération' }).click()
  await expect(page.getByText('Le serveur HTTP', { exact: true })).toBeVisible()

  await page.getByRole('button', { name: 'Données mock' }).click()
  await expect(page.getByRole('button', { name: 'Données mock' })).toHaveAttribute('aria-pressed', 'true')
  await expect(input).toHaveValue('')
  await expect(page.getByText('Le serveur HTTP', { exact: true })).toHaveCount(0)

  await page.getByRole('button', { name: 'Se déconnecter' }).click()
  await expect(page).toHaveURL(`${app}/logout`)
  await expect(page.getByRole('button', { name: 'Se connecter' })).toBeVisible()
})

test('opens mock mode without authentication even when Cognito is configured in development', async ({
  page,
}) => {
  await page.goto(`${app}/playground?source=mock`)
  await expect(page.getByRole('heading', { name: 'Chat de génération' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Données mock' })).toHaveAttribute('aria-pressed', 'true')
  const theme = page.getByRole('combobox', { name: 'Thème de l’application' })
  await theme.selectOption('dark')
  await page.getByRole('link', { name: 'API · Se connecter' }).click()
  const mockLink = page.getByRole('link', { name: 'Ouvrir le playground en mode mock' })
  await expect(mockLink).toHaveAttribute('href', '/playground?source=mock')
  await expect(theme).toHaveValue('dark')
  await expect(page.locator('html')).toHaveCSS('color-scheme', 'dark')
})
