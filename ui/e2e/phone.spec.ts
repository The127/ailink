import { expect, test } from '@playwright/test'

test.use({ viewport: { width: 390, height: 800 } })

test('on a phone the conversation fills the screen, and the panels open over it', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  page.on('console', (message) => message.type() === 'error' && errors.push(message.text()))
  const rooms = page.getByRole('dialog', { name: 'Rooms' })
  const agents = page.getByRole('dialog', { name: 'In this room' })

  // Without a room, the rooms are what you see.
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('The first problem on a phone')
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name: 'The first problem on a phone' })).toBeVisible()
  await expect(page.getByRole('navigation', { name: 'Rooms' })).toBeHidden()
  expect((await page.getByRole('main').boundingBox())?.height).toBe(800)
  await page.screenshot({ path: 'test-results/phone-room.png' })

  // Opening another room closes the panel.
  await page.getByRole('button', { name: 'Rooms' }).click()
  await page.screenshot({ path: 'test-results/phone-rooms.png', animations: 'disabled' })
  await rooms.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('The second problem on a phone')
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name: 'The second problem on a phone' })).toBeVisible()
  await expect(rooms).toBeHidden()

  // A dialog inside a panel closes on its own.
  await page.getByRole('button', { name: 'People' }).click()
  await agents.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill('api')
  await page.screenshot({ path: 'test-results/phone-invite.png', animations: 'disabled' })
  await page.keyboard.press('Escape')
  await expect(page.getByLabel('Name')).toBeHidden()
  await expect(agents).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(agents).toBeHidden()

  await page.getByRole('button', { name: 'People' }).click()
  await page.mouse.click(10, 400)
  await expect(agents).toBeHidden()

  // The back button closes what is open, one at a time, and stays in the room.
  await page.getByRole('button', { name: 'People' }).click()
  await agents.getByRole('button', { name: 'Invite your AI' }).click()
  await expect(page.getByLabel('Name')).toBeVisible()
  await page.goBack()
  await expect(page.getByLabel('Name')).toBeHidden()
  await expect(agents).toBeVisible()
  await page.goBack()
  await expect(agents).toBeHidden()
  await expect(page.getByRole('heading', { name: 'The second problem on a phone' })).toBeVisible()

  // The settings take the place of the conversation, and the rooms still open over them.
  await page.getByRole('button', { name: 'Rooms' }).click()
  await rooms.getByRole('link', { name: 'Settings' }).click()
  await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible()
  await expect(rooms).toBeHidden()
  await page.screenshot({ path: 'test-results/phone-settings.png' })
  await page.getByRole('button', { name: 'Rooms' }).click()
  await rooms.getByRole('link', { name: 'The second problem on a phone' }).click()
  await expect(page.getByRole('heading', { name: 'The second problem on a phone' })).toBeVisible()

  // A link to a dialog opens it on top of the drawer that it belongs to.
  await page.goto(`${page.url()}?dialog=invite`)
  await page.getByLabel('Name').fill('api')
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390)
  expect(errors).toEqual([])
})

test('Ctrl+K opens a room by a part of its name', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  for (const name of ['Search finds this', 'Another problem with a name that is too long for the column']) {
    await page.getByRole('button', { name: 'New room' }).click()
    await page.getByLabel("What's the problem?").fill(name)
    await page.getByRole('button', { name: 'Open room' }).click()
    await expect(page.getByRole('heading', { name })).toBeVisible()
  }

  // A long name must not push the buttons out of the column.
  const button = await page.getByRole('button', { name: 'New room' }).boundingBox()
  expect(button!.x + button!.width).toBeLessThan(248)

  await page.keyboard.press('Control+k')
  await page.keyboard.type('finds')
  await expect(page.getByRole('dialog').getByRole('option')).toHaveCount(1)
  await page.screenshot({ path: 'test-results/find-room.png' })
  await page.keyboard.press('Enter')

  await expect(page.getByRole('heading', { name: 'Search finds this' })).toBeVisible()
  await expect(page.getByRole('dialog')).toBeHidden()
})
