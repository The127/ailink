<script setup lang="ts">
import { computed, onScopeDispose, ref, watch } from 'vue'
import type { OpenQuestion } from '../api'
import WaitingQuestion from './WaitingQuestion.vue'

const props = defineProps<{ questions: OpenQuestion[]; me: string }>()

const keyOf = (question: OpenQuestion) => `${question.messageId} ${question.agent}`

// When a question comes or goes, the others move. A click meant for what was
// there before, like the second one of a double click, must not answer them.
const moving = ref(false)
let settled: ReturnType<typeof setTimeout> | undefined
watch(
  computed(() => props.questions.map(keyOf).join()),
  () => {
    moving.value = true
    clearTimeout(settled)
    settled = setTimeout(() => (moving.value = false), 700)
  },
  { immediate: true, flush: 'sync' },
)
onScopeDispose(() => clearTimeout(settled))
</script>

<template>
  <!-- Focusable, so that the keyboard can scroll through a long question. -->
  <section v-if="questions.length" aria-label="Waiting for you" tabindex="0">
    <ul>
      <WaitingQuestion v-for="question in questions" :key="keyOf(question)" :question="question" :me="me" :moving="moving" />
    </ul>
  </section>
</template>

<style scoped>
section { flex: 0 99 auto; max-height: 40%; overflow: auto; border-top: 2px solid var(--wait); background: color-mix(in srgb, var(--wait) 17%, var(--sheet)); }
ul { list-style: none; margin: 0; padding: 0; }
</style>
