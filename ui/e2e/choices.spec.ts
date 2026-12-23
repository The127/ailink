import { expect, test } from '@playwright/test'

test('you answer your AI with the keyboard, and another open page shows what you chose', async ({ page, context }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('Which way to go')
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name: 'Which way to go' })).toBeVisible()

  await page.getByRole('button', { name: 'Invite your AI' }).click()
  await page.getByLabel('Name').fill('chooser')
  await page.getByRole('button', { name: 'Get the code' }).click()
  const code = await page.locator('dialog strong').innerText()
  const agent = await (await page.request.post('/api/join', { data: { code } })).json()
  const headers = { Authorization: `Bearer ${agent.token}` }
  await page.getByRole('button', { name: 'Close', exact: true }).click()

  const longest = 'Raise the limit for everyone who has ever logged in, at once'
  await page.request.post('/api/agent/messages', { headers, data: { text: 'Which way?', choices: ['Retry the login', longest] } })
  const choices = page.getByRole('group', { name: 'admin/chooser lets you choose Which way?' })
  await expect(choices.getByRole('button')).toHaveText(['Retry the login', longest])
  for (const colorScheme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme })
    await page.screenshot({ path: `test-results/choices-${colorScheme}.png` })
  }

  const otherPage = await context.newPage()
  await otherPage.goto(page.url())
  await expect(otherPage.getByRole('log')).toContainText('Which way?')

  await choices.getByRole('button', { name: 'Retry the login' }).focus()
  await page.keyboard.press('Tab')
  await page.keyboard.press('Enter')

  await expect(page.getByRole('article').first()).toContainText(`admin chose ${longest}`)
  await expect(page.locator('[data-choices]')).toBeFocused()
  await expect(choices).toBeHidden()
  await expect(otherPage.getByRole('article').first()).toContainText(`admin chose ${longest}`)
  await page.screenshot({ path: 'test-results/choice-made.png' })

  const [answer] = await (await page.request.get('/api/agent/messages', { headers })).json()
  expect(answer).toMatchObject({ author: 'admin', answer: { choice: longest, question: 'Which way?' } })
})
