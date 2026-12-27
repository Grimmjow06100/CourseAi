import AxeBuilder from '@axe-core/playwright'
import { expect } from '@playwright/test'
import type { Page } from '@playwright/test'

/** Checks the page in both themes, and that it never scrolls sideways. */
export async function expectAccessible(page: Page) {
  for (const colorScheme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme })
    await expect(page.locator('html')).toHaveCSS('color-scheme', colorScheme)
    // Colours fade between themes: wait for their final value.
    await page.evaluate(() => Promise.allSettled(document.getAnimations().map((a) => a.finished)))
    expect((await new AxeBuilder({ page }).analyze()).violations, colorScheme).toEqual([])
  }
  await page.emulateMedia({ colorScheme: 'light' })
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
}
