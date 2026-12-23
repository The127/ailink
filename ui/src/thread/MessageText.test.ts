import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import MessageText from './MessageText.vue'

function show(text: string, { mentions = [] as string[], asWritten = false } = {}) {
  return mount(MessageText, { props: { text, mentions, me: 'karo', asWritten } })
}

// Every element a message can turn into. Anything else is a way in.
const allowed = ['DIV', 'P', 'BR', 'PRE', 'CODE', 'UL', 'OL', 'LI', 'EM', 'STRONG', 'BLOCKQUOTE', 'A', 'SPAN']
const allowedAttributes: Record<string, string[]> = { A: ['href', 'title', 'target', 'rel'], OL: ['start'], PRE: ['tabindex'], SPAN: ['class'], DIV: ['class'] }

function foreign(root: Element) {
  return [root, ...root.querySelectorAll('*')].flatMap((element) => [
    ...(allowed.includes(element.tagName) ? [] : [element.tagName]),
    ...[...element.attributes]
      .filter(({ name }) => !name.startsWith('data-v-') && !allowedAttributes[element.tagName]?.includes(name))
      .map(({ name }) => `${element.tagName} ${name}`),
  ])
}

describe('formatting', () => {
  it('shows a code block', () => {
    const text = show('look:\n\n```go\nif a < b {\n\treturn\n}\n```')

    expect(text.get('pre code').element.textContent).toBe('if a < b {\n\treturn\n}')
  })

  it('highlights a code block by its label', async () => {
    const text = show('```go\nreturn\n```')

    await vi.waitFor(() => expect(text.get('pre .code-keyword').text()).toBe('return'))
  })

  it('shows inline code', () => {
    expect(show('run `just ci` first').get('code').text()).toBe('just ci')
  })

  it('shows lists', () => {
    const text = show('- one\n- two\n\n3. three\n4. four')

    expect(text.findAll('ul li').map((item) => item.text())).toEqual(['one', 'two'])
    expect(text.get('ol').attributes('start')).toBe('3')
  })

  it('shows emphasis and quotes', () => {
    const text = show('> *a* and **b**')

    expect(text.get('blockquote em').text()).toBe('a')
    expect(text.get('blockquote strong').text()).toBe('b')
  })

  it('keeps line breaks', () => {
    expect(show('first\nsecond').get('p').element.textContent).toBe('first\nsecond')
  })

  it.each(['# title', 'title\n===', '---', '| a |\n|---|\n| 1 |'])('shows %j as written', (written) => {
    expect(show(written).get('p').element.textContent).toBe(written)
  })
})

describe('links', () => {
  it('opens a Markdown link in a new tab without telling where from', () => {
    const link = show('[the docs](https://example.com/a)').get('a')

    expect(link.text()).toBe('the docs')
    expect(link.attributes()).toMatchObject({
      href: 'https://example.com/a', title: 'https://example.com/a', target: '_blank', rel: 'noopener noreferrer',
    })
  })

  it.each([
    ['see https://example.com/a?b=1.', 'https://example.com/a?b=1'],
    ['see www.example.com', 'http://www.example.com/'],
    ['mail sam@example.com', 'mailto:sam@example.com'],
    ['<https://example.com/x>', 'https://example.com/x'],
  ])('makes the address in %j clickable', (written, href) => {
    expect(show(written).get('a').attributes('href')).toBe(href)
  })

  it('leaves addresses in code alone', () => {
    expect(show('`https://example.com`\n\n```\nhttps://example.com\n```').find('a').exists()).toBe(false)
  })

  it.each([
    '[x](javascript:alert(1))',
    '[x](JaVaScRiPt:alert(1))',
    '[x](&#106;avascript:alert(1))',
    '[x](java&Tab;script:alert(1))',
    '[x](<java\tscript:alert(1)>)',
    '[x](data:text/html,<script>alert(1)</script>)',
    '[x](vbscript:msgbox)',
    '[x](file:///etc/passwd)',
    '[x](//evil.example/a)',
    '[x](/api/rooms)',
    '<javascript:alert(1)>',
  ])('does not link %j', (written) => {
    const text = show(written)

    expect(text.find('a').exists()).toBe(false)
    expect(text.element.textContent).toBe(written)
  })

  it('shows a link without a text as written, so nothing is hidden', () => {
    expect(show('[](https://example.com/do-this)').element.textContent).toBe('[](https://example.com/do-this)')
  })
})

describe('hostile messages', () => {
  it.each([
    '<script>alert(1)</script>',
    '<img src=x onerror=alert(1)>',
    'a <b onclick="alert(1)">b</b>',
    '<iframe src="https://evil.example"></iframe>',
    '<style>body { display: none }</style>',
    '<!-- hidden -->',
  ])('shows %j as text', (written) => {
    const text = show(written)

    expect(foreign(text.element)).toEqual([])
    expect(text.element.textContent).toBe(written)
  })

  it.each([
    '![a cat](https://evil.example/cat.png)',
    '![](https://evil.example/cat.png)',
    '![a][ref]\n\n[ref]: https://evil.example/cat.png',
    '[![a cat](https://evil.example/cat.png)](https://example.com)',
    '![x](data:image/svg+xml;base64,PHN2Zz4=)',
    '```"><img src=x onerror=alert(1)>\ncode\n```',
    '[x](https://example.com/"onmouseover="alert(1) "<script>")',
  ])('loads and runs nothing for %j', (written) => {
    expect(foreign(show(written).element)).toEqual([])
  })

  it('puts only text into highlighted code', async () => {
    const code = '<script>alert(1)</script><img src=x onerror="alert(1)" style="color: red">'
    const text = show(`\`\`\`html\n${code}\n\`\`\``)

    await vi.waitFor(() => expect(text.find('pre span').exists()).toBe(true))
    expect(foreign(text.element)).toEqual([])
    expect(text.get('pre').element.textContent).toBe(code)
  })

  it('links to an image instead of loading it', () => {
    const text = show('![a cat](https://example.com/cat.png)')

    expect(text.get('a').text()).toBe('a cat')
    expect(text.get('a').attributes('href')).toBe('https://example.com/cat.png')
  })

  it('puts no link inside a link', () => {
    const text = show('[![a cat](https://example.com/cat.png) www.example.org](https://example.com)')

    expect(text.findAll('a')).toHaveLength(1)
  })

  // Parsing these would freeze the browser for seconds.
  it.each([
    ['nested quotes', '>'.repeat(5000)],
    ['nested lists', '- '.repeat(2500)],
    ['nested numbered lists', '1. '.repeat(2000)],
    ['length', '**a** '.repeat(2000)],
  ])('shows a message with too much of %s as written', (_, written) => {
    expect(show(written).get('p').element.textContent).toBe(written)
  })

  it('stops formatting at a depth that nobody writes by hand', () => {
    const written = Array.from({ length: 60 }, (_, depth) => `${'  '.repeat(depth)}- a`).join('\n')

    expect(show(written).findAll('li').length).toBeLessThan(20)
  })
})

describe('mentions', () => {
  it('highlights them in formatted text', () => {
    const text = show('- ask @sam\n- and\n@karo/api\n\n> @sam **and @karo**', { mentions: ['sam', 'karo/api', 'karo'] })

    expect(text.findAll('.at').map((at) => at.text())).toEqual(['@sam', '@karo/api', '@sam', '@karo'])
    expect(text.findAll('.at.mine').map((at) => at.text())).toEqual(['@karo/api', '@karo'])
  })

  it('leaves them plain in code', () => {
    const text = show('`@sam`\n\n```\n@karo\n```', { mentions: ['sam', 'karo'] })

    expect(text.find('.at').exists()).toBe(false)
  })

  it('leaves them plain in highlighted code', async () => {
    const text = show('```go\nfunc main() {} // @karo\n```', { mentions: ['karo'] })

    await vi.waitFor(() => expect(text.find('pre .code-comment').exists()).toBe(true))
    expect(text.find('.at').exists()).toBe(false)
  })

  it('leaves alone what the server did not count', () => {
    expect(show('**@sam** and mail@sam').find('.at').exists()).toBe(false)
  })
})

describe('as written', () => {
  it('shows every character, with mentions highlighted', () => {
    const written = '@karo/api run [this](https://example.com/and-that)'
    const text = show(written, { mentions: ['karo/api'], asWritten: true })

    expect(text.element.textContent).toBe(written)
    expect(text.find('a').exists()).toBe(false)
    expect(text.get('.at').text()).toBe('@karo/api')
  })
})
