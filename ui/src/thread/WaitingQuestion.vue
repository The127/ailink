<script setup lang="ts">
import { computed, ref } from 'vue'
import { agentFullName, type OpenQuestion } from '../api'
import { AppButton } from '../design'
import MessageImages from './MessageImages.vue'
import MessageText from './MessageText.vue'
import { useAnswerQuestion, type Answer } from './useQuestions'

const props = defineProps<{
  question: OpenQuestion
  me: string
  // It just moved to another place, so a click may be meant for something else.
  moving: boolean
}>()

const agent = computed(() => agentFullName({ owner: props.me, name: props.question.agent }))
const { mutate, isPending: busy, error } = useAnswerQuestion()
const given = ref<Answer>()
const problem = computed(() => error.value && `Not ${given.value === 'ignore' ? 'ignored' : 'approved'}: ${error.value.message}`)

function answer(answer: Answer) {
  if (busy.value || props.moving) return
  given.value = answer
  mutate({ question: props.question, answer })
}
</script>

<template>
  <li>
    <p class="who"><b>{{ question.from }}</b> asks <b>{{ agent }}</b>, which hasn't seen it yet.</p>
    <!-- The owner sees every character that their AI would get. -->
    <MessageText :text="question.text" :mentions="[agent]" :me="me" as-written />
    <MessageImages v-if="question.images" :room-id="question.roomId" :message-id="question.messageId" :author="question.from" :images="question.images" />
    <!-- Below the text, so that a long one has to be scrolled through first. While it
         moves, the buttons are only marked as disabled, because they keep the focus then. -->
    <div class="answers">
      <AppButton look="solid" :disabled="busy" :aria-disabled="moving" @click="answer('approve')">Let {{ agent }} reply</AppButton>
      <AppButton look="quiet" :disabled="busy" :aria-disabled="moving" @click="answer('ignore')">Ignore</AppButton>
      <span v-if="problem" role="alert">{{ problem }}</span>
    </div>
  </li>
</template>

<style scoped>
li { padding: var(--space-medium) var(--space-wide); }
li + li { border-top: 1px solid var(--rule); }
.who { margin: 0 0 var(--space-tight); font-size: var(--text-small); overflow-wrap: anywhere; }
.answers { display: flex; flex-wrap: wrap; gap: var(--space-small); align-items: center; margin-top: var(--space-small); }
@media (max-width: 800px) { li { padding: var(--space-medium) var(--space-large); } }
</style>
