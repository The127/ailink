// Import this file only with import(), because it brings the grammars of all languages.
import type { LanguageFn } from 'highlight.js'
import hljs from 'highlight.js/lib/core'
import bash from 'highlight.js/lib/languages/bash'
import csharp from 'highlight.js/lib/languages/csharp'
import css from 'highlight.js/lib/languages/css'
import diff from 'highlight.js/lib/languages/diff'
import dockerfile from 'highlight.js/lib/languages/dockerfile'
import go from 'highlight.js/lib/languages/go'
import java from 'highlight.js/lib/languages/java'
import javascript from 'highlight.js/lib/languages/javascript'
import json from 'highlight.js/lib/languages/json'
import markdown from 'highlight.js/lib/languages/markdown'
import python from 'highlight.js/lib/languages/python'
import rust from 'highlight.js/lib/languages/rust'
import sql from 'highlight.js/lib/languages/sql'
import typescript from 'highlight.js/lib/languages/typescript'
import html from 'highlight.js/lib/languages/xml'
import yaml from 'highlight.js/lib/languages/yaml'
import { h, type VNodeChild } from 'vue'
import type { CodeLanguage } from './codeLanguages'

const grammars: Record<CodeLanguage, LanguageFn> = {
  bash, csharp, css, diff, dockerfile, go, html, java, javascript, json, markdown, python, rust, sql, typescript, yaml,
}
for (const [language, grammar] of Object.entries(grammars)) hljs.registerLanguage(language, grammar)
// Other grammars look up the one for HTML by this name.
hljs.registerAliases('xml', { languageName: 'html' })

// What highlight.js makes of the code. A scope is like "keyword" or
// "title.function", or "language:css" around code in a second language.
type Token = string | { scope?: string; children: Token[] }

// Vue recurses into elements, and code can nest thousands of brackets or strings.
const deepestShown = 20

function show(token: Token, depth: number): VNodeChild[] {
  if (typeof token === 'string') return [token]
  const { scope } = token
  if (!scope || scope.startsWith('language:') || depth > deepestShown) return token.children.flatMap((child) => show(child, depth))
  return [h('span', { class: `code-${scope.split('.')[0]}` }, token.children.flatMap((child) => show(child, depth + 1)))]
}

export function highlightCode(code: string, language: CodeLanguage): VNodeChild[] {
  try {
    const result = hljs.highlight(code, { language, ignoreIllegals: true })
    if (result.errorRaised) return [code]
    return show((result._emitter as unknown as { root: Token }).root, 0)
  } catch {
    // Code the library can't handle still has to show.
    return [code]
  }
}
