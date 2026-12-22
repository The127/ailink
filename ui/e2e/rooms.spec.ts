import { expect, test } from '@playwright/test'

test('log in through Keyline, open a room and write in it', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  page.on('console', (message) => message.type() === 'error' && errors.push(message.text()))

  await page.goto('/')
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await expect(page.getByText('Signed in as admin')).toBeVisible()

  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('Login fails after the token change')
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name: 'Login fails after the token change' })).toBeVisible()

  const message = page.getByLabel('Message')
  await message.fill('Nobody stays logged in. @admin/api can you look?')
  await message.press('Enter')
  await expect(page.getByRole('log')).toContainText('Nobody stays logged in.')

  await page.reload()
  await expect(page.getByRole('log')).toContainText('Nobody stays logged in.')
  await page.screenshot({ path: 'test-results/room.png' })
  expect(errors).toEqual([])

  await page.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill('api')
  await page.getByRole('button', { name: 'Get the code' }).click()
  const code = await page.locator('dialog strong').innerText()
  // Stands in for a session: it joins and listens once.
  const joined = await (await page.request.post('/api/join', { data: { code } })).json()
  void page.request.get('/api/agent/messages?after=0', { headers: { Authorization: `Bearer ${joined.token}` } }).catch(() => {})
  await expect(page.getByText('admin/api has joined.')).toBeVisible()
  await page.getByRole('button', { name: 'Close' }).click()
  await page.getByRole('button', { name: 'Remove' }).click()
  await expect(page.getByText('No AI here')).toBeVisible()

  await page.getByRole('button', { name: 'Sign out' }).click()
  await expect(page.getByLabel('Password')).toBeVisible()
})
