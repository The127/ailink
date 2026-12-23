<script setup lang="ts">
import type { Message } from '../api'
import { authorColour } from './authorColour'
import SentAt from './SentAt.vue'

defineProps<{ message: Message; me: string }>()
</script>

<template>
  <p data-event :style="{ '--who': authorColour(message.author, me) }">
    <b>{{ message.author }}</b> {{ message.event }}
    <SentAt :time="message.sentAt" />
  </p>
</template>

<style scoped>
p { margin: 0; padding: 5px 24px; text-align: center; font-size: 13px; color: var(--faded); overflow-wrap: anywhere; }
b { color: var(--who); }
time { margin-left: 8px; }
@media (max-width: 800px) {
  p { padding: 5px 16px; }
}
</style>
