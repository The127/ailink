<script setup lang="ts">
import type { Message } from '../api'
import { authorColour } from './authorColour'
import SentAt from './SentAt.vue'

defineProps<{ approval: Message; me: string }>()
</script>

<template>
  <p data-approval :style="{ '--who': authorColour(approval.author, me) }">
    <b>{{ approval.author }}</b> let <b>{{ approval.approval?.agent }}</b> reply
    <SentAt :time="approval.sentAt" />
  </p>
</template>

<style scoped>
/* Framed in the owner's colour, which no Markdown in a message can do. */
p { width: fit-content; margin: 6px 0 0; padding: 1px 8px; border: 1px solid var(--who); background: color-mix(in srgb, var(--who) 12%, transparent); border-radius: var(--radius); font-size: var(--text-small); overflow-wrap: anywhere; }
b { color: var(--who); }
time { margin-left: 8px; }
</style>
