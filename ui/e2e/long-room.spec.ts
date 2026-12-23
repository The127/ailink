import { expect, test } from '@playwright/test'
import { expectAccessible } from './accessibility'

test('a long room opens at its end, and the older messages load when you scroll up', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  page.on('console', (message) => message.type() === 'error' && errors.push(message.text()))

  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill('A long story')
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name: 'A long story' })).toBeVisible()

  // The event that admin joined is the first of 151.
  const sent = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith('/messages'))
  await page.getByLabel('Message', { exact: true }).fill('Message 1.')
  await page.getByLabel('Message', { exact: true }).press('Enter')
  const first = await sent
  const authorization = (await first.allHeaders()).authorization
  await expect(page.getByRole('log')).toContainText('Message 1.')
  // The page sends the others itself, because a request from the test takes much longer.
  await page.evaluate(
    async ({ url, authorization }) => {
      for (let number = 2; number <= 150; number++) {
        const answer = await fetch(url, { method: 'POST', headers: { authorization, 'Content-Type': 'application/json' }, body: JSON.stringify({ text: `Message ${number}.` }) })
        if (!answer.ok) throw new Error(await answer.text())
      }
    },
    { url: first.url(), authorization },
  )

  await page.reload()
  const log = page.getByRole('log')
  const messages = log.getByRole('article')
  await expect(messages).toHaveCount(100)
  await expect(messages.last()).toContainText('Message 150.')
  await expect(messages.last()).toBeInViewport()
  await expect(log.getByRole('button', { name: 'Load older messages' })).toHaveCount(1)
  await expectAccessible(page)

  // What was on top stays where it was.
  const oldest = log.getByText('Message 51.', { exact: true })
  const before = await oldest.evaluate((text) => {
    text.closest('[role="log"]')!.scrollTop = 0
    return text.getBoundingClientRect().y
  })
  await expect(messages).toHaveCount(150)
  const after = await oldest.evaluate((text) => text.getBoundingClientRect().y)
  expect(Math.abs(after - before)).toBeLessThan(2)
  await expect(page.getByRole('button', { name: 'New messages' })).toHaveCount(0)
  await page.screenshot({ path: 'test-results/long-room.png' })

  await expect(page.getByRole('button', { name: 'Load older messages' })).toHaveCount(0)
  await expect(log.locator('[data-event]')).toContainText('admin joined')
  await expect(page.getByText('This is the start of the room.')).toHaveCount(1)
  expect(errors).toEqual([])
})
