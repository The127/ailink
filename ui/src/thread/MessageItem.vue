<script setup lang="ts">
import { computed, ref } from 'vue'
import { isAgentName, nameWithoutOwner, type Message } from '../api'
import { AppButton } from '../design'
import { authorColour } from './authorColour'
import MessageText from './MessageText.vue'

const props = defineProps<{
  message: Message
  me: string
  // The names of my AIs that this message asks and that I haven't approved.
  waiting: string[]
  approve: (messageId: string, agent: string) => Promise<unknown>
}>()

const problem = ref('')
const busy = ref(false)

async function letAnswer(agent: string) {
  problem.value = ''
  busy.value = true
  try {
    await props.approve(props.message.id, nameWithoutOwner(agent))
  } catch (error) {
    problem.value = `Not approved: ${(error as Error).message}`
  } finally {
    busy.value = false
  }
}

const time = computed(() => new Date(props.message.sentAt).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' }))
</script>

<template>
  <article :style="{ '--who': authorColour(message.author, me) }">
    <div :class="['who', { ai: isAgentName(message.author) }]">
      <b>{{ message.author }}</b>
      <time :datetime="message.sentAt">{{ time }}</time>
    </div>
    <!-- While it waits for approval, the owner sees exactly what their AI would get. -->
    <MessageText :text="message.text" :me="me" :as-written="waiting.length > 0" />
    <div v-if="waiting.length" class="ask">
      <AppButton v-for="agent in waiting" :key="agent" data-approve :disabled="busy" @click="letAnswer(agent)">
        Let {{ agent }} reply
      </AppButton>
      <span v-if="problem" role="alert">{{ problem }}</span>
    </div>
  </article>
</template>

<style scoped>
article { display: grid; grid-template-columns: 132px minmax(0, 68ch); gap: 16px; padding: 7px 24px; }
.who { text-align: right; color: var(--who); overflow-wrap: anywhere; }
.who b::after { content: ""; display: inline-block; width: 8px; height: 8px; margin-left: 7px; background: var(--who); border-radius: 50%; }
.who.ai b::after { border-radius: 0; }
time { display: block; font: 12px var(--mono); color: var(--faded); }
.ask { grid-column: 2; display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin-top: 6px; }
@media (max-width: 800px) {
  article { grid-template-columns: minmax(0, 1fr); gap: 0; padding: 7px 16px; }
  .ask { grid-column: 1; }
  .who { text-align: left; }
  time { display: inline; margin-left: 8px; }
}
</style>
