import { expect, test } from '@playwright/test'

test('after the login you are on the page you came for', async ({ page }) => {
  await page.goto('/rooms/00000000-0000-0000-0000-000000000000')
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()

  await expect(page.getByText("There's no such room.")).toBeVisible()
  await expect(page).toHaveURL('/rooms/00000000-0000-0000-0000-000000000000')
})

test('the login is renewed before the token runs out', async ({ page }) => {
  await page.clock.install()
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await expect(page.getByText('Signed in as admin')).toBeVisible()

  const renewal = page.waitForResponse((response) => response.request().postData()?.includes('grant_type=refresh_token') ?? false)
  // The local provider's tokens last an hour, and the clock belongs to the test.
  await page.clock.fastForward('59:30')

  expect((await renewal).status()).toBe(200)
})
