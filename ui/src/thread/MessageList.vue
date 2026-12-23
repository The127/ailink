<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue'
import type { Agent, Message } from '../api'
import { AppButton } from '../design'
import EventItem from './EventItem.vue'
import MessageItem from './MessageItem.vue'

const props = defineProps<{ messages: Message[]; me: string; agents: Agent[] }>()

// An approval shows on its question. Only the server sets the field, so a message
// with the same words stays a message.
const lines = computed(() => props.messages.filter((message) => !message.approval))
const approvalsByQuestion = computed(() => {
  const byQuestion = new Map<string, Message[]>()
  for (const message of props.messages) {
    if (!message.approval) continue
    const questionId = message.approval.messageId
    byQuestion.set(questionId, [...(byQuestion.get(questionId) ?? []), message])
  }
  return byQuestion
})

const log = useTemplateRef('log')

// Something new came while the reader was further up.
const behind = ref(false)
const isAtEnd = (element: HTMLElement, height = element.clientHeight) => element.scrollHeight - element.scrollTop - height < 80

function toEnd() {
  behind.value = false
  if (log.value) log.value.scrollTop = log.value.scrollHeight
}

function onScroll() {
  if (log.value && isAtEnd(log.value)) behind.value = false
}

// The thread gets lower when the message box grows, which would hide its end.
let heightBefore = 0
const resized = new ResizeObserver(() => {
  if (!log.value) return
  if (isAtEnd(log.value, heightBefore)) toEnd()
  heightBefore = log.value.clientHeight
})
onMounted(() => resized.observe(log.value!))
onBeforeUnmount(() => resized.disconnect())

// Follow new messages, unless the reader has scrolled up to read old ones. What
// they write themselves takes them to the end.
watch(
  () => lines.value.length,
  async (length, before) => {
    if (!log.value) return
    const mine = before > 0 && lines.value.slice(before).some((message) => message.author === props.me && !message.event)
    const follows = before === 0 || length < before || mine || isAtEnd(log.value)
    await nextTick()
    if (follows) toEnd()
    else behind.value = true
  },
)
</script>

<template>
  <div class="frame">
    <div ref="log" class="log" role="log" aria-live="polite" @scroll.passive="onScroll">
      <p v-if="lines.length === 0" class="empty">Nothing here yet. Describe the problem.</p>
      <template v-for="message in lines" :key="message.id">
        <EventItem v-if="message.event" :message="message" :me="me" />
        <MessageItem v-else :message="message" :approvals="approvalsByQuestion.get(message.id)" :me="me" :agents="agents" />
      </template>
    </div>
    <div v-if="behind" class="jump"><AppButton look="solid" @click="toEnd">New messages</AppButton></div>
  </div>
</template>

<style scoped>
.frame { position: relative; display: flex; flex: 1 1 6em; flex-direction: column; min-height: 0; }
.log { flex: 1; overflow: auto; padding: 8px 0 20px; }
.empty { color: var(--faded); padding: 0 24px; }
.jump { position: absolute; bottom: 12px; left: 0; right: 0; display: flex; justify-content: center; pointer-events: none; }
.jump button { pointer-events: auto; }
</style>
