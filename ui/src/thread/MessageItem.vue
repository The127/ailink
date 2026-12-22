<script setup lang="ts">
import { computed } from 'vue'
import type { Message } from '../api'
import { splitMentions } from './mentions'
import { personColour } from './personColour'

const props = defineProps<{ message: Message; me: string }>()

const pieces = computed(() => splitMentions(props.message.text, props.me))
const time = computed(() => new Date(props.message.sentAt).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' }))
</script>

<template>
  <article :style="{ '--who': personColour(message.author, me) }">
    <div :class="['who', { ai: message.author.includes('/') }]">
      <b>{{ message.author }}</b>
      <time :datetime="message.sentAt">{{ time }}</time>
    </div>
    <p>
      <span v-for="(piece, i) in pieces" :key="i" :class="piece.mention && ['at', piece.mention]">{{ piece.text }}</span>
    </p>
  </article>
</template>

<style scoped>
article { display: grid; grid-template-columns: 132px minmax(0, 68ch); gap: 16px; padding: 7px 24px; }
.who { text-align: right; color: var(--who); overflow-wrap: anywhere; }
.who b::after { content: ""; display: inline-block; width: 8px; height: 8px; margin-left: 7px; background: var(--who); border-radius: 50%; }
.who.ai b::after { border-radius: 0; }
time { display: block; font: 12px var(--mono); color: var(--faded); }
p { margin: 0; white-space: pre-wrap; overflow-wrap: anywhere; }
.at { font-weight: 700; }
.at.mine { background: var(--wait); color: var(--wait-ink); padding: 0 3px; border-radius: 2px; }
@media (max-width: 800px) {
  article { grid-template-columns: minmax(0, 1fr); gap: 0; padding: 7px 16px; }
  .who { text-align: left; }
  time { display: inline; margin-left: 8px; }
}
</style>
