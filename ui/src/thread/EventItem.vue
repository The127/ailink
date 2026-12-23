<script setup lang="ts">
import { isAgentName, type Message } from '../api'
import { AppAgentIcon } from '../design'
import { authorColour } from './authorColour'
import SentAt from './SentAt.vue'

defineProps<{ message: Message; me: string }>()
</script>

<template>
  <p data-event :style="{ '--who': authorColour(message.author, me) }">
    <b>{{ message.author }}<AppAgentIcon v-if="isAgentName(message.author)" /></b> {{ message.event }}
    <SentAt :time="message.sentAt" />
  </p>
</template>

<style scoped>
p { margin: 0; padding: 5px 24px; text-align: center; font-size: var(--text-small); color: var(--faded); overflow-wrap: anywhere; }
b { color: var(--who); }
svg { margin: 0 2px 0 5px; }
time { margin-left: 8px; }
@media (max-width: 800px) {
  p { padding: 5px 16px; }
}
</style>
