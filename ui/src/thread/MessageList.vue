<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue'
import type { Agent, Message } from '../api'
import { AppButton } from '../design'
import MessageLines from './MessageLines.vue'
import type { OlderMessages } from './useThread'

const props = defineProps<{ history: Message[]; news: Message[]; older: OlderMessages; firstUnreadId?: string; me: string; agents: Agent[]; isPrivate?: boolean; messageIdToShow?: string }>()
const emit = defineEmits<{ loadOlder: []; read: [messageId: string]; reply: [message: Message]; delete: [messageId: string]; showing: [] }>()

// An approval shows on its question. Only the server sets the field, so a message
// with the same words stays a message. A deletion shows on its message too.
const visible = (messages: Message[]) => messages.filter((message) => !message.approval && !message.deletes)
const historyLines = computed(() => visible(props.history))
const newLines = computed(() => visible(props.news))
const nobodyWrote = computed(() => [...historyLines.value, ...newLines.value].every((message) => message.event))
const newestId = computed(() => (props.news.at(-1) ?? props.history.at(-1))?.id)
const approvalsByQuestion = computed(() => {
  const byQuestion = new Map<string, Message[]>()
  for (const message of [...props.history, ...props.news]) {
    if (!message.approval) continue
    const questionId = message.approval.messageId
    byQuestion.set(questionId, [...(byQuestion.get(questionId) ?? []), message])
  }
  return byQuestion
})

// An answer is a message too, and shows on its question as well.
const answersByQuestion = computed(
  () => new Map([...props.history, ...props.news].flatMap((message) => (message.answer ? [[message.answer.messageId, message]] : []))),
)

const buttonText = computed(() => {
  if (props.older === 'failed') return 'Try again'
  return props.older === 'loading' ? 'Loading older messages' : 'Load older messages'
})

const log = useTemplateRef('log')
const start = useTemplateRef('start')

// Something new came while the reader was further up.
const behind = ref(false)
const isAtEnd = (element: HTMLElement) => element.scrollHeight - element.scrollTop - element.clientHeight < 80

// Says up to where I have read. A thread in a tab that nobody sees isn't read.
const isReading = () => document.visibilityState === 'visible' && log.value !== null && isAtEnd(log.value)
function reportRead() {
  if (newestId.value && isReading()) emit('read', newestId.value)
}
onMounted(() => document.addEventListener('visibilitychange', reportRead))
onBeforeUnmount(() => document.removeEventListener('visibilitychange', reportRead))

// The first message that I didn't see arrive also starts something new. From
// then on the line stays, until I leave the room.
const firstMissedId = ref<string>()
const lineAboveId = computed(() => props.firstUnreadId ?? firstMissedId.value)
const isOfOthers = (message: Message) => message.author !== props.me && !message.event && !message.deleted

function toEnd() {
  behind.value = false
  if (log.value) log.value.scrollTop = log.value.scrollHeight
}

// Older messages that come in above can scroll the thread by themselves.
let movedByOlder = false

function onScroll() {
  if (!movedByOlder) wantedFailed.value = false
  movedByOlder = false
  if (log.value && isAtEnd(log.value)) behind.value = false
  if (log.value?.clientHeight === heightBefore) wasAtEnd = isAtEnd(log.value)
  reportRead()
  loadOlderNearStart()
}

// It starts before the reader is all the way up. After a failure only the button
// tries again, or each scroll would ask a server that can't answer.
function loadOlderNearStart() {
  if (log.value && props.older === 'some' && log.value.scrollTop < log.value.clientHeight) emit('loadOlder')
}

// The thread gets lower when the message box grows, which would hide its end. The
// browser can also move the thread then, and says so before the new height. Only a
// move at the same height is the reader's.
let heightBefore = 0
let wasAtEnd = true
const resized = new ResizeObserver(() => {
  if (!log.value) return
  if (wasAtEnd) toEnd()
  else wasAtEnd = isAtEnd(log.value)
  heightBefore = log.value.clientHeight
  reportRead()
})
onMounted(() => resized.observe(log.value!))
onBeforeUnmount(() => resized.disconnect())

// Follow new messages, unless the reader has scrolled up to read old ones. What
// they write themselves takes them to the end.
watch(
  () => newLines.value.length,
  async (_, before) => {
    if (!log.value) return
    if (!isReading()) firstMissedId.value ??= newLines.value.slice(before).find(isOfOthers)?.id
    const mine = newLines.value.slice(before).some((message) => message.author === props.me && !message.event)
    const follows = mine || isAtEnd(log.value)
    await nextTick()
    if (follows) toEnd()
    else behind.value = true
  },
)

// A line below the last message says that an AI got it, and must not end up out of view.
watch(
  () => props.agents.flatMap((agent) => agent.gotMessageIds ?? []).join(),
  async () => {
    if (!log.value || !isAtEnd(log.value)) return
    await nextTick()
    toEnd()
  },
)

// Older messages come in above. Not every browser keeps the reader's place then,
// and none does at the very top, so the line that was the first one holds it.
watch(
  () => props.history.length,
  async () => {
    const firstLine = log.value?.querySelector('article, [data-event]')
    const topBefore = firstLine?.getBoundingClientRect().top ?? 0
    const scrolledBefore = log.value?.scrollTop
    const startHadFocus = start.value?.contains(document.activeElement)
    await nextTick()
    if (!log.value) return
    if (firstLine) log.value.scrollTop += firstLine.getBoundingClientRect().top - topBefore
    else toEnd()
    movedByOlder = log.value.scrollTop !== scrolledBefore
    // The button is gone once everything is loaded.
    if (startHadFocus && props.older === 'none') start.value?.focus({ preventScroll: true })
    // A part can hold only approvals and deletions, which add no line to scroll past.
    loadOlderNearStart()
  },
)

// The message that the reader wants to go to, like the one above a reply. Older parts load until it
// is there, or until one fails.
const wantedId = ref<string>()
const wantedFailed = ref(false)

function showMessage(messageId: string) {
  wantedFailed.value = false
  wantedId.value = messageId
  if (goToWanted()) return
  if (props.older === 'none') return giveUp()
  // Asking for it is also another try after a failure.
  emit('loadOlder')
}

function giveUp() {
  wantedId.value = undefined
  wantedFailed.value = true
}

function goToWanted(): boolean {
  const lines = log.value?.querySelectorAll<HTMLElement>('[data-message]') ?? []
  const wanted = [...lines].find((line) => line.dataset.message === wantedId.value)
  if (!wanted) return false
  wantedId.value = undefined
  // Only for now, or a click on any message would take the focus.
  wanted.tabIndex = -1
  wanted.addEventListener('blur', () => wanted.removeAttribute('tabindex'), { once: true })
  wanted.focus({ preventScroll: true })
  wanted.scrollIntoView({ block: 'center' })
  return true
}

// It comes after the one above, which holds the reader's place and would undo the
// way to the message.
watch([() => props.history.length, () => props.older], async () => {
  await nextTick()
  if (!wantedId.value || props.older === 'loading' || goToWanted()) return
  if (props.older === 'some') return emit('loadOlder')
  giveUp()
})

// A message named from outside waits until the newest part is there. This comes after
// the first watch of the history too, which would go to the end.
watch(
  [() => props.messageIdToShow, () => props.older === 'unknown'],
  async () => {
    await nextTick()
    if (!props.messageIdToShow || props.older === 'unknown') return
    showMessage(props.messageIdToShow)
    emit('showing')
  },
  { immediate: true },
)

// It comes after the ones above, which first bring the end into view. Any entry
// counts, also one without a line of its own.
watch(newestId, async () => {
  await nextTick()
  reportRead()
})
</script>

<template>
  <div class="frame">
    <!-- Only what is new is read out, not the messages that were there before.
         Focusable, so that the keyboard can scroll the thread. -->
    <div ref="log" class="log" role="log" :aria-label="isPrivate ? 'Private conversation' : 'Conversation'" aria-live="off" tabindex="0" @scroll.passive="onScroll">
      <p v-if="older === 'none' && nobodyWrote" class="empty">{{ isPrivate ? 'Nothing here yet.' : 'Nothing here yet. Describe the problem.' }}</p>
      <div v-else-if="older !== 'unknown'" ref="start" class="start" tabindex="-1">
        <template v-if="older === 'none'">{{ isPrivate ? 'This is the start of the chat.' : 'This is the start of the room.' }}</template>
        <template v-else>
          <span role="status">{{ older === 'failed' ? "Can't load older messages." : '' }}</span>
          <AppButton look="quiet" @click="emit('loadOlder')">{{ buttonText }}</AppButton>
        </template>
      </div>
      <MessageLines
        :lines="historyLines"
        :approvals-by-question="approvalsByQuestion"
        :answers-by-question="answersByQuestion"
        :first-unread-id="lineAboveId"
        :me="me"
        :agents="agents"
        :is-private="isPrivate"
        @reply="emit('reply', $event)"
        @show-message="showMessage"
        @delete="emit('delete', $event)"
      />
      <MessageLines
        aria-live="polite"
        :lines="newLines"
        :approvals-by-question="approvalsByQuestion"
        :answers-by-question="answersByQuestion"
        :first-unread-id="lineAboveId"
        :me="me"
        :agents="agents"
        :is-private="isPrivate"
        @reply="emit('reply', $event)"
        @show-message="showMessage"
        @delete="emit('delete', $event)"
      />
    </div>
    <p class="wanted" role="status">
      <span v-if="wantedId">Loading older messages up to the one you want.</span>
      <span v-else-if="wantedFailed">Can't load that message.</span>
    </p>
    <div v-if="behind" class="jump"><AppButton look="solid" @click="toEnd">New messages</AppButton></div>
  </div>
</template>

<style scoped>
.frame { position: relative; display: flex; flex: 1 1 6em; flex-direction: column; min-height: 0; }
.log { flex: 1; overflow: auto; padding: var(--space-small) 0 var(--space-wide); outline-offset: -2px; }
.empty { color: var(--faded); padding: 0 var(--space-wide); }
.start { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: var(--space-tight) var(--space-medium); min-height: 48px; padding: 0 var(--space-wide) var(--space-small); color: var(--faded); }
.log :deep(article[tabindex]:focus) { background: var(--well); outline: 2px solid var(--mine); outline-offset: -2px; }
.wanted { position: absolute; top: var(--space-small); left: 0; right: 0; margin: 0; text-align: center; pointer-events: none; }
.wanted span { padding: var(--space-tight) var(--space-medium); border: 1px solid var(--ink); border-radius: var(--radius); background: var(--sheet); }
.jump { position: absolute; bottom: 12px; left: 0; right: 0; display: flex; justify-content: center; pointer-events: none; }
.jump button { pointer-events: auto; }
</style>
