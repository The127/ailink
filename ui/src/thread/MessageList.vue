<script setup lang="ts">
import { computed, nextTick, useTemplateRef, watch } from 'vue'
import type { Message } from '../api'
import { askedOfMine } from './mentions'
import MessageItem from './MessageItem.vue'

const props = defineProps<{
  messages: Message[]
  me: string
  approve: (messageId: number, agent: string) => Promise<unknown>
}>()

const approved = computed(
  () => new Set(props.messages.flatMap(({ approval }) => (approval ? [`${approval.messageId} ${approval.agent}`] : []))),
)
const waiting = (message: Message) =>
  askedOfMine(message.author, message.text, props.me).filter((agent) => !approved.value.has(`${message.id} ${agent}`))
const log = useTemplateRef('log')

// Follow new messages, unless the reader has scrolled up to read old ones.
watch(
  () => props.messages.length,
  async (_, before) => {
    const element = log.value
    if (!element) return
    const atEnd = before === 0 || element.scrollHeight - element.scrollTop - element.clientHeight < 80
    await nextTick()
    if (atEnd) element.scrollTop = element.scrollHeight
  },
)
</script>

<template>
  <div ref="log" class="log" role="log" aria-live="polite">
    <p v-if="messages.length === 0" class="empty">Nothing here yet. Describe the problem.</p>
    <MessageItem
      v-for="message in messages"
      :key="message.id"
      :message="message"
      :me="me"
      :waiting="waiting(message)"
      :approve="approve"
    />
  </div>
</template>

<style scoped>
.log { flex: 1; overflow: auto; padding: 8px 0 20px; }
.empty { color: var(--faded); padding: 0 24px; }
</style>
