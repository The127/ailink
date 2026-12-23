<script setup lang="ts">
import { isAgentName, type Message } from '../api'
import ApprovalNote from './ApprovalNote.vue'
import { authorColour } from './authorColour'
import MessageText from './MessageText.vue'
import SentAt from './SentAt.vue'

defineProps<{ message: Message; approvals?: Message[]; me: string }>()
</script>

<template>
  <article :style="{ '--who': authorColour(message.author, me) }">
    <div :class="['who', { ai: isAgentName(message.author) }]">
      <b>{{ message.author }}</b>
      <SentAt :time="message.sentAt" />
    </div>
    <div>
      <MessageText :text="message.text" :mentions="message.mentions ?? []" :me="me" />
      <ApprovalNote v-for="approval in approvals" :key="approval.id" :approval="approval" :me="me" />
    </div>
  </article>
</template>

<style scoped>
article { display: grid; grid-template-columns: 132px minmax(0, 68ch); gap: 16px; padding: 7px 24px; }
.who { text-align: right; color: var(--who); overflow-wrap: anywhere; }
.who b::after { content: ""; display: inline-block; width: 8px; height: 8px; margin-left: 7px; background: var(--who); border-radius: 50%; }
.who.ai b::after { border-radius: 0; }
.who time { display: block; }
@media (max-width: 800px) {
  article { grid-template-columns: minmax(0, 1fr); gap: 0; padding: 7px 16px; }
  .who { text-align: left; }
  .who time { display: inline; margin-left: 8px; }
}
</style>
