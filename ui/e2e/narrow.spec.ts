import { expect, test } from '@playwright/test'

test.use({ viewport: { width: 360, height: 700 } })

test('on a narrow screen you can still switch the theme and sign out', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()

  await expect(page.getByText('Signed in as admin')).toBeVisible()
  const theme = () => page.evaluate(() => getComputedStyle(document.body).backgroundColor)
  const before = await theme()
  await page.getByRole('button', { name: 'Switch theme' }).click()
  expect(await theme()).not.toBe(before)

  // Nothing may push the page wider than the screen.
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360)
  await page.screenshot({ path: 'test-results/narrow.png' })

  await page.getByRole('button', { name: 'Sign out' }).click()
  await page.getByRole('button', { name: 'Log in' }).click()
  await expect(page.getByLabel('Password')).toBeVisible()
})
