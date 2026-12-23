<script setup lang="ts">
import { computed } from 'vue'
import type { Message } from '../api'
import { authorColour } from './authorColour'

const props = defineProps<{ message: Message; me: string }>()

const time = computed(() => new Date(props.message.sentAt).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' }))
</script>

<template>
  <p data-event :style="{ '--who': authorColour(message.author, me) }">
    <b>{{ message.author }}</b> {{ message.event }}
    <time :datetime="message.sentAt">{{ time }}</time>
  </p>
</template>

<style scoped>
p { margin: 0; padding: 5px 24px; text-align: center; font-size: 13px; color: var(--faded); overflow-wrap: anywhere; }
b { color: var(--who); }
time { margin-left: 8px; font: 12px var(--mono); }
@media (max-width: 800px) {
  p { padding: 5px 16px; }
}
</style>
