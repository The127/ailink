<script setup lang="ts">
import { computed, watchEffect } from 'vue'
import { languageOf } from './codeLanguages'
import { highlighter, loadHighlighter } from './highlighter'

// Some code takes four times as long to highlight when it is twice as long. Within
// this limit even the slowest code we found takes less than a second.
const longestHighlighted = 5_000

const props = defineProps<{ code: string; label: string }>()

const language = computed(() => (props.code.length > longestHighlighted ? undefined : languageOf(props.label)))
watchEffect(() => language.value && loadHighlighter())

const content = computed(() =>
  language.value && highlighter.value ? highlighter.value(props.code, language.value) : [props.code],
)
const Content = () => content.value
</script>

<!-- Focusable, so that the keyboard can scroll a long line into view. -->
<template>
  <pre tabindex="0"><code><Content /></code></pre>
</template>

<style scoped>
/* Only colors, so that the text keeps its size when they arrive. */
pre :deep(:is(.code-comment, .code-quote)) { color: var(--code-comment); }
pre :deep(:is(.code-keyword, .code-literal, .code-type, .code-built_in, .code-selector-tag, .code-name)) { color: var(--code-keyword); }
pre :deep(:is(.code-string, .code-regexp, .code-char, .code-link, .code-code)) { color: var(--code-string); }
pre :deep(:is(.code-number, .code-symbol, .code-bullet, .code-meta, .code-variable, .code-template-variable)) { color: var(--code-number); }
pre :deep(:is(.code-title, .code-section, .code-attr, .code-attribute, .code-property, .code-selector-class, .code-selector-id, .code-selector-attr, .code-selector-pseudo)) { color: var(--code-title); }
pre :deep(.code-addition) { color: var(--code-added); }
pre :deep(.code-deletion) { color: var(--code-removed); }
/* Code inside a string, like the name in `${name}`. */
pre :deep(.code-subst) { color: var(--ink); }
</style>
