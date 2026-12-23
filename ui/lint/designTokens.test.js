// @vitest-environment node
import { ESLint } from 'eslint'
import { expect, test } from 'vitest'

// With the app's own configuration, so that this also proves that `just lint` uses the rule.
const eslint = new ESLint()

async function mistakesIn(css, filePath = 'src/rooms/AnExample.vue') {
  const text = filePath.endsWith('.vue') ? `<template>\n  <p>red #fff</p>\n</template>\n\n<style scoped>\n${css}\n</style>\n` : css
  const [{ messages }] = await eslint.lintText(text, { filePath })
  return messages.map(({ ruleId, messageId, line }) => `${ruleId} ${messageId} ${line}`)
}

test.each([
  'p { color: #fff; }',
  'p { background: rgba(0, 0, 0, .5); }',
  'p { border: 1px solid red; }',
  'p { color: lightgrey }',
  'p { background: color-mix(in srgb, #123456 12%, transparent); }',
  '@media (max-width: 800px) { p { color: white; } }',
  'p { margin: 0; color: oklch(50% .2 200); }',
])('a colour that is no token is refused: %s', async (css) => {
  expect(await mistakesIn(css)).toEqual(['design/design-tokens colour 6'])
})

test.each([
  'p { font-size: 13px; }',
  'p { font-size: 1.2em; }',
  'p { font-size: larger; }',
  'p { font: 500 13px var(--mono); }',
  'p { font: 13px/1.5 var(--mono); }',
  'p { font-size: clamp(12px, 2vw, 20px); }',
  'p { font-size: calc(var(--text-small) * 2); }',
])('a text size that is no token is refused: %s', async (css) => {
  expect(await mistakesIn(css)).toEqual(['design/design-tokens textSize 6'])
})

test.each([
  'p { color: var(--ink); background: color-mix(in srgb, var(--wait) 17%, transparent); }',
  'p { font: 700 var(--text-small)/18px var(--mono); }',
  'p { font-size: var(--text-small); }',
  'button { font: inherit; border: 1px solid currentColor; white-space: pre-wrap; }',
  '/* color: #fff; font-size: 13px; */ p { width: 132px; }',
  '#red-box:hover { mask: url(#fff); content: "red"; }',
])('tokens and everything else are fine: %s', async (css) => {
  expect(await mistakesIn(css)).toEqual([])
})

test('the line of a mistake after a comment is right', async () => {
  expect(await mistakesIn('/* one\ntwo */\np { color: red; }')).toEqual(['design/design-tokens colour 8'])
})

test('stylesheets are checked too, apart from the tokens themselves', async () => {
  const css = 'p { color: #fff; font-size: 13px; }'

  expect(await mistakesIn(css, 'src/design/base.css')).toEqual(['design/design-tokens colour 1', 'design/design-tokens textSize 1'])
  expect(await mistakesIn(css, 'src/design/tokens.css')).toEqual([])
})
