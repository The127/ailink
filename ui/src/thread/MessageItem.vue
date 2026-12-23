<script setup lang="ts">
import { computed } from 'vue'
import { agentFullName, isAgentName, type Agent, type Message } from '../api'
import { AppAgentIcon } from '../design'
import ApprovalNote from './ApprovalNote.vue'
import { authorColour } from './authorColour'
import MessageText from './MessageText.vue'
import SentAt from './SentAt.vue'
import WaitingNote from './WaitingNote.vue'

const props = defineProps<{ message: Message; approvals?: Message[]; me: string; agents: Agent[] }>()

// The server names every AI that the message waits for, also after the approval
// and also one that isn't in the room, like a mistyped name.
const waitsFor = computed(() => {
  const approved = new Set(props.approvals?.map((message) => message.approval?.agent))
  const names = new Set(props.message.waitsFor?.filter((name) => !approved.has(name)))
  return props.agents.filter((agent) => names.has(agentFullName(agent)))
})
</script>

<template>
  <article :style="{ '--who': authorColour(message.author, me) }">
    <div class="who">
      <b>{{ message.author }}<AppAgentIcon v-if="isAgentName(message.author)" class="mark" /><i v-else class="mark" /></b>
      <SentAt :time="message.sentAt" />
    </div>
    <div>
      <MessageText :text="message.text" :mentions="message.mentions ?? []" :me="me" />
      <ApprovalNote v-for="approval in approvals" :key="approval.id" :approval="approval" :me="me" />
      <WaitingNote v-for="agent in waitsFor" :key="agent.id" :agent="agent" />
    </div>
  </article>
</template>

<style scoped>
article { display: grid; grid-template-columns: 132px minmax(0, 68ch); gap: 16px; padding: 7px 24px; }
.who { text-align: right; color: var(--who); overflow-wrap: anywhere; }
.mark { margin-left: 7px; }
i { display: inline-block; width: 8px; height: 8px; background: var(--who); border-radius: 50%; }
.who time { display: block; }
@media (max-width: 800px) {
  article { grid-template-columns: minmax(0, 1fr); gap: 0; padding: 7px 16px; }
  .who { text-align: left; }
  .who time { display: inline; margin-left: 8px; }
}
</style>
