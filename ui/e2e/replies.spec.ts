import { expect, test, type Page } from '@playwright/test'
import { expectAccessible } from './accessibility'

async function openRoom(page: Page, name: string) {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in' }).click()
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password').fill('admin')
  await page.getByRole('button', { name: 'Sign In', exact: true }).click()
  await page.getByRole('button', { name: 'New room' }).click()
  await page.getByLabel("What's the problem?").fill(name)
  await page.getByRole('button', { name: 'Open room' }).click()
  await expect(page.getByRole('heading', { name })).toBeVisible()
}

const box = (page: Page) => page.getByLabel('Message', { exact: true })
const messageWith = (page: Page, text: string) => page.getByRole('article').filter({ has: page.getByText(text, { exact: true }) })

async function write(page: Page, text: string) {
  await box(page).fill(text)
  await box(page).press('Enter')
  await expect(messageWith(page, text)).toBeVisible()
}

test('you can reply with the keyboard, and the reply survives a reload and follows a deletion', async ({ page }) => {
  await openRoom(page, 'Which question is it')
  await write(page, 'Why is it red?')
  await write(page, 'Is it slow?')
  await box(page).fill('Yes.')

  // The button shows on the message under the mouse, and when it has the focus.
  const question = messageWith(page, 'Why is it red?')
  const button = question.getByRole('button', { name: 'Reply to this message by admin' })
  await page.mouse.move(0, 0)
  await expect(button).toHaveCSS('opacity', '0')
  await question.hover()
  await expect(button).toHaveCSS('opacity', '1')
  await page.mouse.move(0, 0)
  await page.getByRole('button', { name: 'Close room' }).focus()
  while (!(await button.evaluate((element) => element === document.activeElement))) await page.keyboard.press('Tab')
  await page.keyboard.press('Enter')

  await expect(box(page)).toBeFocused()
  await expect(box(page)).toHaveValue('Yes.')
  await expect(box(page)).toHaveAccessibleDescription('Replying to admin Why is it red?')
  await expectAccessible(page)
  await page.reload()
  await expect(box(page)).toHaveAccessibleDescription('Replying to admin Why is it red?')
  await box(page).press('Enter')

  const quote = messageWith(page, 'Yes.').getByRole('button', { name: 'Replies to admin Why is it red?' })
  await expect(quote).toBeVisible()
  await expect(page.getByRole('button', { name: 'Cancel reply' })).toHaveCount(0)
  await expectAccessible(page)
  await quote.press('Enter')
  await expect(question).toBeFocused()
  await page.screenshot({ path: 'test-results/reply.png' })

  await question.hover()
  await question.getByRole('button', { name: 'Delete this message by admin' }).click()
  await page.getByRole('dialog').getByRole('button', { name: 'Delete' }).click()
  await expect(messageWith(page, 'Yes.')).toContainText('Replies to admin This message was deleted.')
  await expect(page.getByRole('log')).not.toContainText('Why is it red?')
})

test('a quote leads to a message that is not loaded yet', async ({ page }) => {
  await openRoom(page, 'A long way back')
  const sent = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith('/messages'))
  await write(page, 'Message 1.')
  const first = await sent
  const authorization = (await first.allHeaders()).authorization
  // The page sends the others itself, because a request from the test takes much longer.
  await page.evaluate(
    async ({ url, authorization }) => {
      const post = async (body: object) => {
        const answer = await fetch(url, { method: 'POST', headers: { authorization, 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
        if (!answer.ok) throw new Error(await answer.text())
        return (await answer.json()) as { id: string }
      }
      const answered = await post({ text: 'The answered one.' })
      for (let number = 3; number <= 250; number++) await post({ text: `Message ${number}.` })
      await post({ text: 'The reply.', replyTo: answered.id })
    },
    { url: first.url(), authorization },
  )
  await page.reload()
  await expect(page.getByRole('article')).toHaveCount(100)

  // A failure stops the search, and another click starts it again.
  const quote = messageWith(page, 'The reply.').getByRole('button', { name: 'Replies to admin The answered one.' })
  await page.route('**/history?before=*', (route) => route.fulfill({ status: 500, body: 'the server failed' }))
  await quote.click()
  await expect(page.getByText("Can't load that message.")).toBeVisible()
  await page.unroute('**/history?before=*')
  await quote.click()

  const answered = page.getByRole('article').filter({ hasText: 'The answered one.' }).first()
  await expect(answered).toBeFocused()
  await expect(answered).toBeInViewport()
  await expect(page.getByText("Can't load that message.")).toHaveCount(0)
  await page.screenshot({ path: 'test-results/reply-far.png' })
})

test.describe('on a phone', () => {
  test.use({ viewport: { width: 390, height: 800 }, hasTouch: true, isMobile: true })

  test('the reply button shows without a mouse', async ({ page }) => {
    await openRoom(page, 'A reply from a phone')
    await write(page, 'Why is it red?')

    const button = page.getByRole('button', { name: 'Reply to this message by admin' })
    await expect(button).toHaveCSS('opacity', '1')
    expect((await button.boundingBox())!.height).toBeGreaterThanOrEqual(24)
    await button.tap()

    await expect(page.getByRole('button', { name: 'Cancel reply' })).toBeVisible()
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390)
    await page.screenshot({ path: 'test-results/reply-phone.png' })
  })
})
