import AxeBuilder from '@axe-core/playwright'
import { expect, type Page } from '@playwright/test'

// Every rule of WCAG 2.2 A and AA. Axe leaves some of them out unless their tag is named.
const wcag = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa']

// Wait until everything on the page is loaded and nothing moves, or axe measures something half visible.
// Axe can't tell the contrast of text on a gradient, like on the home page. Check that by hand.
export async function expectAccessible(page: Page) {
  for (const colorScheme of ['dark', 'light'] as const) {
    await page.emulateMedia({ colorScheme })
    const { violations } = await new AxeBuilder({ page }).withTags(wcag).analyze()
    const found = violations.flatMap(({ id, help, nodes }) => nodes.map(({ target, failureSummary }) => ({ id, help, target, failureSummary })))
    expect.soft(found, `${page.url()} in the ${colorScheme} theme`).toEqual([])
  }
}
