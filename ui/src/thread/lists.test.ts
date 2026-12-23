import { describe, expect, it } from 'vitest'
import { continueList } from './lists'

// Makes a new line where the | is, and shows the text with the caret after it.
function newLine(marked: string): string | undefined {
  const caret = marked.indexOf('|')
  const text = marked.replace('|', '')
  const edit = continueList(text, caret)
  return edit && `${text.slice(0, edit.start)}${edit.text}|${text.slice(edit.end)}`
}

describe('continueList', () => {
  it.each([
    ['- milk|', '- milk\n- |'],
    ['+ milk|', '+ milk\n+ |'],
    ['* milk|', '* milk\n* |'],
    ['1. milk|', '1. milk\n2. |'],
    ['1) milk|', '1) milk\n2) |'],
    ['9. milk|', '9. milk\n10. |'],
    ['999999998. milk|', '999999998. milk\n999999999. |'],
    ['  - milk|', '  - milk\n  - |'],
    ['\t3. milk|', '\t3. milk\n\t4. |'],
    ['- milk|\n- eggs', '- milk\n- |\n- eggs'],
    ['```\ncode\n```\n- milk|', '```\ncode\n```\n- milk\n- |'],
  ])('starts the next item in %j', (before, after) => {
    expect(newLine(before)).toBe(after)
  })

  it.each([
    ['- mi|lk', '- mi\n- |lk'],
    ['1. mi|lk\n2. eggs', '1. mi\n2. |lk\n2. eggs'],
    ['- |milk', '- \n- |milk'],
  ])('moves the rest of %j to the next item', (before, after) => {
    expect(newLine(before)).toBe(after)
  })

  it.each([
    ['- |', '|'],
    ['- milk\n- |', '- milk\n|'],
    ['1. milk\n2. |\n3. eggs', '1. milk\n|\n3. eggs'],
    ['- milk\n  - |', '- milk\n|'],
    ['-   |', '|'],
  ])('takes the mark off the empty item in %j', (before, after) => {
    expect(newLine(before)).toBe(after)
  })

  it.each([
    '|',
    'milk|',
    '- milk\n|',
    '- milk\nmore|',
    '|- milk',
    '-| milk',
    '1|2. milk',
    '  |  - milk',
    '-milk|',
    '-|',
    '1.milk|',
    '1234567890. milk|',
    '999999999. milk|',
    '```yaml\n- milk|',
    '~~~\n- milk|\n~~~',
  ])('leaves %j alone', (text) => {
    expect(newLine(text)).toBeUndefined()
  })
})
