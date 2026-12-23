// The languages that code blocks are highlighted in, each with the labels people
// write for it. A Vue file is highlighted as HTML.
const labels = {
  bash: ['bash', 'sh', 'shell', 'zsh'],
  csharp: ['csharp', 'cs', 'c#'],
  css: ['css'],
  diff: ['diff', 'patch'],
  dockerfile: ['dockerfile', 'docker'],
  go: ['go', 'golang'],
  html: ['html', 'htm', 'vue'],
  java: ['java'],
  javascript: ['javascript', 'js', 'jsx', 'mjs', 'cjs'],
  json: ['json', 'jsonc'],
  markdown: ['markdown', 'md'],
  python: ['python', 'py'],
  rust: ['rust', 'rs'],
  sql: ['sql'],
  typescript: ['typescript', 'ts', 'tsx', 'mts', 'cts'],
  yaml: ['yaml', 'yml'],
}

export type CodeLanguage = keyof typeof labels

const languageByLabel = new Map(
  Object.entries(labels).flatMap(([language, names]) => names.map((name) => [name, language as CodeLanguage] as const)),
)

export function languageOf(label: string): CodeLanguage | undefined {
  return languageByLabel.get(label.toLowerCase())
}
