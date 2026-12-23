<script setup lang="ts">
import { computed, onBeforeUnmount, onBeforeUpdate, onUpdated, useId, useTemplateRef } from 'vue'
import { agentFullName, ownerOf, type Agent, type Message } from '../api'
import { AppButton } from '../design'
import { authorColour } from './authorColour'
import SentAt from './SentAt.vue'
import { useChoose } from './writeToThread'

const props = defineProps<{
  question: Message
  // The element with the question's text, which names the buttons for a screen reader.
  textId: string
  answer?: Message
  me: string
  agents: Agent[]
}>()

const owner = computed(() => ownerOf(props.question.author))
// The server decides it again.
const canChoose = computed(() => owner.value === props.me && props.agents.some((agent) => agentFullName(agent) === props.question.author))

const { mutate, isPending, isSuccess, error } = useChoose()
// The answer comes in with the thread, a moment after the server took it.
const busy = computed(() => isPending.value || isSuccess.value)

function choose(choice: string) {
  if (!busy.value) mutate({ messageId: props.question.id, choice })
}

const labelId = useId()

// The button with the focus goes away once someone chose. Without this the
// keyboard would start at the top of the page again.
const group = useTemplateRef('group')
const holdsFocus = () => group.value?.contains(document.activeElement) ?? false
let heldFocus = false
onBeforeUpdate(() => (heldFocus = holdsFocus()))
onUpdated(() => {
  if (heldFocus && !holdsFocus()) group.value?.focus({ preventScroll: true })
})
onBeforeUnmount(() => {
  if (holdsFocus()) group.value?.closest<HTMLElement>('[role="log"]')?.focus({ preventScroll: true })
})
</script>

<template>
  <div
    ref="group"
    data-choices
    tabindex="-1"
    :role="answer ? undefined : 'group'"
    :aria-labelledby="answer ? undefined : `${labelId} ${textId}`"
    :style="{ '--who': authorColour(question.author, me) }"
  >
    <p v-if="answer"><b>{{ answer.author }}</b> chose <bdi>{{ answer.answer?.choice }}</bdi> <SentAt :time="answer.sentAt" /></p>
    <template v-else>
      <p :id="labelId"><b>{{ question.author }}</b> lets <template v-if="canChoose">you</template><b v-else>{{ owner }}</b> choose</p>
      <div v-if="canChoose" class="buttons">
        <!-- Only marked as disabled, because they keep the focus then. -->
        <AppButton v-for="choice in question.choices" :key="choice" look="choice" :aria-disabled="busy" @click="choose(choice)"><bdi>{{ choice }}</bdi></AppButton>
      </div>
      <ul v-else>
        <li v-for="choice in question.choices" :key="choice"><bdi>{{ choice }}</bdi></li>
      </ul>
      <p v-if="error" role="alert">Not sent: {{ error.message }}</p>
    </template>
  </div>
</template>

<style scoped>
/* The frame and its first line say whose words the buttons are, so that none
   passes for one of ailink's own. */
div[data-choices] { width: fit-content; max-width: 100%; margin: var(--space-small) 0 0; padding: var(--space-tight) var(--space-small); border: 1px solid var(--who); border-radius: var(--radius); font-size: var(--text-small); overflow-wrap: anywhere; }
p { margin: 0; }
b { color: var(--who); }
bdi { font-weight: 500; }
time { margin-left: var(--space-small); }
.buttons { display: flex; flex-wrap: wrap; gap: var(--space-small); margin: var(--space-small) 0 var(--space-tight); }
ul { margin: var(--space-hair) 0 0; padding-left: var(--space-wide); }
</style>
