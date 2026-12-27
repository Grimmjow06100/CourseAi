import { expect, test } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

test('opens the dedicated playground route from the local root and rejects unknown routes', async ({
  page,
}) => {
  await page.goto('/?source=mock')
  await expect(page).toHaveURL(/\/playground\?source=mock$/)
  await expect(page.getByRole('heading', { name: 'Que veux-tu apprendre ?' })).toBeVisible()

  await page.goto('/unknown-route')
  await expect(page.getByRole('heading', { name: 'Page introuvable' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Que veux-tu apprendre ?' })).toHaveCount(0)
})

test('runs the complete mock generation without sending API requests', async ({ page }) => {
  const calls: string[] = []
  page.on('request', (request) => {
    if (new URL(request.url()).pathname.startsWith('/api/')) calls.push(request.url())
  })
  await page.emulateMedia({ colorScheme: 'light' })
  await page.goto('/playground')

  const workbench = page.getByRole('main')
  await expect(workbench.getByRole('heading', { level: 1, name: 'Que veux-tu apprendre ?' })).toBeVisible()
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

  const beginner = workbench.getByRole('radio', { name: 'Je débute' })
  await beginner.focus()
  await page.keyboard.down('ArrowDown')
  await expect(workbench.getByRole('radio', { name: 'J’ai déjà les bases' })).toBeChecked()
  await page.keyboard.up('ArrowDown')
  await page.keyboard.down('ArrowUp')
  await expect(beginner).toBeChecked()
  await page.keyboard.up('ArrowUp')
  const darkAccessibility = await new AxeBuilder({ page }).analyze()
  expect(darkAccessibility.violations).toEqual([])
  await workbench.getByRole('button', { name: 'Continuer', exact: true }).click()
  await workbench.getByRole('radio', { name: 'Oui', exact: true }).click()
  await workbench.getByRole('button', { name: 'Continuer', exact: true }).click()
  const usage = workbench.getByText('Dans quelles situations vas-tu t’en servir ?', { exact: true })
  await expect(usage).toBeVisible()
  const local = workbench.getByRole('checkbox', { name: 'Développer en local' })
  await local.press('Space')
  await expect(local).toBeChecked()
  await workbench.getByRole('checkbox', { name: 'Déployer en production' }).click()
  await expect(workbench.getByRole('checkbox', { name: 'Diagnostiquer des pannes' })).toBeDisabled()
  await workbench.getByRole('checkbox', { name: 'Sans préférence' }).click()
  await expect(local).not.toBeChecked()
  await workbench.getByRole('button', { name: 'Revenir', exact: true }).click()
  await expect(workbench.getByRole('radio', { name: 'Oui', exact: true })).toBeChecked()
  await workbench.getByRole('radio', { name: 'Non', exact: true }).click()
  await workbench.getByRole('button', { name: 'Continuer', exact: true }).click()
  await expect(usage).toHaveCount(0)
  await workbench.getByRole('button', { name: 'Passer' }).click()
  await workbench.getByRole('button', { name: 'Envoyer mes réponses' }).click()

  const brief = workbench.getByRole('region', { name: 'Brief de formation' })
  await expect(brief).toBeVisible()
  await expect(brief.getByText('ta réponse', { exact: true }).first()).toBeVisible()
  await brief.getByRole('combobox', { name: 'Langue' }).selectOption('en')
  await expect(brief.getByText('modifié par toi', { exact: true })).toBeVisible()
  const briefAccessibility = await new AxeBuilder({ page }).analyze()
  expect(briefAccessibility.violations).toEqual([])
  await workbench.getByRole('button', { name: 'Valider et lancer la génération' }).click()
  await expect(workbench.getByRole('heading', { level: 1, name: /docker en pratique/i })).toBeVisible()
  await workbench.getByRole('button', { name: 'Relancer la leçon' }).click()
  await expect(workbench.getByText('Ta formation est prête.')).toBeVisible()
  expect(calls).toEqual([])
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)

  await page.getByRole('button', { name: 'Recommencer' }).click()
  await expect(prompt).toBeVisible()
  await expect(prompt).toHaveValue('')
})

test('follows the system until a theme is selected and restores that choice on reload', async ({ page }) => {
  await page.emulateMedia({ colorScheme: 'dark' })
  await page.goto('/playground')

  const root = page.locator('html')
  const theme = page.getByRole('combobox', { name: 'Thème de l’application' })
  const workbench = page.locator('body')
  await expect(theme).toHaveValue('system')
  await expect(root).toHaveCSS('color-scheme', 'dark')
  await page.keyboard.press('Tab')
  await expect(theme).toBeFocused()
  const darkBackground = await workbench.evaluate((element) => getComputedStyle(element).backgroundColor)

  await page.emulateMedia({ colorScheme: 'light' })
  await expect(root).toHaveCSS('color-scheme', 'light')
  await expect(workbench).not.toHaveCSS('background-color', darkBackground)

  await theme.selectOption({ label: 'Sombre' })
  await expect(workbench).toHaveCSS('background-color', darkBackground)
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

test('cancels a request before the brief is confirmed', async ({ page }) => {
  await page.goto('/playground')
  const prompt = page.getByRole('textbox', { name: 'Ta demande de formation' })
  await prompt.fill('Apprendre Git')
  await prompt.press('Enter')
  await expect(page.getByRole('radio', { name: 'Je débute' })).toBeVisible()
  await page.getByRole('button', { name: 'Annuler la demande' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Annuler la demande' }).click()

  await expect(page.getByText('La demande est annulée.')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Annuler la demande' })).toHaveCount(0)
})

for (const theme of ['light', 'dark'] as const) {
  test(`reads every lesson component in the ${theme} theme`, async ({ page }) => {
    await page.emulateMedia({ colorScheme: theme })
    await page.goto('/playground')
    await page.getByRole('button', { name: 'Lecteur', exact: true }).click()

    for (const lesson of [
      'Comprendre les droits Linux',
      'Créer un index utile',
      'Gérer les erreurs en Go',
      'Configurer les sondes Kubernetes',
    ]) {
      await page.getByRole('button', { name: lesson }).click()
      await expect(page.getByRole('heading', { level: 1, name: lesson })).toBeVisible()
      if (lesson.includes('Kubernetes')) {
        await expect(page.getByRole('img', { name: 'Diagramme' }).locator('svg')).toBeVisible()
      }
      for (const trigger of await page.getByRole('button', { name: /^Voir |^Pourquoi / }).all()) {
        await trigger.click()
      }
      const accessibility = await new AxeBuilder({ page }).analyze()
      expect(accessibility.violations).toEqual([])
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
    }
  })
}

test('fails then passes a quiz, which unlocks the next one', async ({ page }) => {
  await page.goto('/playground')
  await page.getByRole('button', { name: 'Lecteur', exact: true }).click()
  const outline = page.getByRole('navigation', { name: 'Sommaire de la formation' })
  const moduleQuiz = outline.getByRole('button', { name: /^Quiz du module/ }).first()
  await expect(moduleQuiz).toBeDisabled()

  const submit = page.getByRole('button', { name: 'Valider mes réponses' })
  await page.getByRole('button', { name: 'Passer le quiz de la leçon' }).click()
  await page.getByRole('radio', { name: 'ls -l deploy.sh' }).click()
  await page.getByRole('radio', { name: 'Faux' }).click()
  await expect(submit).toBeDisabled()
  await page.getByRole('checkbox', { name: 'Lire' }).click()
  await submit.click()
  await expect(page.getByRole('heading', { name: 'Pas encore réussi : 33 %' })).toBeFocused()
  await expect(page.getByText('Le tiret à la place du w retire l’écriture.')).toBeVisible()
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])

  await page.getByRole('button', { name: 'Refaire le quiz' }).click()
  await page.getByRole('radio', { name: 'chmod u+x deploy.sh' }).click()
  await page.getByRole('radio', { name: 'Faux' }).click()
  await page.getByRole('checkbox', { name: 'Lire' }).click()
  await page.getByRole('checkbox', { name: 'Exécuter' }).click()
  await submit.click()
  await expect(page.getByRole('heading', { name: 'Quiz réussi : 100 %' })).toBeVisible()
  await expect(outline.getByText('14 % terminé')).toBeVisible()
  await expect(moduleQuiz).toBeDisabled()

  await outline.getByRole('button', { name: /Créer un index utile/ }).click()
  await page.getByRole('button', { name: 'Passer le quiz de la leçon' }).click()
  await page.getByRole('radio', { name: 'Vrai' }).click()
  await page.getByRole('radio', { name: 'Toute la table est lue' }).click()
  await page.getByRole('radio', { name: 'Mesurer la requête' }).click()
  await submit.click()
  await expect(moduleQuiz).toBeEnabled()
})
