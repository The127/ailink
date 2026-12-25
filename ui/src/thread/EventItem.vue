<script setup lang="ts">
import { isAgentName, type Message } from '../api'
import { AppAgentIcon } from '../design'
import { authorColour } from './authorColour'
import SentAt from './SentAt.vue'

defineProps<{ message: Message; me: string }>()

const whatHappened: Record<NonNullable<Message['event']>, string> = {
  joined: 'joined',
  left: 'left',
  manages: 'manages the room now',
  'took-over': 'took over the room',
  renamed: 'renamed the room',
}
</script>

<template>
  <p data-event :style="{ '--who': authorColour(message.author, me) }">
    <b>{{ message.author }}<AppAgentIcon v-if="isAgentName(message.author)" /></b> {{ message.event && whatHappened[message.event] }}
    <SentAt :time="message.sentAt" />
  </p>
</template>

<style scoped>
p { margin: 0; padding: var(--space-tight) var(--space-wide); text-align: center; font-size: var(--text-small); color: var(--faded); overflow-wrap: anywhere; }
b { color: var(--who); }
svg { margin: 0 var(--space-hair) 0 var(--space-tight); }
time { margin-left: var(--space-small); }
@media (max-width: 800px) {
  p { padding: var(--space-tight) var(--space-large); }
}
</style>
