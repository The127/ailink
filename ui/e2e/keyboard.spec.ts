import { expect, test, type Locator, type Page } from '@playwright/test'

async function tabTo(page: Page, target: Locator) {
  await expect(target).toBeVisible()
  for (let presses = 0; presses < 40; presses++) {
    await page.keyboard.press('Tab')
    if (await target.evaluate((element) => element === document.activeElement)) return
  }
  throw new Error(`Tab doesn't reach ${target}`)
}

test('the keyboard is enough to log in, open a room, write in it and invite your AI', async ({ page }) => {
  await page.goto('/')
  await tabTo(page, page.getByRole('button', { name: 'Log in' }))
  await page.keyboard.press('Enter')
  await tabTo(page, page.getByLabel('Username'))
  await page.keyboard.type('admin')
  await tabTo(page, page.getByLabel('Password'))
  await page.keyboard.type('admin')
  await page.keyboard.press('Enter')

  const newRoom = page.getByRole('button', { name: 'New room' })
  const roomName = page.getByLabel("What's the problem?")
  await tabTo(page, newRoom)
  await page.keyboard.press('Enter')
  await expect(roomName).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(newRoom).toBeFocused()

  await page.keyboard.press('Enter')
  await expect(roomName).toBeFocused()
  await page.keyboard.type('Only with the keyboard')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { name: 'Only with the keyboard' })).toBeVisible()
  await expect(newRoom).toBeFocused()

  const message = page.getByLabel('Message', { exact: true })
  await tabTo(page, message)
  await page.keyboard.type('Nobody touched the mouse')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('log')).toContainText('Nobody touched the mouse')
  await expect(message).toBeFocused()

  const invite = page.getByRole('button', { name: 'Invite your AI' })
  await tabTo(page, invite)
  await page.keyboard.press('Enter')
  await expect(page.getByLabel('Name')).toBeFocused()
  await page.keyboard.type('keyboard')
  await page.keyboard.press('Enter')
  // The form is gone, so the focus moves to what a screen reader has to read next.
  await expect(page.getByText('Join ailink with the code')).toBeFocused()
  await tabTo(page, page.getByRole('button', { name: 'Close', exact: true }))
  await page.keyboard.press('Enter')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(invite).toBeFocused()
})

test('on a narrow screen the focus goes back to the button that opened a panel', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 800 })
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('With the keyboard on a narrow screen')
  await page.getByRole('button', { name: 'Open room' }).click()

  const openAgents = page.getByRole('button', { name: 'People' })
  const invite = page.getByRole('button', { name: 'Invite your AI' })
  await tabTo(page, openAgents)
  await page.keyboard.press('Enter')
  await tabTo(page, invite)
  await page.keyboard.press('Enter')
  await expect(page.getByLabel('Name')).toBeFocused()

  await page.keyboard.press('Escape')
  await expect(invite).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(openAgents).toBeFocused()
})
