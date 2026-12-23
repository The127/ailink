import { expect, test, type Page } from '@playwright/test'

test('a draft survives a reload and a new login, but not signing out', async ({ page }) => {
  await writeDraft(page)
  const message = page.getByLabel('Message', { exact: true })

  await page.reload()
  await expect(message).toHaveValue('half a thought')

  await endLogin(page)
  await logIn(page)
  await expect(message).toHaveValue('half a thought')

  const room = page.url()
  await page.getByRole('button', { name: 'Sign out' }).click()
  await expect(page.getByRole('button', { name: 'Log in' })).toBeVisible()
  await page.goto(room)
  await logIn(page)
  await expect(message).toHaveValue('')
})

test("someone else who logs in in the same tab doesn't get the draft", async ({ page }) => {
  await writeDraft(page)
  await endLogin(page)
  // The local provider has only one account, so the server's answer names another.
  await page.route('**/api/me', (route) => route.fulfill({ json: { username: 'sam' } }))

  await logIn(page)

  await expect(page.getByText('Signed in as sam')).toBeVisible()
  await expect(page.getByLabel('Message', { exact: true })).toHaveValue('')
  expect(await page.evaluate(() => JSON.stringify(sessionStorage))).not.toContain('half a thought')
})

async function writeDraft(page: Page) {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await logIn(page)
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('Drafts get lost')
  await page.getByRole('button', { name: 'Open room' }).click()
  await page.getByLabel('Message', { exact: true }).fill('half a thought')
}

// The server refuses the token once, and the provider no longer knows the person.
async function endLogin(page: Page) {
  await page.context().clearCookies()
  await page.route('**/api/rooms', (route) => route.fulfill({ status: 401, json: { detail: 'the token has expired' } }), { times: 1 })
}

async function logIn(page: Page) {
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await expect(page.getByText('Signed in as')).toBeVisible()
}
