<script setup lang="ts">
import { computed, ref } from 'vue'
import { AppButton, AppDialog, AppDialogActions, AppLabel } from '../design'
import { useSearchMessages } from './useSearchMessages'

const emit = defineEmits<{ close: [] }>()

const text = ref('')
const { mutate: search, data: found, isPending: searching, error } = useSearchMessages()
const problem = computed(() => error.value && `The search didn't work: ${error.value.message}`)
const outcome = computed(() => {
  if (searching.value) return 'Searching.'
  if (!found.value) return ''
  const { messages, hasMore } = found.value
  if (hasMore) return `These are the newest ${messages.length}. There are more.`
  if (messages.length === 0) return 'No message has that in its text.'
  return messages.length === 1 ? '1 message' : `${messages.length} messages`
})

const whenSent = (time: string) => new Date(time).toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'short' })
</script>

<template>
  <AppDialog title="Search messages" @close="emit('close')">
    <form @submit.prevent="search(text)">
      <AppLabel for="searched-text">Part of the message</AppLabel>
      <input id="searched-text" v-model="text" minlength="3" maxlength="200" autocapitalize="none" autocomplete="off" spellcheck="false" aria-describedby="search-hint" required />
      <p id="search-hint" class="hint">At least 3 characters, exactly as they were written. It looks in all your rooms, but not in private chats.</p>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <AppDialogActions>
        <AppButton look="quiet" @click="emit('close')">Close</AppButton>
        <AppButton look="solid" type="submit">Search</AppButton>
      </AppDialogActions>
    </form>
    <p class="outcome" role="status">{{ outcome }}</p>
    <ul v-if="found?.messages.length" aria-label="Messages found">
      <li v-for="message in found.messages" :key="message.messageId">
        <!-- It takes the place of the dialog, so that going back doesn't open it again. -->
        <RouterLink :to="{ path: `/rooms/${message.roomId}`, query: { message: message.messageId } }" replace>
          <b>{{ message.roomName }}</b>
          <small>{{ message.author }}, <time :datetime="message.sentAt">{{ whenSent(message.sentAt) }}</time></small>
          <span class="excerpt">{{ message.excerpt }}</span>
        </RouterLink>
      </li>
    </ul>
  </AppDialog>
</template>

<style scoped>
input { width: 100%; border: 1px solid var(--ink); border-radius: var(--radius); background: none; padding: var(--space-small) var(--space-medium); }
.hint { margin: var(--space-tight) 0 0; color: var(--faded); font-size: var(--text-small); }
.outcome { margin: var(--space-medium) 0 0; color: var(--faded); }
.outcome:empty { margin: 0; }
ul { max-height: min(45vh, 360px); overflow: auto; list-style: none; margin: var(--space-small) 0 0; padding: 0; }
a { display: block; padding: var(--space-small) var(--space-medium); color: inherit; text-decoration: none; overflow-wrap: anywhere; outline-offset: -2px; }
a:hover { background: var(--well); }
small { display: block; color: var(--faded); font-size: var(--text-small); }
</style>
