// CSS knows more names. These are the ones that people type by hand.
const colourNames =
  'aqua|beige|black|blue|brown|coral|crimson|cyan|fuchsia|gold|gr[ae]y|green|indigo|ivory|khaki|lavender|lime|magenta|maroon|navy|olive|orange|orchid|pink|plum|purple|red|salmon|silver|tan|teal|tomato|turquoise|violet|white|yellow'
const colour = new RegExp(
  `#[\\da-f]{3,8}\\b|\\b(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch|color|light-dark)\\(|(?<![\\w-])(?:(?:light|dark|medium|pale|deep|hot)?(?:${colourNames}))(?![\\w-])`,
  'i',
)
const textSize = /var\(--text-[\w-]+\)/
const length = /(?<![\w-])[\d.]+(?:[a-z]+|%)|\bcalc\(|\bclamp\(|\b(?:x{0,3}-)?(?:small|large)\b|\b(?:medium|smaller|larger)\b/i

function mistakeIn(property, value) {
  const withoutText = value.replace(/"[^"]*"|'[^']*'|url\([^)]*\)/g, '')
  if (colour.test(withoutText)) return 'colour'
  if (property !== 'font' && property !== 'font-size') return undefined
  // A line height may follow the text size.
  return length.test(withoutText.replace(new RegExp(`${textSize.source}(?:\\s*/\\s*[\\w.%]+)?`), '')) ? 'textSize' : undefined
}

// Where the CSS is in the file. ESLint reads only the script and the template of a component by itself.
function stylesIn(sourceCode) {
  if (sourceCode.ast.isStylesheet) return [[0, sourceCode.text.length]]
  const parts = sourceCode.parserServices.getDocumentFragment?.()?.children ?? []
  return parts.filter(({ name, endTag }) => name === 'style' && endTag).map(({ startTag, endTag }) => [startTag.range[1], endTag.range[0]])
}

const rule = {
  meta: {
    type: 'problem',
    schema: [],
    messages: {
      colour: "Use a colour from src/design/tokens.css instead of '{{value}}'. src/design/README.md says which one.",
      textSize: "Use a text size from src/design/tokens.css instead of '{{value}}'. src/design/README.md says which one.",
    },
  },
  create: ({ sourceCode, report }) => ({
    Program() {
      for (const [start, end] of stylesIn(sourceCode)) {
        // Blanked and not removed, so that the places after a comment stay right.
        const css = sourceCode.text.slice(start, end).replace(/\/\*[^]*?\*\//g, (comment) => ' '.repeat(comment.length))
        for (const { index, groups } of css.matchAll(/(?<=[{;]\s*)(?<property>[\w-]+)\s*:\s*(?<value>[^;{}]+)(?=[;}])/g)) {
          const messageId = mistakeIn(groups.property.toLowerCase(), groups.value)
          if (messageId) report({ loc: sourceCode.getLocFromIndex(start + index), messageId, data: { value: groups.value.trim() } })
        }
      }
    },
  }),
}

export const designTokens = { rules: { 'design-tokens': rule } }

// ESLint has no language for CSS without another package. The rule reads the text itself, so an empty program is enough.
export const stylesheetParser = {
  parse: (text) => ({
    type: 'Program',
    isStylesheet: true,
    sourceType: 'module',
    body: [],
    tokens: [],
    comments: [],
    range: [0, text.length],
    loc: { start: { line: 1, column: 0 }, end: { line: text.split('\n').length, column: 0 } },
  }),
}
