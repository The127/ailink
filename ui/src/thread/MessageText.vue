<script setup lang="ts">
import { computed } from 'vue'
import { renderMarkdown, renderPlain } from './markdown'

const props = defineProps<{
  text: string
  // The names that the text mentions, from the server.
  mentions: string[]
  me: string
  // Show every character, for a text that someone has to judge before an AI reads it.
  asWritten?: boolean
}>()

const content = computed(() => (props.asWritten ? renderPlain : renderMarkdown)(props.text, { names: props.mentions, me: props.me }))
const Content = () => content.value
</script>

<template>
  <div class="text">
    <Content />
  </div>
</template>

<style scoped>
.text { overflow-wrap: anywhere; }
.text :deep(p) { white-space: pre-wrap; }
.text :deep(p), .text :deep(pre), .text :deep(ul), .text :deep(ol), .text :deep(blockquote) { margin: 0; }
.text :deep(* + :is(p, pre, ul, ol, blockquote, .table)) { margin-top: var(--space-small); }
.text :deep(ul), .text :deep(ol) { padding-left: var(--space-wide); }
.text :deep(blockquote) { padding-left: var(--space-medium); border-left: 3px solid var(--rule); color: var(--faded); }
.text :deep(hr) { margin: var(--space-medium) 0; border: 0; border-top: 1px solid var(--rule); }
.text :deep(ul > .task) { list-style: none; }
.text :deep(.task > input) { width: 13px; margin: 0 var(--space-small) 0 0; vertical-align: middle; }
/* Where the bullet would be, so that the lines of the text start below each other. */
.text :deep(ul > .task > input) { margin-left: calc(-13px - var(--space-small)); }
/* Next to the checkbox instead of below it. */
.text :deep(.task > input + p) { display: inline; }
.text :deep(.table) { overflow-x: auto; }
.text :deep(table) { border-collapse: collapse; }
.text :deep(tr) { border-bottom: 1px solid var(--rule); }
/* Whole words, or a wide table would become narrow columns of single letters. */
.text :deep(:is(th, td)) { padding: var(--space-tight) var(--space-medium); overflow-wrap: normal; text-align: left; vertical-align: top; }
.text :deep(:is(th, td).center) { text-align: center; }
.text :deep(:is(th, td).right) { text-align: right; }
.text :deep(code) { font: var(--text-small) var(--mono); background: var(--well); padding: var(--space-hair) var(--space-tight); border-radius: var(--radius); }
.text :deep(pre) { overflow-x: auto; background: var(--well); border: 1px solid var(--rule); border-radius: var(--radius); padding: var(--space-small) var(--space-medium); }
.text :deep(pre code) { padding: 0; overflow-wrap: normal; }
.text :deep(a) { color: var(--mine); }
.text :deep(.at) { font-weight: 700; }
.text :deep(.at.mine) { background: var(--wait); color: var(--wait-ink); padding: 0 var(--space-tight); border-radius: var(--radius); }
</style>
