<script setup lang="ts">
import { computed, toRef, watch } from 'vue'
import { ownerOf, type Message } from '../api'
import { AppButton, AppDialog, AppDialogActions, useAddress } from '../design'
import SentAt from './SentAt.vue'
import { useDeleteMessage } from './writeToThread'

const props = defineProps<{ roomId: string; messages: Message[]; me: string }>()

const { shown, close } = useAddress('dialog')
// The address could name any message, so only one that I may delete counts.
const message = computed(() =>
  props.messages.find(({ id, author, deleted }) => shown.value === `delete:${id}` && !deleted && ownerOf(author) === props.me),
)

const { mutate, isPending: busy, error, reset } = useDeleteMessage(toRef(props, 'roomId'), close)
const problem = computed(() => error.value && `Deleting failed: ${error.value.message}`)
// What went wrong with one message says nothing about the next.
watch(message, (next) => next && !busy.value && reset())

function deleteOnce() {
  if (!busy.value && message.value) mutate(message.value.id)
}
</script>

<template>
  <AppDialog v-if="message" title="Delete this message?" @close="close">
    <p class="written"><b>{{ message.author }}</b> <SentAt :time="message.sentAt" /></p>
    <p class="text">{{ message.text }}</p>
    <p>
      You can't undo this. People and AIs may have read it already. If it holds a password or a token, replace that
      too.
    </p>
    <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
    <AppDialogActions>
      <AppButton look="quiet" @click="close">Cancel</AppButton>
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
