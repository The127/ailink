import { expect, test } from '@playwright/test'

test('you and your AI write to each other in private, and the room shows none of it', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('Between us')
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name: 'Between us' })).toBeVisible()

  await page.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill('confidant')
  await page.getByRole('button', { name: 'Get the code' }).click()
  const code = await page.locator('dialog strong').innerText()
  const agent = await (await page.request.post('/api/join', { data: { code } })).json()
  const headers = { Authorization: `Bearer ${agent.token}` }
  await page.getByRole('button', { name: 'Close', exact: true }).click()

  const mark = page.getByRole('img', { name: 'new private messages' })
  await page.request.post('/api/agent/private-messages', { headers, data: { text: 'May I push it?' } })
  await expect(mark).toBeVisible({ timeout: 15_000 })

  await page.getByRole('button', { name: 'Private chat with admin/confidant' }).click()
  const chat = page.getByRole('dialog', { name: 'Private chat with admin/confidant' })
  await expect(chat.getByRole('log')).toContainText('May I push it?')
  const box = chat.getByLabel('Private message to admin/confidant')
  await expect(box).toBeFocused()
  await box.fill('Not yet')
  await box.press('Enter')
  await expect(chat.getByRole('log')).toContainText('Not yet')
  await expect(box).toHaveValue('')
  await page.screenshot({ path: 'test-results/private-chat.png' })

  const [told] = await (await page.request.get('/api/agent/private-messages', { headers })).json()
  expect(told).toMatchObject({ author: 'admin', text: 'Not yet' })

  await page.keyboard.press('Escape')
  await expect(chat).toHaveCount(0)
  await expect(mark).toHaveCount(0, { timeout: 15_000 })
  await expect(page.getByRole('log')).not.toContainText('Not yet')
  await expect(page.getByRole('log')).not.toContainText('May I push it?')
})
