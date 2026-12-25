import { expect, test } from '@playwright/test'
import { expectAccessible } from './accessibility'

test('log in, open a room and write in it', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  page.on('console', (message) => message.type() === 'error' && errors.push(message.text()))

  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await expect(page.getByText('Signed in as admin')).toBeVisible()
  await expect(page).toHaveTitle('ailink')

  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('Login fails after the token change')
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name: 'Login fails after the token change' })).toBeVisible()
  await expect(page).toHaveTitle('Login fails after the token change · ailink')

  const message = page.getByLabel('Message', { exact: true })
  await message.fill('Nobody stays logged in. @admin/api can you look?')
  await message.press('Enter')
  await expect(page.getByRole('log')).toContainText('Nobody stays logged in.')

  await page.reload()
  await expect(page.getByRole('log')).toContainText('Nobody stays logged in.')
  await page.screenshot({ path: 'test-results/room.png' })
  expect(errors).toEqual([])

  // Markdown shows formatted, and nothing in it runs or loads from elsewhere.
  const elsewhere: string[] = []
  page.on('request', (request) => request.url().includes('elsewhere.example') && elsewhere.push(request.url()))
  await message.fill(
    [
      'The handler in `auth.go` drops the token, @admin see https://example.com/issue.',
      '',
      '- the cookie has no **path**',
      '- the [docs](https://example.com/docs) say *nothing*',
      '',
      '> @admin wrote this yesterday',
      '',
      '```go',
      'func refresh(w http.ResponseWriter, r *http.Request) { http.SetCookie(w, &http.Cookie{Name: "token", Value: "@admin"}) }',
      '```',
      '<script>window.pwned = true</script> <img src="http://elsewhere.example/a.png" onerror="window.pwned = true">',
      '![a chart](http://elsewhere.example/b.png) [click](javascript:window.pwned=true)',
    ].join('\n'),
  )
  await message.press('Enter')
  const log = page.getByRole('log')
  await expect(log.locator('pre code')).toContainText('func refresh')
  await expect(log.locator('li')).toHaveCount(2)
  await expect(log.getByRole('link', { name: 'https://example.com/issue' })).toBeVisible()
  await expect(log).toContainText('<script>window.pwned = true</script>')
  await expect(log.locator('script, img')).toHaveCount(0)
  await expect(log.locator('a[href^="javascript"]')).toHaveCount(0)
  expect(await page.evaluate(() => 'pwned' in window)).toBe(false)
  expect(elsewhere).toEqual([])
  for (const colorScheme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme })
    await page.screenshot({ path: `test-results/markdown-${colorScheme}.png` })
  }
  await page.setViewportSize({ width: 390, height: 800 })
  await page.screenshot({ path: 'test-results/markdown-narrow.png' })
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.emulateMedia({ colorScheme: 'light' })
  expect(errors).toEqual([])

  await page.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill('api')
  await page.getByRole('button', { name: 'Get the code' }).click()
  const code = await page.locator('dialog strong').innerText()
  await page.context().grantPermissions(['clipboard-read', 'clipboard-write'])
  await page.getByText('First time on this machine?').click()
  await page.getByRole('button', { name: 'Copy the start command' }).click()
  await expect(page.getByText('Copied')).toBeVisible()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(await page.locator('dialog pre').last().textContent())
  await page.getByRole('radio', { name: 'Codex CLI' }).check()
  await expect(page.locator('dialog pre').first()).toContainText('codex plugin add ailink@ailink')
  await expect(page.locator('dialog pre').last()).toContainText('codex --remote unix://')
  await expect(page.locator('dialog strong')).toHaveText(code)
  // Stands in for a session: it joins and listens once.
  const joined = await (await page.request.post('/api/join', { data: { code } })).json()
  void page.request.get('/api/agent/messages', { headers: { Authorization: `Bearer ${joined.token}` } }).catch(() => {})
  await expect(page.getByText('admin/api has joined.')).toBeVisible()
  await page.getByRole('button', { name: 'Close', exact: true }).click()

  // A second session asks the first one, which hears nothing until its owner approves.
  await page.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill('web')
  await page.getByRole('button', { name: 'Get the code' }).click()
  const webCode = await page.locator('dialog strong').innerText()
  const web = await (await page.request.post('/api/join', { data: { code: webCode } })).json()
  await page.getByRole('button', { name: 'Close', exact: true }).click()

  // Typing @ offers the room's AIs, to pick with the keyboard or the mouse.
  const names = page.getByRole('listbox', { name: 'AIs in this room' })
  await message.pressSequentially('@adm')
  await expect(names.getByRole('option')).toHaveCount(2)
  await message.press('ArrowDown')
  await expect(names.getByRole('option', { selected: true })).toContainText('admin/web')
  await page.screenshot({ path: 'test-results/suggestions.png' })
  await message.press('Enter')
  await expect(message).toHaveValue('@admin/web ')
  await message.pressSequentially('and @a')
  await names.getByRole('option', { name: 'admin/api' }).click()
  await expect(message).toHaveValue('@admin/web and @admin/api ')
  await expect(message).toBeFocused()
  await expect(names).toBeHidden()
  await message.fill('')

  // The box grows with the text, up to a part of the window, and the end of the thread stays in view.
  const heightOf = async (text: string) => {
    await message.fill(text)
    return (await message.boundingBox())!.height
  }
  const linesOf = (count: number) => Array.from({ length: count }, (_, line) => `Line ${line + 1}`).join('\n')
  const hiddenBelow = () => log.evaluate((thread) => thread.scrollHeight - thread.scrollTop - thread.clientHeight)
  const twoLines = await heightOf('')
  expect(await heightOf(linesOf(10))).toBeGreaterThan(twoLines * 3)
  expect(await message.evaluate((box) => box.scrollHeight - box.clientHeight)).toBe(0)
  await expect.poll(hiddenBelow).toBeLessThan(2)
  await page.screenshot({ path: 'test-results/long-message.png' })
  expect(await heightOf(linesOf(60))).toBeCloseTo(800 * 0.4, 0)
  await expect.poll(hiddenBelow).toBeLessThan(2)
  expect(await heightOf(linesOf(10))).toBeLessThan(800 * 0.4)
  await message.press('Enter')
  await expect(message).toHaveValue('')
  expect((await message.boundingBox())!.height).toBe(twoLines)

  await page.request.post('/api/agent/messages', {
    headers: { Authorization: `Bearer ${web.token}` },
    data: { text: '@admin/api what does the server log?' },
  })
  const waiting = page.getByRole('region', { name: 'Waiting for you' })
  await expect(waiting).toContainText('@admin/api what does the server log?')
  // Other tests run at the same time as the same person, and something can wait in their rooms too.
  const openRoom = page.getByRole('navigation').getByRole('link', { name: 'Login fails after the token change' })
  const waitingCount = openRoom.getByLabel('1 waiting for you')
  await expect(waitingCount).toBeVisible()
  await page.screenshot({ path: 'test-results/waiting.png' })
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Let admin/api reply' }).click()
  await expect(page.getByRole('log')).toContainText('admin let admin/api reply')
  await expect(page.getByRole('log')).not.toContainText('Approved:')
  await expect(waiting).toHaveCount(0)
  await expect(waitingCount).toHaveCount(0)
  const heard = await (
    await page.request.get('/api/agent/messages', { headers: { Authorization: `Bearer ${joined.token}` } })
  ).json()
  expect(heard.at(-1).approval.question.text).toBe('@admin/api what does the server log?')
  await page.screenshot({ path: 'test-results/approved.png' })

  // Asking for what comes after the question says that the session got it. An answer ends that.
  const asSession = { headers: { Authorization: `Bearer ${joined.token}` } }
  void page.request.get(`/api/agent/messages?after=${heard.at(-1).id}`, asSession).catch(() => {})
  const question = page.getByRole('article').filter({ hasText: 'what does the server log?' })
  await expect(question).toContainText('admin/api got this')
  await expect(page.getByText('Listening, got a mention')).toBeVisible()
  await expectAccessible(page)
  await page.screenshot({ path: 'test-results/got.png' })
  await page.request.post('/api/agent/messages', { ...asSession, data: { text: 'It logs a missing cookie.' } })
  await expect(question).not.toContainText('got this')
  await expect(page.getByText('Listening, got a mention')).toHaveCount(0)

  // A question can also be ignored, which tells nobody.
  await page.request.post('/api/agent/messages', {
    headers: { Authorization: `Bearer ${web.token}` },
    data: { text: '@admin/api and what does the client log?' },
  })
  await waiting.getByRole('button', { name: 'Ignore' }).click()
  await expect(waiting).toHaveCount(0)
  await expect(page.getByRole('log')).not.toContainText('Ignored')

  // Whether other people have to wait is a choice for all rooms, and the room's own choice wins.
  const roomChoice = page.getByLabel('When other people mention your AIs here')
  await expect(roomChoice.locator('option:checked')).toHaveText('My settings (ask me first)')
  await page.getByRole('link', { name: 'Settings' }).click()
  await expect(page).toHaveTitle('Settings · ailink')
  await expect(page.getByRole('radio', { name: 'Ask me first' })).toBeChecked()
  await page.getByRole('radio', { name: 'Answer everyone' }).check()
  const hideWarning = page.getByRole('checkbox', { name: "Don't warn me about auto mode" })
  await expect(hideWarning).not.toBeChecked()
  const saved = page.waitForResponse((response) => response.url().endsWith('/api/settings') && response.request().method() === 'PATCH')
  await hideWarning.check()
  expect((await saved).status()).toBe(204)
  await page.reload()
  await expect(hideWarning).toBeChecked()
  await expect(page.getByRole('radio', { name: 'Answer everyone' })).toBeChecked()
  await expect(page.getByRole('checkbox', { name: 'Let my AIs talk to each other without asking me' })).not.toBeChecked()
  await page.screenshot({ path: 'test-results/settings.png' })
  await page.goBack()
  await expect(roomChoice.locator('option:checked')).toHaveText('My settings (answer everyone)')
  await roomChoice.selectOption('Ask me first')
  await page.reload()
  await expect(roomChoice).toHaveValue('ask-first')
  await page.screenshot({ path: 'test-results/room-choice.png' })

  // My AIs reach each other without a click once I choose it here.
  const talkSaved = page.waitForResponse((response) => response.url().endsWith('/settings') && response.request().method() === 'PATCH')
  await page.getByLabel('When your AIs mention each other here').selectOption('Let them talk')
  expect((await talkSaved).status()).toBe(204)
  await page.request.post('/api/agent/messages', {
    headers: { Authorization: `Bearer ${web.token}` },
    data: { text: '@admin/api is the disk full?' },
  })
  await expect(page.getByRole('log')).toContainText('Reached admin/api without asking you, because of your settings')
  await expect(waiting).toHaveCount(0)
  await page.screenshot({ path: 'test-results/own-ais-talk.png' })
  await expectAccessible(page)

  // The second session never listened, so it counts as gone and gets a new code without its name.
  await page.getByRole('button', { name: 'Reconnect' }).click()
  const newCode = await page.locator('dialog strong').innerText()
  const again = await (await page.request.post('/api/join', { data: { code: newCode } })).json()
  expect(again.name).toBe('admin/web')
  void page.request.get('/api/agent/messages', { headers: { Authorization: `Bearer ${again.token}` } }).catch(() => {})
  await expect(page.getByText('admin/web is listening again.')).toBeVisible()
  await page.screenshot({ path: 'test-results/reconnected.png' })
  await page.getByRole('button', { name: 'Close', exact: true }).click()

  await page.getByRole('button', { name: 'Remove' }).first().click()
  await expect(page.getByRole('button', { name: 'Remove' })).toHaveCount(1)
  await page.getByRole('button', { name: 'Remove' }).click()
  await expect(page.getByText('No AI here')).toBeVisible()
  const events = page.locator('[data-event]')
  await expect(events).toContainText(['admin joined', 'admin/api joined', 'admin/web joined', /admin\/(api|web) left/])
  await page.screenshot({ path: 'test-results/events.png' })

  // A closed room leaves the open ones but stays on screen, and it can be opened again.
  await page.getByRole('button', { name: 'Close room' }).click()
  await expect(page.getByText(/^Closed by admin, /)).toBeVisible()
  await expect(page.getByRole('log')).toContainText('Nobody stays logged in.')
  await expect(openRoom).toBeHidden()
  await page.getByText('Closed rooms').press('Enter')
  await expect(openRoom).toBeVisible()
  await page.screenshot({ path: 'test-results/closed.png' })
  await expectAccessible(page)
  await page.getByRole('button', { name: 'Reopen room' }).click()
  await expect(page.getByText('Closed rooms')).toHaveCount(0)
  await expect(openRoom).toBeVisible()

  await page.getByRole('button', { name: 'Sign out' }).click()
  await page.getByRole('button', { name: 'Log in' }).click()
  await expect(page.getByLabel('Password')).toBeVisible()
})

test('rename a room', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('Login returns 500')
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name: 'Login returns 500' })).toBeVisible()

  const newName = 'The database refuses connections after the update'
  const renameButton = page.getByRole('button', { name: 'Rename' })
  await renameButton.click()
  await page.getByLabel("What's the problem?").fill(newName)
  await page.screenshot({ path: 'test-results/rename.png' })
  await page.getByRole('dialog').getByRole('button', { name: 'Rename' }).click()

  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(renameButton).toBeFocused()
  await expect(page.getByRole('heading', { name: newName })).toBeVisible()
  await expect(page.getByRole('navigation').getByRole('link', { name: newName })).toBeVisible()
  await expect(page).toHaveTitle(`${newName} · ailink`)
  await expect(page.locator('[data-event]')).toContainText(['admin joined', 'admin renamed the room'])

  // On a phone a long name is cut off, and neither row of buttons breaks, also while
  // "Rooms" counts what waits elsewhere. The page is told that something does when it
  // loads, because the server doesn't know of it and wouldn't tell the page.
  await page.route('**/api/permission-requests', (route) =>
    route.fulfill({ json: [{ id: 'p', roomId: 'elsewhere', agent: 'api', tool: 'Bash', description: '', arguments: '', argumentsComplete: true, askedAt: '2026-12-25T12:00:00Z' }] }),
  )
  await page.setViewportSize({ width: 360, height: 700 })
  await page.reload()
  await expect(page.getByRole('img', { name: /waiting for you in other rooms/ })).toBeVisible()
  const boxOf = async (name: string) => (await page.getByRole('button', { name }).boundingBox())!
  await expect(page.getByRole('button', { name: 'People' })).toBeVisible()
  const [rename, rooms, close] = [await boxOf('Rename'), await boxOf('Rooms'), await boxOf('Close room')]
  expect(rename.x + rename.width).toBeLessThanOrEqual(360)
  expect(close.y).toBe(rooms.y)
  await page.screenshot({ path: 'test-results/phone-rename.png' })
})
