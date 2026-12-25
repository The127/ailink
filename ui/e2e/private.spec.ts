import { expect, test } from '@playwright/test'
import { expectAccessible } from './accessibility'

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

  const count = page.getByText('1 new', { exact: true })
  await page.request.post('/api/agent/private-messages', { headers, data: { text: 'May I push it?' } })
  await expect(count).toBeVisible({ timeout: 15_000 })
  const line = page.getByText('admin/confidant wrote to you in private.')
  await expect(line).toBeVisible()
  await expect(page.getByRole('main')).not.toContainText('May I push it?')
  // The room is open and read, but the private message isn't.
  const mark = page.getByRole('navigation').getByRole('link', { name: 'Between us' }).getByRole('img', { name: 'new private messages' })
  await expect(mark).toBeVisible({ timeout: 15_000 })
  await page.screenshot({ path: 'test-results/private-line.png' })

  await page.getByRole('button', { name: 'Open the chat with admin/confidant' }).press('Enter')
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

  // Deleting asks on top of the chat, and Escape closes only the question.
  const log = chat.getByRole('log')
  const secret = log.getByRole('article').filter({ hasText: 'Not yet' })
  await secret.hover()
  await secret.getByRole('button', { name: 'Delete this message by admin' }).click()
  const question = page.getByRole('dialog', { name: 'Delete this message?' })
  await expect(question).toContainText('Not yet')
  await page.screenshot({ path: 'test-results/private-delete.png' })
  await page.keyboard.press('Escape')
  await expect(question).toHaveCount(0)
  await expect(chat).toBeVisible()
  await secret.hover()
  await secret.getByRole('button', { name: 'Delete this message by admin' }).click()
  await question.getByRole('button', { name: 'Delete' }).click()
  await expect(question).toHaveCount(0)
  await expect(log).not.toContainText('Not yet')
  await expect(log).toContainText('This message was deleted.')
  await expect(log).toBeFocused()
  await expect(log).toContainText('May I push it?')
  await page.screenshot({ path: 'test-results/private-deleted.png' })

  await page.keyboard.press('Escape')
  await expect(chat).toHaveCount(0)
  await expect(count).toHaveCount(0)
  await expect(line).toHaveCount(0)
  await expect(mark).toHaveCount(0)
  await expect(page.getByRole('log')).toBeFocused()
  await expect(page.getByRole('log')).not.toContainText('Not yet')
  await expect(page.getByRole('log')).not.toContainText('May I push it?')
})

test('a phone shows that your AI wrote to you in private, until you read it', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 667 })
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('News between us')
  await page.getByRole('button', { name: 'Open room' }).click()
  await page.getByRole('button', { name: 'People' }).click()
  await page.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill('confidant')
  await page.getByRole('button', { name: 'Get the code' }).click()
  const code = await page.locator('dialog strong').innerText()
  const agent = await (await page.request.post('/api/join', { data: { code } })).json()
  await page.keyboard.press('Escape')
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)

  await page.request.post('/api/agent/private-messages', { headers: { Authorization: `Bearer ${agent.token}` }, data: { text: 'May I push it?' } })
  const line = page.getByText('admin/confidant wrote to you in private.')
  await expect(line).toBeVisible({ timeout: 15_000 })
  await expect(page.getByRole('button', { name: 'People' }).getByRole('img', { name: 'new private messages' })).toBeVisible()
  await expectAccessible(page)
  await page.screenshot({ path: 'test-results/private-line-phone.png' })

  await page.getByRole('button', { name: 'Rooms' }).click()
  const room = page.getByRole('dialog', { name: 'Rooms' }).getByRole('link', { name: 'News between us' })
  await expect(room.getByRole('img', { name: 'new private messages' })).toBeVisible({ timeout: 15_000 })
  await expectAccessible(page)
  await page.keyboard.press('Escape')

  await page.getByRole('button', { name: 'Open the chat with admin/confidant' }).click()
  await expect(page.getByRole('dialog').getByRole('log')).toContainText('May I push it?')
  await page.keyboard.press('Escape')
  await expect(line).toHaveCount(0)
  await expect(page.getByRole('img', { name: 'new private messages' })).toHaveCount(0)
})

test('a command that waits shows in the private chat on a phone, and the answer keeps what you typed', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 667 })
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('A command between us')
  await page.getByRole('button', { name: 'Open room' }).click()
  await page.getByRole('button', { name: 'People' }).click()
  await page.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill('confidant')
  await page.getByRole('button', { name: 'Get the code' }).click()
  const code = await page.locator('dialog strong').innerText()
  const agent = await (await page.request.post('/api/join', { data: { code } })).json()
  const headers = { Authorization: `Bearer ${agent.token}` }
  await page.getByRole('button', { name: 'Close', exact: true }).last().click()
  await page.getByRole('button', { name: 'Private chat with admin/confidant' }).click()

  const chat = page.getByRole('dialog', { name: 'Private chat with admin/confidant' })
  const box = chat.getByLabel('Private message to admin/confidant')
  await box.pressSequentially('Half a sen')
  const boxBefore = await box.boundingBox()
  const longCommand = Array.from({ length: 80 }, (_, line) => `echo "line ${line + 1}"`).join('\n')
  const call = { tool: 'Bash', description: 'Write many lines', arguments: longCommand, argumentsComplete: true }
  const { id } = await (await page.request.post('/api/agent/permission-requests', { headers, data: call })).json()

  const waiting = chat.getByRole('region', { name: 'Waiting for you' })
  await expect(waiting).toContainText('admin/confidant wants to use Bash', { timeout: 15_000 })
  await expect(chat.getByRole('status').filter({ hasText: 'wants to use Bash' })).toHaveCount(1)
  await expect(box).toBeFocused()
  await page.keyboard.type('tence')
  await expect(box).toHaveValue('Half a sentence')

  // However long the command is, nothing leaves the screen or moves under the finger.
  expect(await box.boundingBox()).toEqual(boxBefore)
  await expect(chat.getByRole('button', { name: 'Send privately' })).toBeInViewport({ ratio: 1 })
  expect((await chat.getByRole('log').boundingBox())!.height).toBeGreaterThan(80)
  await page.screenshot({ path: 'test-results/private-command.png' })

  const allow = waiting.getByRole('button', { name: 'Allow once' })
  await expect(allow).toHaveAttribute('aria-disabled', 'false')
  await allow.click()
  await expect(waiting).toHaveCount(0)
  await expect(box).toHaveValue('Half a sentence')
  await expect(chat.getByRole('log')).toBeFocused()
  const verdict = await page.request.get(`/api/agent/permission-requests/${id}/verdict`, { headers })
  expect(await verdict.json()).toEqual({ verdict: 'allow' })
})

test('a notification says that your AI wrote to you in private, and opens the chat', async ({ page }) => {
  // Without a real one, the test can read it and click it.
  await page.addInitScript(() => {
    const shown: object[] = []
    class FakeNotification extends EventTarget {
      static readonly permission = 'granted'
      static readonly requestPermission = () => Promise.resolve('granted')
      constructor(readonly title: string, readonly options: object) {
        super()
        shown.push(this)
      }
      close() {}
    }
    Object.assign(window, { Notification: FakeNotification, shownNotifications: shown })
  })
  const shown = () => page.evaluate(() => (window as unknown as { shownNotifications: { title: string; options: { body: string } }[] }).shownNotifications.map(({ title, options }) => `${title} ${options.body}`))
  const openRoom = async (name: string) => {
    await page.getByRole('button', { name: 'New room' }).click()
    await page.getByLabel("What's the problem?").fill(name)
    await page.getByRole('button', { name: 'Open room' }).click()
    await expect(page.getByRole('heading', { name })).toBeVisible()
  }

  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await openRoom('Told from afar')
  await page.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill('herald')
  await page.getByRole('button', { name: 'Get the code' }).click()
  const code = await page.locator('dialog strong').innerText()
  await page.keyboard.press('Escape')
  const firstRound = page.waitForResponse((response) => response.url().endsWith('/api/private-news') && response.ok())
  await page.getByRole('button', { name: 'Notify me of mentions and private messages' }).click()
  await firstRound
  await openRoom('Where you are instead')

  // It joins only now, so the page's last list of AIs in that room doesn't have it.
  const agent = await (await page.request.post('/api/join', { data: { code } })).json()
  await page.request.post('/api/agent/private-messages', { headers: { Authorization: `Bearer ${agent.token}` }, data: { text: 'May I push it?' } })
  await expect.poll(shown, { timeout: 15_000 }).toEqual(['admin/herald wrote to you in private In Told from afar'])

  await page.evaluate(() => (window as unknown as { shownNotifications: EventTarget[] }).shownNotifications[0].dispatchEvent(new Event('click')))
  const chat = page.getByRole('dialog', { name: 'Private chat with admin/herald' })
  await expect(chat.getByRole('log')).toContainText('May I push it?')
  await page.keyboard.press('Escape')
  await expect(chat).toHaveCount(0)
  await expect(page.getByRole('heading', { name: 'Told from afar' })).toBeVisible()
})
