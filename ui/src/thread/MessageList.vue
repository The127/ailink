<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef, watch } from 'vue'
import type { Message } from '../api'
import { AppButton } from '../design'
import { askedOfMine } from './mentions'
import EventItem from './EventItem.vue'
import MessageItem from './MessageItem.vue'

const props = defineProps<{ roomId: string; messages: Message[]; me: string }>()

const approved = computed(
  () => new Set(props.messages.flatMap(({ approval }) => (approval ? [`${approval.messageId} ${approval.agent}`] : []))),
)
const waiting = (message: Message) =>
  askedOfMine(message.author, message.text, props.me).filter((agent) => !approved.value.has(`${message.id} ${agent}`))
const log = useTemplateRef('log')

// Something new came while the reader was further up.
const behind = ref(false)
const isAtEnd = (element: HTMLElement) => element.scrollHeight - element.scrollTop - element.clientHeight < 80

function toEnd() {
  behind.value = false
  if (log.value) log.value.scrollTop = log.value.scrollHeight
}

function onScroll() {
  if (log.value && isAtEnd(log.value)) behind.value = false
}

// Follow new messages, unless the reader has scrolled up to read old ones. What
// they write themselves takes them to the end.
watch(
  () => props.messages.length,
  async (length, before) => {
    if (!log.value) return
    const mine = before > 0 && props.messages.slice(before).some((message) => message.author === props.me && !message.event)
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
      <p v-if="messages.length === 0" class="empty">Nothing here yet. Describe the problem.</p>
      <template v-for="message in messages" :key="message.id">
        <EventItem v-if="message.event" :message="message" :me="me" />
        <MessageItem v-else :room-id="roomId" :message="message" :me="me" :waiting="waiting(message)" />
      </template>
    </div>
    <div v-if="behind" class="jump"><AppButton look="solid" @click="toEnd">New messages</AppButton></div>
  </div>
</template>

<style scoped>
.frame { position: relative; display: flex; flex: 1; flex-direction: column; min-height: 0; }
.log { flex: 1; overflow: auto; padding: 8px 0 20px; }
.empty { color: var(--faded); padding: 0 24px; }
.jump { position: absolute; bottom: 12px; left: 0; right: 0; display: flex; justify-content: center; pointer-events: none; }
.jump button { pointer-events: auto; }
</style>
