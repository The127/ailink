export interface Edit {
  start: number
  end: number
  text: string
}

// The marks that markdown.ts reads as a list.
const listItem = /^([ \t]*)(?:([-+*])|(\d{1,9})([.)])) /
const largestNumber = 999_999_999
const codeFence = /^[ \t]*(?:`{3,}[^`]*|~{3,}.*)$/

// What a new line at the caret does in a list: it starts the next item, or takes
// the mark off an empty one. Nothing when the caret isn't in the text of an item.
export function continueList(text: string, caret: number): Edit | undefined {
  const lineStart = text.lastIndexOf('\n', caret - 1) + 1
  const nextBreak = text.indexOf('\n', caret)
  const lineEnd = nextBreak < 0 ? text.length : nextBreak
  const line = text.slice(lineStart, lineEnd)

  const found = listItem.exec(line)
  if (!found || caret < lineStart + found[0].length || inCodeBlock(text.slice(0, lineStart))) return

  if (line.slice(found[0].length).trim() === '') return { start: lineStart, end: lineEnd, text: '' }

  const [, indentation, bullet, number, delimiter] = found
  if (bullet) return { start: caret, end: caret, text: `\n${indentation}${bullet} ` }
  if (Number(number) === largestNumber) return
  return { start: caret, end: caret, text: `\n${indentation}${Number(number) + 1}${delimiter} ` }
}

function inCodeBlock(textBefore: string): boolean {
  return textBefore.split('\n').filter((line) => codeFence.test(line)).length % 2 === 1
}
