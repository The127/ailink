import { expect, test } from '@playwright/test'
import { expectAccessible } from './accessibility'

// Without motion nothing fades or slides in, so a scan never meets it halfway.
test.use({ contextOptions: { reducedMotion: 'reduce' } })

test('a room with new messages is marked until you read them, and a line shows where they start', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()

  const openRoom = async (name: string) => {
    await page.getByRole('button', { name: 'New room' }).click()
    await page.getByLabel("What's the problem?").fill(name)
    await page.getByRole('button', { name: 'Open room' }).click()
    await expect(page.getByRole('heading', { name })).toBeVisible()
  }
  await openRoom('Something new in here')
  await page.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill('news')
  await page.getByRole('button', { name: 'Get the code' }).click()
  const code = await page.locator('dialog strong').innerText()
  const agent = await (await page.request.post('/api/join', { data: { code } })).json()
  await page.getByRole('button', { name: 'Close', exact: true }).click()
  const say = (text: string) => page.request.post('/api/agent/messages', { headers: { Authorization: `Bearer ${agent.token}` }, data: { text } })

  const log = page.getByRole('log')
  const link = page.getByRole('navigation').getByRole('link', { name: 'Something new in here' })
  const mark = link.getByRole('img', { name: 'new messages' })
  const line = log.getByText('New messages start here')

  // What comes while you look at the end of the room is read, also after you leave.
  const read = page.waitForResponse((response) => response.url().endsWith('/read') && response.ok())
  await say('You see this one.')
  await expect(log).toContainText('You see this one.')
  await read
  await openRoom('Somewhere else')
  await expect(mark).toHaveCount(0)
  await expect(line).toHaveCount(0)

  await say('You missed this one.')
  await say('And this one.')
  await expect(mark).toBeVisible({ timeout: 15_000 })
  await expectAccessible(page)
  await page.screenshot({ path: 'test-results/unread-room.png' })

  await link.click()
  await expect(line).toBeVisible()
  await expect(log.locator('[data-new-messages] + article')).toContainText('You missed this one.')
  await expect(mark).toHaveCount(0)
  await expectAccessible(page)
  await page.screenshot({ path: 'test-results/unread-line.png' })

  // The server keeps it, so another device wouldn't show it as new either.
  await page.reload()
  await expect(log).toContainText('And this one.')
  await expect(line).toHaveCount(0)
  await expect(mark).toHaveCount(0)
})
