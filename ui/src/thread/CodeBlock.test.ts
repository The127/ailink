import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const samples: [label: string, code: string][] = [
  ['go', 'func main() {\n\treturn "a" // b\n}'],
  ['ts', 'const a: string = `b ${c}`'],
  ['js', 'const a = /b/g'],
  ['vue', '<script setup>\nconst a = 1\n</script>\n<template><p :a="b">c</p></template>'],
  ['html', '<a href="b">c &amp; d</a>'],
  ['css', '.a:hover { color: red }'],
  ['json', '{"a": [1, true, null]}'],
  ['yaml', 'a: "b" # c'],
  ['sql', "SELECT a FROM b WHERE c = 'd'"],
  ['sh', 'if [ -n "$A" ]; then echo b; fi'],
  ['py', 'def a(b):\n    return f"{b}"'],
  ['rust', 'fn a() -> u8 { 1 }'],
  ['java', 'class A { int b = 1; }'],
  ['c#', 'public class A { int b = 1; }'],
  ['dockerfile', 'FROM a\nRUN echo "b"'],
  ['md', '# a\n\n`b` **c**'],
  ['diff', '-a\n+b\n c'],
]

// A fresh copy of the module, in which the library isn't loaded yet.
async function freshCodeBlock() {
  const { default: CodeBlock } = await import('./CodeBlock.vue')
  const { highlighter, loadHighlighter } = await import('./highlighter')
  return {
    show: (code: string, label: string) => mount(CodeBlock, { props: { code, label } }),
    highlighter,
    loadHighlighter,
  }
}

beforeEach(() => {
  vi.resetModules()
  vi.doUnmock('./highlightCode')
})

describe('a known label', () => {
  it.each(samples)('highlights %s and keeps the text', async (label, code) => {
    const { show, loadHighlighter } = await freshCodeBlock()
    await loadHighlighter()

    const block = show(code, label)

    expect(block.find('span[class^="code-"]').exists()).toBe(true)
    expect(block.element.textContent).toBe(code)
  })

  it('counts in capital letters too', async () => {
    const { show, loadHighlighter } = await freshCodeBlock()
    await loadHighlighter()

    expect(show('SELECT 1', 'SQL').find('.code-keyword').exists()).toBe(true)
  })

  it('shows the code plain until the library is loaded', async () => {
    const { show } = await freshCodeBlock()

    const block = show('return', 'go')

    expect(block.get('code').element.innerHTML).toBe('return')
    await vi.waitFor(() => expect(block.find('.code-keyword').exists()).toBe(true))
  })
})

describe('plain code', () => {
  it.each(['', 'nonsense', 'constructor', '__proto__'])('does not load the library for the label %j', async (label) => {
    const { show, highlighter } = await freshCodeBlock()

    const block = show('return', label)
    await vi.dynamicImportSettled()

    expect(highlighter.value).toBeUndefined()
    expect(block.get('code').element.innerHTML).toBe('return')
  })

  it('stays plain above the limit and gets colors at it', async () => {
    const { show, loadHighlighter } = await freshCodeBlock()
    await loadHighlighter()

    expect(show('1'.repeat(5000), 'go').find('span').exists()).toBe(true)
    expect(show('1'.repeat(5001), 'go').find('span').exists()).toBe(false)
  })

  it('stays plain when loading fails, and the next block tries again', async () => {
    vi.doMock('./highlightCode', () => {
      throw new Error('offline')
    })
    const { show, highlighter, loadHighlighter } = await freshCodeBlock()
    const block = show('return', 'go')
    await loadHighlighter()
    expect(highlighter.value).toBeUndefined()
    expect(block.get('code').element.innerHTML).toBe('return')

    vi.doUnmock('./highlightCode')
    show('return', 'go')

    await vi.waitFor(() => expect(block.find('.code-keyword').exists()).toBe(true))
  })
})

// A selector for spans that deep takes the test browser too long.
function depthOf(element: Element): number {
  return Math.max(0, ...Array.from(element.children, (child) => 1 + depthOf(child)))
}

describe('hostile code', () => {
  // At the second depth the library itself gives up.
  it.each([100, 1600])('shows %i nested strings without nesting as deep', async (depth) => {
    const { show, loadHighlighter } = await freshCodeBlock()
    await loadHighlighter()
    const code = '`${'.repeat(depth)

    const block = show(code, 'js')

    expect(block.element.textContent).toBe(code)
    expect(depthOf(block.get('code').element)).toBeLessThan(23)
  })
})
