import { expect, test } from '@playwright/test'

test('the login comes back to the same page, and signing out ends it', async ({ page }) => {
  const room = '/rooms/01a3f2c0-0000-7000-8000-000000000001'
  await page.goto(room)
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await expect(page.getByText('Signed in as admin')).toBeVisible()
  expect(new URL(page.url()).pathname).toBe(room)
  const cookies = await page.context().cookies('http://localhost:8765')
  expect(cookies.find((cookie) => cookie.name === 'ailink_session')).toMatchObject({ httpOnly: true, sameSite: 'Strict' })

  await page.getByRole('button', { name: 'Sign out' }).click()

  // The provider ends its login too, so it asks for the password again.
  await expect(page.getByLabel('Password')).toBeVisible()
})
