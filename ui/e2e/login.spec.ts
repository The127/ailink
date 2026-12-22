import { expect, test } from '@playwright/test'

test('after the login you are on the page you came for', async ({ page }) => {
  await page.goto('/rooms/00000000-0000-0000-0000-000000000000')
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()

  await expect(page.getByText("There's no such room.")).toBeVisible()
  await expect(page).toHaveURL('/rooms/00000000-0000-0000-0000-000000000000')
})
