<script setup lang="ts">
import { useMutation } from '@tanstack/vue-query'
import { computed, watch } from 'vue'
import { ownerOf, type Message } from '../api'
import { AppButton, AppDialog, AppDialogActions } from '../design'
import SentAt from './SentAt.vue'

const props = defineProps<{
  messages: Message[]
  me: string
  // The message to ask about, as the address says it.
  messageId?: string
  isPrivate?: boolean
  deleteMessage: (messageId: string) => Promise<unknown>
}>()
const emit = defineEmits<{ close: [] }>()

// The address could name any message, so only one that I may delete counts.
const message = computed(() =>
  props.messages.find(({ id, author, deleted, deletes }) => id === props.messageId && !deleted && !deletes && ownerOf(author) === props.me),
)

// The text goes away through useThread.
const { mutate, isPending: busy, error, reset } = useMutation({
  mutationFn: (messageId: string) => props.deleteMessage(messageId),
  onSuccess: () => emit('close'),
})
const problem = computed(() => error.value && `Deleting failed: ${error.value.message}`)
// What went wrong with one message says nothing about the next.
watch(message, (next) => next && !busy.value && reset())

function deleteOnce() {
  if (!busy.value && message.value) mutate(message.value.id)
}
</script>

<template>
  <AppDialog v-if="message" title="Delete this message?" @close="emit('close')">
    <p class="written"><b>{{ message.author }}</b> <SentAt :time="message.sentAt" /></p>
    <!-- Focusable, so that the keyboard can scroll a long message. -->
    <p class="text" role="group" aria-label="The message" tabindex="0">{{ message.text }}</p>
    <p>
      You can't undo this. {{ isPrivate ? 'Your AI' : 'People and AIs' }} may have read it already. If it holds a password or a token, replace that
      too.
    </p>
    <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
    <AppDialogActions>
      <!-- The dialog would give the focus to the message otherwise. -->
      <AppButton look="quiet" autofocus @click="emit('close')">Cancel</AppButton>
      <!-- Only marked as disabled, because it keeps the focus then, for another try. -->
      <AppButton look="solid" :aria-disabled="busy" @click="deleteOnce">Delete</AppButton>
    </AppDialogActions>
  </AppDialog>
  <!-- Someone can close the dialog before the answer comes. -->
  <p v-else-if="problem" class="problem outside" role="alert">{{ problem }}</p>
</template>

<style scoped>
.written { margin: 0; font-size: var(--text-small); }
.text { max-height: 6em; margin: 0; padding-left: var(--space-medium); overflow: auto; border-left: 2px solid var(--rule); overflow-wrap: anywhere; white-space: pre-wrap; }
.outside { margin: 0; padding: var(--space-small) var(--space-wide); }
</style>
