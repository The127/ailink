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
.text :deep(* + :is(p, pre, ul, ol, blockquote)) { margin-top: 8px; }
.text :deep(ul), .text :deep(ol) { padding-left: 24px; }
.text :deep(blockquote) { padding-left: 12px; border-left: 3px solid var(--rule); color: var(--faded); }
.text :deep(code) { font: var(--text-small) var(--mono); background: var(--well); padding: 1px 4px; border-radius: var(--radius); }
.text :deep(pre) { overflow-x: auto; background: var(--well); border: 1px solid var(--rule); border-radius: var(--radius); padding: 8px 12px; }
.text :deep(pre code) { padding: 0; overflow-wrap: normal; }
.text :deep(a) { color: var(--mine); }
.text :deep(.at) { font-weight: 700; }
.text :deep(.at.mine) { background: var(--wait); color: var(--wait-ink); padding: 0 3px; border-radius: 2px; }
</style>
