// The views that accessibility.spec.ts doesn't reach.
import { expect, test, type Page } from '@playwright/test'
import { expectAccessible } from './accessibility'

// Without motion nothing fades or slides in, so a scan never meets it halfway.
test.use({ contextOptions: { reducedMotion: 'reduce' } })

const narrowScreen = { width: 390, height: 800 }

const picture = {
  name: 'dialog.png',
  mimeType: 'image/png',
  buffer: Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==', 'base64'),
}

async function logIn(page: Page) {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await expect(page.getByText('Signed in as admin')).toBeVisible()
  await expect(page.getByText(/^Version /)).toBeVisible()
}

async function openRoom(page: Page, name: string) {
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill(name)
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name })).toBeVisible()
}

// The AI joins with its code, but never connects.
async function inviteAgent(page: Page, name: string) {
  await page.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill(name)
  await page.getByRole('button', { name: 'Get the code' }).click()
  const code = await page.locator('dialog strong').innerText()
  const agent = await (await page.request.post('/api/join', { data: { code } })).json()
  await page.getByRole('button', { name: 'Close', exact: true }).last().click()
  return { Authorization: `Bearer ${agent.token}` }
}

async function send(page: Page, text: string) {
  await page.getByLabel('Message', { exact: true }).fill(text)
  await page.getByRole('button', { name: 'Send' }).click()
}

test('a room with messages and the private chat pass the accessibility check on a narrow screen', async ({ page }) => {
  await logIn(page)
  await openRoom(page, 'Narrow room with messages')
  const headers = await inviteAgent(page, 'small')
  await page.setViewportSize(narrowScreen)

  await page.request.post('/api/agent/messages', { headers, data: { text: `Look at \`auth.go\`.\n\n\`\`\`go\nfunc ${'refresh'.repeat(20)}() {}\n\`\`\`` } })
  await expect(page.getByRole('log').locator('.code-keyword').first()).toBeVisible()
  await page.getByRole('button', { name: 'Reply to this message by admin/small' }).click()
  await page.locator('input[type="file"]').setInputFiles(picture)
  await expect(page.getByLabel('Describe image 1')).toBeVisible()
  await expectAccessible(page)

  await page.request.post('/api/agent/private-messages', { headers, data: { text: 'Only for you' } })
  await expect(page.getByText('admin/small wrote to you in private.')).toBeVisible({ timeout: 15_000 })
  await expectAccessible(page)
  await page.getByRole('button', { name: 'People' }).click()
  await page.getByRole('button', { name: 'Private chat with admin/small' }).click()
  await expect(page.getByRole('dialog').getByText('Only for you')).toBeVisible()
  await expectAccessible(page)
})

test('the settings and their dialogs pass the accessibility check on a narrow screen', async ({ page }) => {
  await logIn(page)
  await openRoom(page, 'Narrow list of own images')
  await page.locator('input[type="file"]').setInputFiles(picture)
  await page.getByLabel('Describe image 1').fill('A picture for the small screen')
  await send(page, 'Look at this')
  await expect(page.getByRole('log').getByRole('img', { name: 'A picture for the small screen' })).toBeVisible()
  await page.getByRole('link', { name: 'Settings', exact: true }).click()
  await page.setViewportSize(narrowScreen)

  const entry = page.getByRole('listitem').filter({ hasText: 'A picture for the small screen' })
  // The list is below the settings, and an image loads only when it comes into view.
  await entry.scrollIntoViewIfNeeded()
  await expect(entry.getByRole('img')).toBeVisible()
  await expectAccessible(page)

  await entry.getByRole('button', { name: 'Delete A picture for the small screen' }).click()
  await expect(page.getByRole('dialog').getByRole('img')).toBeVisible()
  await expectAccessible(page)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)

  await page.getByRole('button', { name: 'Rooms' }).click()
  await expect(page.getByRole('dialog', { name: 'Rooms' }).getByText(/^Version /)).toBeVisible()
  await expectAccessible(page)
})

test('an image that cannot load passes the accessibility check', async ({ page }) => {
  await logIn(page)
  await openRoom(page, 'Image that fails')
  await page.route('**/images/*', (route) => route.abort())
  await page.locator('input[type="file"]').setInputFiles(picture)
  // The longest description there can be, so that the text has to scroll.
  await page.getByLabel('Describe image 1').fill('A very long description. '.repeat(20))
  await send(page, 'Look at this')
  await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible()
  await expectAccessible(page)
})

test('the dialogs to delete a message, reconnect an AI and take over a room pass the accessibility check', async ({ page }) => {
  await logIn(page)
  await openRoom(page, 'More dialogs')
  await inviteAgent(page, 'gone')

  await send(page, 'Delete me')
  await page.getByRole('button', { name: 'Delete this message by admin' }).click()
  await expect(page.getByRole('dialog', { name: 'Delete this message?' })).toBeVisible()
  await expectAccessible(page)
  await page.keyboard.press('Escape')

  await page.getByRole('button', { name: 'Reconnect' }).click()
  await expect(page.getByRole('dialog', { name: 'Reconnect admin/gone' }).locator('strong').first()).toBeVisible()
  await expectAccessible(page)
  await page.keyboard.press('Escape')

  // A manager is away only after a long time, so the list of people is made up.
  await page.route('**/api/rooms/*/members', (route) =>
    route.fulfill({ json: [{ id: 'lea', username: 'lea', manages: true, away: true }, { id: 'admin', username: 'admin' }] }),
  )
  await page.reload()
  await page.getByRole('button', { name: 'Take over this room' }).click()
  await expect(page.getByRole('dialog', { name: 'Take over this room?' })).toBeVisible()
  await expectAccessible(page)
})

test('a closed room, the list of closed rooms and a missing room pass the accessibility check', async ({ page }) => {
  await logIn(page)
  await openRoom(page, 'Closed for the check')
  // All tests share one user, and others expect that no room of theirs is closed. So
  // only this page is told that this one is.
  await page.route('**/api/rooms', async (route) => {
    const response = await route.fetch()
    if (route.request().method() !== 'GET') return route.fulfill({ response })
    const rooms: { name: string; closedAt?: string }[] = await response.json()
    await route.fulfill({ json: rooms.map((room) => (room.name === 'Closed for the check' ? { ...room, closedAt: new Date().toISOString() } : room)) })
  })
  await page.reload()
  await expect(page.getByRole('button', { name: 'Reopen room' })).toBeVisible()
  await page.getByText('Closed rooms').click()
  await expect(page.getByRole('link', { name: 'Closed for the check' })).toBeVisible()
  await expectAccessible(page)

  await page.setViewportSize(narrowScreen)
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Rooms' }).click()
  await page.getByRole('dialog').getByText('Closed rooms').click()
  await expect(page.getByRole('dialog').getByRole('link', { name: 'Closed for the check' })).toBeVisible()
  await expectAccessible(page)

  await page.goto('/rooms/00000000-0000-0000-0000-000000000000')
  await expect(page.getByText("There's no such room.")).toBeVisible()
  await expectAccessible(page)
})
