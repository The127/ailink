import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import MessageText from './MessageText.vue'

function show(text: string, { mentions = [] as string[], asWritten = false } = {}) {
  return mount(MessageText, { props: { text, mentions, me: 'karo', asWritten } })
}

// Every element a message can turn into. Anything else is a way in.
const allowed = ['DIV', 'P', 'BR', 'PRE', 'CODE', 'UL', 'OL', 'LI', 'EM', 'STRONG', 'BLOCKQUOTE', 'A', 'SPAN', 'DEL', 'HR', 'INPUT', 'TABLE', 'THEAD', 'TBODY', 'TR', 'TH', 'TD']
const allowedAttributes: Record<string, string[]> = {
  A: ['href', 'title', 'target', 'rel'], OL: ['start'], PRE: ['tabindex'], SPAN: ['class'], DIV: ['class', 'tabindex', 'role', 'aria-label'],
  P: ['class'], LI: ['class'], INPUT: ['type', 'checked', 'disabled', 'aria-label'], TH: ['class', 'scope'], TD: ['class'],
}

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

  it.each(['title\n===', '#211', '#', '# ', '####### title', '~5 minutes, not ~10', '[ ] a', 'a | b'])('shows %j as written', (written) => {
    expect(show(written).get('p').element.textContent).toBe(written)
  })

  it('strikes text through', () => {
    expect(show('~~old~~ new').get('del').text()).toBe('old')
  })

  it.each(['---', '***', '_ _ _'])('shows %j as a line', (written) => {
    expect(show(written).findAll('hr')).toHaveLength(1)
  })

  it('takes a line below a text for a line and not for a heading', () => {
    const text = show('first\n---\nsecond')

    expect(text.findAll('p').map((paragraph) => paragraph.text())).toEqual(['first', 'second'])
    expect(text.find('hr').exists()).toBe(true)
    expect(text.find('.heading').exists()).toBe(false)
  })
})

describe('headings', () => {
  it.each(['#', '##', '###', '####', '#####', '######'])('shows a text after %s as a heading', (marks) => {
    expect(show(`${marks} The *plan*\ntext`).get('p.heading strong').text()).toBe('The plan')
  })

  it('stays out of the headings of the page', () => {
    expect(show('# a\n\n###### b').find('h1, h2, h3, h4, h5, h6, [role="heading"]').exists()).toBe(false)
  })
})

describe('lists with checkboxes', () => {
  it('shows what is done, and nobody can click it', () => {
    const text = show('- [ ] write **it**\n- [x] plan it\n- talk')
    const boxes = text.findAll<HTMLInputElement>('input[type="checkbox"]')

    expect(text.findAll('li').map((item) => item.text())).toEqual(['write it', 'plan it', 'talk'])
    expect(boxes.map((box) => box.element.checked)).toEqual([false, true])
    expect(boxes.map((box) => box.element.disabled)).toEqual([true, true])
    expect(boxes.map((box) => box.attributes('aria-label'))).toEqual(['Not done', 'Done'])
  })

  it('keeps the numbers of a numbered list', () => {
    const text = show('3. [x] plan it')

    expect(text.get('ol').attributes('start')).toBe('3')
    expect(text.find('ol input').exists()).toBe(true)
  })
})

describe('tables', () => {
  const cells = (text: ReturnType<typeof show>) =>
    text.findAll('tr').map((row) => row.findAll('th, td').map((cell) => cell.text()))

  it('shows rows and columns', () => {
    const text = show('| Name | Count |\n|:---|---:|\n| `a\\|b` | **1** |\n| c | 2 |')

    expect(cells(text)).toEqual([['Name', 'Count'], ['a|b', '1'], ['c', '2']])
    expect(text.findAll('thead th[scope="col"]')).toHaveLength(2)
    expect(text.findAll('tbody td').map((cell) => cell.classes())).toEqual([['left'], ['right'], ['left'], ['right']])
  })

  it('keeps the text of rows with too few or too many cells', () => {
    expect(cells(show('| a | b |\n|---|---|\n| 1 |\n| 1 | 2 | 3 | 4 |'))).toEqual([['a', 'b'], ['1'], ['1', '2', '3', '4']])
  })

  it('has no empty body when there is only a header', () => {
    expect(show('| a |\n|---|').find('tbody').exists()).toBe(false)
  })

  it('scrolls by itself, also with the keyboard', () => {
    const around = show('| a |\n|---|').get('[role="group"]')

    expect(around.attributes()).toMatchObject({ tabindex: '0', 'aria-label': 'Table' })
    expect(around.find('table').exists()).toBe(true)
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

  const inside = [
    ['a table', '| a |\n|---|\n| ', ' |', 'td'],
    ['the header of a table', '| ', ' |\n|---|', 'th'],
    ['a heading', '# ', '', '.heading'],
    ['a list with checkboxes', '- [x] ', '', 'li'],
    ['struck through text', '~~', '~~', 'del'],
  ] as const

  it.each(inside)('shows HTML in %s as text', (_, before, after, element) => {
    const html = '<script>alert(1)</script><img src=x onerror=alert(1)>'
    const text = show(before + html + after)

    expect(foreign(text.element)).toEqual([])
    expect(text.get(element).element.textContent).toBe(html)
  })

  it.each(inside)('links only to safe addresses in %s and loads no image', (_, before, after, element) => {
    const text = show(`${before}[x](javascript:alert(1)) ![a cat](https://example.com/cat.png)${after}`)

    expect(foreign(text.element)).toEqual([])
    expect(text.get(element).findAll('a').map((link) => link.attributes('href'))).toEqual(['https://example.com/cat.png'])
    expect(text.get(element).text()).toContain('[x](javascript:alert(1))')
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

  // Ten thousand characters are the most that is parsed. The time limit is far above
  // what these take, so that a busy machine doesn't fail them.
  it.each([
    ['rows', `|a|\n|-|\n${'a\n'.repeat(4_900)}`, 'td', 4_900],
    ['cells in a row', `|a|\n|-|\n${'|a'.repeat(3_300)}`, 'td', 3_300],
    ['tables', '|a|\n|-|\n\n'.repeat(1_100), 'table', 1_100],
    ['struck through words', '~~a~~ '.repeat(1_600), 'del', 1_600],
    ['checkboxes', '- [ ] a\n'.repeat(1_200), 'input', 1_200],
    ['headings', '# a\n'.repeat(2_500), '.heading', 2_500],
    ['lines', '---\n'.repeat(2_500), 'hr', 2_500],
  ])('shows a message full of %s', { timeout: 60_000 }, (_, written, element, count) => {
    expect(show(written).findAll(element)).toHaveLength(count)
  })

  it('keeps every word between thousands of tildes', { timeout: 60_000 }, () => {
    const written = '~~a'.repeat(3_300)

    expect(show(written).element.textContent?.replaceAll('~~', '')).toBe('a'.repeat(3_300))
  })

  // A browser lays out every row as wide as the widest one, and its tab can crash.
  it.each([
    ['a wide header', `${'|a'.repeat(1_200)}|\n${'|-'.repeat(1_200)}|\n${'a\n'.repeat(2_400)}a`],
    ['one wide row', `|a|\n|-|\n${'|'.repeat(5_000)}\n${'a\n'.repeat(2_400)}a`],
  ])('shows a table with many rows and %s as written', (_, written) => {
    const text = show(written)

    expect(text.find('table').exists()).toBe(false)
    expect(text.get('p').element.textContent).toBe(written)
  })

  it('still shows a table that fills a whole message', () => {
    const written = `${'|a'.repeat(49)}|\n${'|-'.repeat(49)}|\n${`${'|a'.repeat(49)}|\n`.repeat(97)}`

    expect(show(written).findAll('td')).toHaveLength(49 * 97)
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

  it('highlights them in tables, headings, lists with checkboxes and struck through text', () => {
    const text = show('# for @sam\n- [ ] ask @sam\n\n| @sam | b |\n|---|---|\n| ~~@sam~~ | @karo |', { mentions: ['sam', 'karo'] })

    expect(text.findAll('.heading .at, li .at, th .at, del .at, td .at.mine').map((at) => at.text())).toEqual(['@sam', '@sam', '@sam', '@sam', '@karo'])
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

  it('formats no table, heading, checkbox, line or struck through text', () => {
    const written = '# title\n- [x] done\n---\n~~old~~\n\n| a |\n|---|\n| 1 | 2 |'

    expect(show(written, { asWritten: true }).get('p').element.textContent).toBe(written)
  })
})
