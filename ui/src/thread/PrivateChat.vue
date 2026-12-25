<script setup lang="ts">
import { useMutation } from '@tanstack/vue-query'
import { SendIcon } from '@lucide/vue'
import { computed, nextTick, onMounted, ref, useId, useTemplateRef, watch } from 'vue'
import { agentFullName, useApi, type Agent, type PermissionRequest } from '../api'
import { AppButton, AppDialog, AppIcon, useAddress } from '../design'
import DeleteMessage from './DeleteMessage.vue'
import DictationButton from './DictationButton.vue'
import DictationNotes from './DictationNotes.vue'
import { useDraft } from './drafts'
import MessageList from './MessageList.vue'
import { stopDictation, useDictation } from './useDictation'
import { useThread } from './useThread'
import WaitingQuestions from './WaitingQuestions.vue'

// The key has to be the AI, because it stays the same one for as long as this is open.
const props = defineProps<{ roomId: string; agent: Agent; me: string; permissionRequests: PermissionRequest[] }>()
const emit = defineEmits<{ close: []; read: [] }>()
const api = useApi()

const agentId = ref(props.agent.id)
const { history, news, older, lost, loadOlder } = useThread(
  {
    history: (id, before, signal) => api.privateHistory(props.roomId, id, before, signal),
    messages: (id, after, signal) => api.privateMessages(props.roomId, id, after, signal),
  },
  agentId,
)

const name = computed(() => agentFullName(props.agent))
// Those of my other AIs in this room too, because the chat covers the room's own list.
const waitingPermissions = computed(() => props.permissionRequests.filter((request) => request.roomId === props.roomId))
const announcementId = useId()
const draft = useDraft(props.agent.id)
const box = useTemplateRef('box')
// The room's message box is behind the chat, where nobody sees that it listens.
stopDictation()
const dictation = useDictation(draft, box, props.me)
const { mutate: send, isPending: busy, error } = useMutation({
  mutationFn: (text: string) => api.postPrivately(props.roomId, props.agent.id, text),
  // What you wrote while the message was being sent stays.
  onSuccess: (_, text) => {
    const written = draft.value.trimStart()
    if (written.startsWith(text)) draft.value = written.slice(text.length).trimStart()
  },
})
const problem = computed(() => error.value && `Your message wasn't sent: ${error.value.message}`)

function submit() {
  const text = draft.value.trim()
  if (busy.value || !text) return
  // Words that arrive from now on would not be part of the message.
  dictation.discard()
  send(text)
}

function submitOnEnter(event: KeyboardEvent) {
  // Shift makes a new line, and so does Enter while an input method is composing.
  if (event.isComposing || event.shiftKey) return
  event.preventDefault()
  submit()
}

// The list says it again on every scroll, which is also the next try after a failure.
let markedId = ''
async function markRead(messageId: string) {
  if (messageId === markedId) return
  markedId = messageId
  try {
    await api.markPrivateRead(props.roomId, props.agent.id, messageId)
    emit('read')
  } catch {
    if (markedId === messageId) markedId = ''
  }
}

// The chat stays open behind the question, so this isn't the address's dialog.
const { shown: messageIdToDelete, open: askToDelete, close: closeQuestion } = useAddress('delete-private')

let deletedOne = false
function deletePrivately(messageId: string) {
  deletedOne = true
  return api.deletePrivateMessage(props.roomId, props.agent.id, messageId)
}

// Without this the keyboard would be nowhere in the chat after the button that had
// the focus is gone.
const conversation = useTemplateRef('conversation')
function focusConversationIfFocusIsLost() {
  if (document.activeElement !== document.body) return
  conversation.value?.querySelector<HTMLElement>('[role="log"]')?.focus({ preventScroll: true })
}

// The button goes away with the deleted message. That can be before or after the
// question closes.
watch([messageIdToDelete, news], async ([asksAbout]) => {
  await nextTick()
  if (!deletedOne || asksAbout || document.activeElement !== document.body) return
  deletedOne = false
  focusConversationIfFocusIsLost()
})

// It goes away with an answered command too. The message box doesn't get the focus,
// because a second press of Enter would send what is in there.
watch(
  waitingPermissions,
  (now, before) => {
    const isGone = before.some(({ id }) => now.every((request) => request.id !== id))
    if (isGone) focusConversationIfFocusIsLost()
  },
  { flush: 'post' },
)

onMounted(() => box.value?.focus())
</script>

<template>
  <AppDialog :title="`Private chat with ${name}`" @close="emit('close')">
    <!-- It is here also while nothing waits, because a screen reader only announces what is added to it. -->
    <p :id="announcementId" class="unseen" role="status" aria-atomic="false">
      <span v-for="request in waitingPermissions" :key="request.id">{{ agentFullName({ owner: me, name: request.agent }) }} wants to use {{ request.tool }} on your machine. You can answer above the message box. </span>
    </p>
    <p class="hint">Only you and {{ name }} see this, and whoever runs the server.</p>
    <p v-if="!agent.connected" class="hint" role="status">{{ name }} isn't connected. It gets your messages when it's back.</p>
    <p v-if="lost" class="problem" role="status">Can't reach the server. Trying again.</p>
    <div ref="conversation" class="chat">
      <MessageList
        is-private
        :history="history"
        :news="news"
        :older="older"
        :me="me"
        :agents="[]"
        @load-older="loadOlder"
        @read="markRead"
        @delete="askToDelete"
      />
      <WaitingQuestions class="waiting" :questions="[]" :permission-requests="waitingPermissions" :me="me" />
      <DictationNotes :dictation="dictation" />
    </div>
    <form @submit.prevent="submit">
      <textarea ref="box" v-model="draft" rows="2" :aria-label="`Private message to ${name}`" :aria-describedby="waitingPermissions.length ? announcementId : undefined" :placeholder="`Write to ${name} in private`" @keydown.enter="submitOnEnter" />
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <div class="row">
        <DictationButton :dictation="dictation" />
        <AppButton look="quiet" @click="emit('close')">Close</AppButton>
        <AppButton look="solid" type="submit" :disabled="busy"><AppIcon :icon="SendIcon" />Send privately</AppButton>
      </div>
    </form>
    <DeleteMessage
      is-private
      :messages="[...history, ...news]"
      :me="me"
      :message-id="messageIdToDelete"
      :delete-message="deletePrivately"
      @close="closeQuestion"
    />
  </AppDialog>
</template>

<style scoped>
.hint { margin: 0 0 var(--space-small); color: var(--faded); }
.unseen { position: absolute; width: 1px; height: 1px; margin: 0; overflow: hidden; clip-path: inset(50%); }
/* A command that waits, and what dictation says, take their place from the conversation, so the message box and the buttons stay where they are. */
.chat { display: flex; flex-direction: column; height: min(420px, 45dvh); margin: 0 calc(-1 * var(--space-wide)); border-block: 1px solid var(--rule); }
.chat .waiting { max-height: 70%; }
.chat :deep(:is(.listening, .problem)) { flex: none; padding: var(--space-tight) var(--space-wide); }
textarea { display: block; width: 100%; margin-top: var(--space-medium); padding: var(--space-small) var(--space-medium); border: 1px solid var(--ink); border-radius: var(--radius); background: none; resize: vertical; }
.row { container-type: inline-size; display: flex; justify-content: flex-end; gap: var(--space-small); margin-top: var(--space-medium); }
/* On the smallest phones all three buttons only fit with less space inside. */
@media (max-width: 380px) {
  .row button { padding-inline: var(--space-medium); }
  .row .dictate { padding-inline: var(--space-small); }
}
</style>
