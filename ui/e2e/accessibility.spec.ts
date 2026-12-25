import { expect, test, type Page } from '@playwright/test'
import { expectAccessible } from './accessibility'

// Without motion nothing fades or slides in, so a scan never meets it halfway.
test.use({ contextOptions: { reducedMotion: 'reduce' } })

async function logIn(page: Page) {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await expect(page.getByText('Signed in as admin')).toBeVisible()
  await expect(page.getByText(/^Version /)).toBeVisible()
}

const picture = {
  name: 'dialog.png',
  mimeType: 'image/png',
  buffer: Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==', 'base64'),
}

type Check = (page: Page) => Promise<void>
const noCheck: Check = async () => {}

async function openRoom(page: Page, name: string, checkDialog = noCheck) {
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill(name)
  await checkDialog(page)
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name })).toBeVisible()
}

// The dialog is open already. It stays open and shows the code.
async function inviteAgent(page: Page, name: string, checkDialog = noCheck) {
  await page.getByLabel('Name').fill(name)
  await checkDialog(page)
  await page.getByRole('button', { name: 'Get the code' }).click()
  await page.getByText('First time on this machine?').click()
  await checkDialog(page)
  const code = await page.locator('dialog strong').innerText()
  const agent = await (await page.request.post('/api/join', { data: { code } })).json()
  return { Authorization: `Bearer ${agent.token}` }
}

async function openRoomWithAgent(page: Page, roomName: string, agentName: string, checkDialog = noCheck) {
  await logIn(page)
  await openRoom(page, roomName)
  await page.getByRole('button', { name: 'Invite your AI' }).click()
  const headers = await inviteAgent(page, agentName, checkDialog)
  await page.getByRole('button', { name: 'Close', exact: true }).click()
  return headers
}

const longMessage = [
  'The handler in `auth.go` drops the token, see [the docs](https://example.com/docs), @admin.',
  '> The cookie has no path',
  '```go',
  '// It sets the cookie.',
  'func refresh(w http.ResponseWriter) { http.SetCookie(w, &http.Cookie{Name: "token", MaxAge: 60}) }',
  '```',
  '# What to do',
  '- [x] find the cause, @admin',
  '- [ ] ~~wait~~ fix it',
  '',
  '---',
  '',
  '| Test | Result | Where |',
  '|---|:---:|---:|',
  '| login | **passes** | [the docs](https://example.com/docs) |',
  `| logout | fails | ${'a_very_long_name_'.repeat(12)} |`,
].join('\n')

// Each part of the app has a test of its own, because the scans of all of them
// together take longer than one test may.
test('the login, a room, the search and the settings pass the accessibility check', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Log in' })).toBeVisible()
  await expectAccessible(page)

  await logIn(page)
  await openRoom(page, 'Accessible room', expectAccessible)
  await expect(page.getByRole('log')).toContainText('Nothing here yet')
  await expectAccessible(page)

  await page.getByRole('button', { name: 'Rename' }).click()
  await expect(page.getByRole('dialog', { name: 'Rename this room' })).toBeVisible()
  await expectAccessible(page)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)

  await page.getByRole('button', { name: 'Delete room' }).click()
  const deletion = page.getByRole('dialog', { name: 'Delete this room?' })
  await deletion.getByLabel('To delete the room, type its name').fill('another room')
  await deletion.getByRole('button', { name: 'Delete room' }).click()
  await expect(deletion.getByRole('alert')).toBeVisible()
  await expectAccessible(page)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)

  // The thread has to scroll before the keyboard needs a way to scroll it.
  const message = page.getByLabel('Message', { exact: true })
  await message.fill(Array.from({ length: 60 }, (_, line) => `Line ${line + 1}`).join('\n'))
  await message.press('Enter')
  await expect(page.getByRole('log')).toContainText('Line 60')
  await expectAccessible(page)

  await page.getByRole('button', { name: 'Find a room' }).click()
  await expect(page.getByRole('dialog').getByRole('option').first()).toBeVisible()
  await expectAccessible(page)
  await page.keyboard.press('Escape')

  await page.getByRole('button', { name: 'Search messages' }).click()
  await page.getByLabel('Part of the message').fill('line 60')
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Search', exact: true }).click()
  await expect(page.getByRole('dialog').getByRole('link').first()).toContainText('Line 60')
  await expectAccessible(page)
  await page.getByRole('dialog').getByRole('link').first().click()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByRole('article').first()).toBeFocused()

  await page.getByRole('link', { name: 'Settings' }).click()
  await expect(page.getByRole('radio', { name: 'Ask me first' })).toBeVisible()
  await expectAccessible(page)
})

test('your images in the settings pass the accessibility check', async ({ page }) => {
  await logIn(page)
  await openRoom(page, 'Accessible images')
  await page.locator('input[type="file"]').setInputFiles(picture)
  await page.getByLabel('Describe image 1').fill('The accessible picture')
  await page.getByLabel('Message', { exact: true }).fill('Look at this')
  await page.getByRole('button', { name: 'Send' }).click()
  await expect(page.getByRole('log').getByRole('img', { name: 'The accessible picture' })).toBeVisible()

  await page.getByRole('link', { name: 'Settings' }).click()
  const entry = page.getByRole('listitem').filter({ hasText: 'The accessible picture' })
  // The list is below the settings, and an image loads only when it comes into view.
  await entry.scrollIntoViewIfNeeded()
  await expect(entry.getByRole('img', { name: 'The accessible picture' })).toBeVisible()
  await expect(entry).toContainText('In Accessible images')
  await expectAccessible(page)

  const dialog = page.getByRole('dialog', { name: 'Delete this image and its message?' })
  await entry.getByRole('button', { name: 'Delete The accessible picture' }).press('Enter')
  await expect(dialog.getByRole('img', { name: 'The accessible picture' })).toBeVisible()
  await expectAccessible(page)
  await dialog.getByRole('button', { name: 'Delete' }).press('Enter')
  await expect(dialog).toHaveCount(0)
  await expect(entry).toHaveCount(0)
  await expect(page.getByRole('heading', { name: 'Your images' })).toBeFocused()

  await page.getByRole('link', { name: 'Accessible images' }).click()
  await expect(page.getByRole('log')).toContainText('This message was deleted.')
})

test('the people in a room pass the accessibility check', async ({ page }) => {
  await logIn(page)
  await openRoom(page, 'Accessible people')
  await page.getByRole('button', { name: 'Invite someone' }).click()
  await page.getByLabel('Username').fill('sam')
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Invite', exact: true }).click()
  // Only admin has logged in here.
  await expect(page.getByText('Nobody called sam has used ailink yet.')).toBeVisible()
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Invite sam anyway' }).click()
  await page.getByRole('button', { name: 'Hand over this room' }).click()
  await expect(page.getByLabel('Who manages the room from now on')).toBeVisible()
  await expectAccessible(page)
  await page.keyboard.press('Escape')
  await page.getByRole('button', { name: 'Remove sam' }).click()
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Remove', exact: true }).click()
  await expect(page.getByRole('log')).toContainText('sam left')
  await expect(page.getByRole('dialog')).toHaveCount(0)
})

test('suggested people pass the accessibility check, and the keyboard is enough to pick one', async ({ page }) => {
  await logIn(page)
  await openRoom(page, 'Shared with friends')
  // The list has to scroll before axe can say whether the keyboard gets there.
  const friends = Array.from({ length: 12 }, (_, index) => `friend-${index + 10}`)
  for (const friend of friends) {
    await page.getByRole('button', { name: 'Invite someone' }).click()
    await page.getByLabel('Username').fill(friend)
    await page.getByRole('button', { name: 'Invite', exact: true }).click()
    await page.getByRole('button', { name: `Invite ${friend} anyway` }).click()
    await expect(page.getByRole('dialog')).toHaveCount(0)
  }

  await openRoom(page, 'Accessible suggestions')
  const invite = page.getByRole('button', { name: 'Invite someone' })
  const dialog = page.getByRole('dialog', { name: 'Invite someone' })
  const field = page.getByRole('combobox', { name: 'Username' })
  const names = page.getByRole('listbox', { name: 'Suggested people' })
  await invite.press('Enter')
  await expect(field).toBeFocused()
  await expect(names).toBeHidden()
  await page.keyboard.type('friend')
  await expect(names.getByRole('option')).toHaveCount(friends.length)
  await expectAccessible(page)

  await page.keyboard.press('ArrowUp')
  await expect(names.getByRole('option', { selected: true })).toHaveText('friend-21')
  await expect(names.getByRole('option', { selected: true })).toBeInViewport()
  await expectAccessible(page)
  await page.screenshot({ path: 'test-results/suggested-people.png' })

  await page.keyboard.press('Escape')
  await expect(names).toBeHidden()
  await expect(dialog).toBeVisible()
  await expect(field).toHaveValue('friend')
  await page.keyboard.press('ArrowDown')
  await page.keyboard.press('Enter')
  await expect(field).toHaveValue('friend-10')
  await expect(field).toBeFocused()
  await expect(page.getByRole('log')).not.toContainText('friend-10 joined')

  // Nobody with that name has logged in, so the page still asks.
  await page.keyboard.press('Enter')
  await page.getByRole('button', { name: 'Invite friend-10 anyway' }).press('Enter')
  await expect(page.getByRole('log')).toContainText('friend-10 joined')
  await expect(invite).toBeFocused()

  await page.keyboard.press('Enter')
  await page.keyboard.type('friend-1')
  await expect(names.getByRole('option')).toHaveCount(9)
  await expect(names).not.toContainText('friend-10')
  await page.keyboard.press('Escape')
  await page.keyboard.press('Escape')
  await expect(dialog).toHaveCount(0)
})

test('the messages of an AI pass the accessibility check', async ({ page }) => {
  const headers = await openRoomWithAgent(page, 'Accessible messages', 'wide', expectAccessible)
  await page.request.post('/api/agent/messages', { headers, data: { text: longMessage } })
  // The colours of the code load after the text.
  await expect(page.getByRole('log').locator('.code-keyword').first()).toBeVisible()
  await expect(page.getByLabel('When other people mention your AIs here')).toBeVisible()
  await expectAccessible(page)

  await page.request.post('/api/agent/messages', { headers, data: { text: 'Which way?', choices: ['Retry', 'Give up'] } })
  await expect(page.getByRole('button', { name: 'Retry' })).toBeVisible()
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Retry' }).click()
  await expect(page.getByRole('log')).toContainText('admin chose Retry')
  await expectAccessible(page)

  await page.getByLabel('Message', { exact: true }).pressSequentially('@admin')
  await expect(page.getByRole('listbox', { name: 'AIs in this room' })).toBeVisible()
  await expectAccessible(page)
})

test('a private chat passes the accessibility check', async ({ page }) => {
  const headers = await openRoomWithAgent(page, 'Accessible private chat', 'wide')
  await page.request.post('/api/agent/private-messages', { headers, data: { text: `Only for you\n\n${longMessage}` } })
  await expect(page.getByText('1 new', { exact: true })).toBeVisible({ timeout: 15_000 })
  await expect(page.getByText('admin/wide wrote to you in private.')).toBeVisible()
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Private chat with admin/wide' }).click()
  await expect(page.getByRole('dialog').getByText('Only for you')).toBeVisible()
  await expect(page.getByRole('dialog').getByRole('table')).toBeVisible()
  await expect(page.getByRole('dialog').locator('.code-keyword').first()).toBeVisible()
  await expectAccessible(page)
  await page.getByRole('dialog').getByRole('button', { name: 'Delete this message by admin/wide' }).press('Enter')
  await expect(page.getByRole('dialog', { name: 'Delete this message?' })).toBeVisible()
  await expectAccessible(page)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog', { name: 'Delete this message?' })).toHaveCount(0)
  await expect(page.getByRole('dialog').getByText('Only for you')).toBeVisible()

  const call = { tool: 'Bash', description: 'List the files', arguments: '{ "command": "ls -la" }', argumentsComplete: true }
  await page.request.post('/api/agent/permission-requests', { headers, data: call })
  await expect(page.getByRole('dialog').getByRole('region', { name: 'Waiting for you' })).toContainText('ls -la')
  // The buttons take no click right after they came.
  await expect(page.getByRole('dialog').getByRole('button', { name: 'Allow once' })).toHaveAttribute('aria-disabled', 'false')
  await expectAccessible(page)
  // All tests share one user, and others count what waits for it.
  await page.getByRole('dialog').getByRole('button', { name: 'Deny' }).click()
  await expect(page.getByRole('region', { name: 'Waiting for you', includeHidden: true })).toHaveCount(0)
})

test('a command to allow passes the accessibility check', async ({ page }) => {
  const headers = await openRoomWithAgent(page, 'Accessible command', 'wide')
  const call = { tool: 'Bash', description: 'List the files', arguments: '{ "command": "ls -la" }', argumentsComplete: true }
  const { id } = await (await page.request.post('/api/agent/permission-requests', { headers, data: call })).json()
  await expect(page.getByRole('region', { name: 'Waiting for you' })).toContainText('ls -la')
  // The buttons take no click right after they came.
  await expect(page.getByRole('button', { name: 'Allow once' })).toHaveAttribute('aria-disabled', 'false')
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Allow once' }).click()
  await expect(page.getByRole('region', { name: 'Waiting for you' })).toBeHidden()
  const verdict = await page.request.get(`/api/agent/permission-requests/${id}/verdict`, { headers })
  expect(await verdict.json()).toEqual({ verdict: 'allow' })
})

test('a narrow screen passes the accessibility check', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 800 })
  await page.goto('/')
  await expect(page.getByRole('button', { name: 'Log in' })).toBeVisible()
  await expectAccessible(page)

  await logIn(page)
  await expectAccessible(page)
  await openRoom(page, 'Accessible on a narrow screen', expectAccessible)
  await expect(page.getByRole('log')).toContainText('Nothing here yet')
  await expectAccessible(page)

  await page.getByRole('button', { name: 'Rooms' }).click()
  await expect(page.getByRole('dialog', { name: 'Rooms' }).getByText(/^Version /)).toBeVisible()
  await expectAccessible(page)
  await page.keyboard.press('Escape')

  const agents = page.getByRole('dialog', { name: 'In this room' })
  await page.getByRole('button', { name: 'People' }).click()
  await agents.getByRole('button', { name: 'Invite your AI' }).click()
  await inviteAgent(page, 'narrow', expectAccessible)
  await page.getByRole('button', { name: 'Close', exact: true }).last().click()
  await expect(agents.getByText('admin/narrow')).toBeVisible()
  await expect(agents.getByLabel('When other people mention your AIs here')).toBeVisible()
  await expectAccessible(page)
})
