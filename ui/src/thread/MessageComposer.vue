<script setup lang="ts">
import { ref } from 'vue'
import { AppButton } from '../design'

const props = defineProps<{ send: (text: string) => Promise<unknown> }>()

const draft = ref('')
const busy = ref(false)
const problem = ref('')

async function submit() {
  const text = draft.value.trim()
  if (busy.value || !text) return
  busy.value = true
  problem.value = ''
  try {
    await props.send(text)
    draft.value = ''
  } catch (error) {
    problem.value = `Your message wasn't sent: ${(error as Error).message}`
  } finally {
    busy.value = false
  }
}

function sendOnEnter(event: KeyboardEvent) {
  // Shift makes a new line, and so does Enter while an input method is composing.
  if (event.shiftKey || event.isComposing) return
  event.preventDefault()
  void submit()
}
</script>

<template>
  <form @submit.prevent="submit">
    <div class="box">
      <textarea v-model="draft" rows="2" aria-label="Message" placeholder="Write to the room" @keydown.enter="sendOnEnter" />
      <div class="row"><AppButton look="solid" type="submit" :disabled="busy">Send</AppButton></div>
    </div>
    <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
  </form>
</template>

<style scoped>
form { border-top: 1px solid var(--rule); padding: 12px 24px 14px; }
.box { border: 1px solid var(--ink); border-radius: 4px; }
.box:focus-within { box-shadow: 0 0 0 2px var(--mine); }
textarea { display: block; width: 100%; border: 0; background: none; resize: none; padding: 10px 12px 4px; min-height: 52px; outline: none; }
.row { display: flex; justify-content: flex-end; padding: 6px 8px; }
</style>
