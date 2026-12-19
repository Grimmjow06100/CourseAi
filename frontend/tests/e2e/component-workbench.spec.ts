import { expect, test } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

test('opens the dedicated playground route from the local root and rejects unknown routes', async ({
  page,
}) => {
  await page.goto('/?source=mock')
  await expect(page).toHaveURL(/\/playground\?source=mock$/)
  await expect(page.getByRole('heading', { name: 'Chat de génération' })).toBeVisible()

  await page.goto('/unknown-route')
  await expect(page.getByRole('heading', { name: 'Page introuvable' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Chat de génération' })).toHaveCount(0)
})

test('runs the complete mock chat without sending API requests', async ({ page }) => {
  const calls: string[] = []
  page.on('request', (request) => {
    if (new URL(request.url()).pathname.startsWith('/api/')) calls.push(request.url())
  })
  await page.emulateMedia({ colorScheme: 'light' })
  await page.goto('/playground')

  const workbench = page.getByRole('main')
  await expect(workbench.getByRole('heading', { level: 1, name: 'Chat de génération' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Données mock' })).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByRole('button', { name: 'API', exact: true })).toBeDisabled()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
  const accessibility = await new AxeBuilder({ page }).analyze()
  expect(accessibility.violations).toEqual([])

  const prompt = page.getByRole('textbox', { name: 'Ta demande de formation' })
  await page.getByRole('button', { name: 'Apprendre Docker' }).click()
  await page.getByRole('combobox', { name: 'Thème de l’application' }).selectOption('dark')
  await expect(prompt).toHaveValue(/Docker/)
  await prompt.press('Enter')

  const transcript = page.getByRole('region', { name: 'Messages de la conversation' })
  const beginner = transcript.getByRole('radio', { name: 'Je débute' })
  await beginner.focus()
  await page.keyboard.down('ArrowDown')
  await expect(transcript.getByRole('radio', { name: 'J’ai déjà les bases' })).toBeChecked()
  await page.keyboard.up('ArrowDown')
  await page.keyboard.down('ArrowUp')
  await expect(beginner).toBeChecked()
  await page.keyboard.up('ArrowUp')
  const darkAccessibility = await new AxeBuilder({ page }).analyze()
  expect(darkAccessibility.violations).toEqual([])
  await transcript.getByRole('button', { name: 'Continuer', exact: true }).click()
  await transcript.getByRole('radio', { name: 'Oui', exact: true }).click()
  await transcript.getByRole('button', { name: 'Continuer', exact: true }).click()
  await expect(transcript.getByText('Quel projet aimerais-tu réaliser ?', { exact: true })).toBeVisible()
  await transcript.getByRole('button', { name: 'Revenir', exact: true }).click()
  await expect(transcript.getByRole('radio', { name: 'Oui', exact: true })).toBeChecked()
  await transcript.getByRole('radio', { name: 'Non', exact: true }).click()
  await transcript.getByRole('button', { name: 'Continuer', exact: true }).click()
  await expect(transcript.getByText('Quel projet aimerais-tu réaliser ?', { exact: true })).toHaveCount(0)
  await transcript.getByRole('button', { name: 'Envoyer mes réponses' }).click()

  const exercises = transcript.getByRole('checkbox', { name: 'Exercices guidés' })
  await exercises.press('Space')
  await expect(exercises).toBeChecked()
  await transcript.getByRole('checkbox', { name: 'Quiz rapides' }).click()
  await expect(transcript.getByRole('checkbox', { name: 'Projet concret' })).toBeDisabled()
  await transcript.getByRole('button', { name: 'Continuer', exact: true }).click()
  await transcript.getByRole('spinbutton', { name: 'Durée en minutes' }).fill('45')
  await transcript.getByRole('button', { name: 'Continuer', exact: true }).click()
  await transcript.getByRole('button', { name: 'Passer' }).click()
  await transcript.getByRole('button', { name: 'Envoyer mes réponses' }).click()

  await expect(transcript.getByRole('region', { name: 'Brief de formation' })).toBeVisible()
  await expect(transcript.getByText('45 min', { exact: true }).last()).toBeVisible()
  await transcript.getByRole('button', { name: 'Valider et lancer la génération' }).click()
  await expect(transcript.getByRole('region', { name: 'Aperçu de la formation' })).toBeVisible()
  await expect(transcript.getByText(/^Brief proposé/)).toContainText('Docker en pratique')
  await expect(transcript.getByRole('heading', { name: /docker en pratique/i })).toBeVisible()
  expect(calls).toEqual([])
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)

  await page.getByRole('button', { name: 'Nouvelle conversation' }).click()
  await expect(prompt).toBeVisible()
  await expect(prompt).toHaveValue('')
})

test('follows the system until a theme is selected and restores that choice on reload', async ({ page }) => {
  await page.emulateMedia({ colorScheme: 'dark' })
  await page.goto('/playground')

  const root = page.locator('html')
  const theme = page.getByRole('combobox', { name: 'Thème de l’application' })
  const conversation = page.getByRole('region', { name: 'Messages de la conversation' })
  await expect(theme).toHaveValue('system')
  await expect(root).toHaveCSS('color-scheme', 'dark')
  await page.keyboard.press('Tab')
  await expect(theme).toBeFocused()
  const darkBackground = await conversation.evaluate((element) => getComputedStyle(element).backgroundColor)

  await page.emulateMedia({ colorScheme: 'light' })
  await expect(root).toHaveCSS('color-scheme', 'light')
  await expect(conversation).not.toHaveCSS('background-color', darkBackground)

  await theme.selectOption({ label: 'Sombre' })
  await expect(conversation).toHaveCSS('background-color', darkBackground)
  await page.reload()
  await expect(theme).toHaveValue('dark')
  await expect(root).toHaveCSS('color-scheme', 'dark')

  await theme.selectOption({ label: 'Clair' })
  await page.emulateMedia({ colorScheme: 'dark' })
  await expect(root).toHaveCSS('color-scheme', 'light')
  await page.reload()
  await expect(theme).toHaveValue('light')
  await expect(root).toHaveCSS('color-scheme', 'light')

  await theme.selectOption({ label: 'Système' })
  await expect(root).toHaveCSS('color-scheme', 'dark')
  await page.emulateMedia({ colorScheme: 'light' })
  await expect(root).toHaveCSS('color-scheme', 'light')
})
