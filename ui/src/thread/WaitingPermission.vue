<script setup lang="ts">
import { computed, ref } from 'vue'
import { agentFullName, type PermissionRequest } from '../api'
import { AppButton } from '../design'
import { useAnswerPermission, type Verdict } from './usePermissionRequests'

const props = defineProps<{
  request: PermissionRequest
  me: string
  // It just moved to another place, so a click may be meant for something else.
  moving: boolean
}>()

const agent = computed(() => agentFullName({ owner: props.me, name: props.request.agent }))
const { mutate, isPending: busy, error } = useAnswerPermission()
const given = ref<Verdict>()
const problem = computed(() => error.value && `Not ${given.value === 'allow' ? 'allowed' : 'denied'}: ${error.value.message}`)

function answer(verdict: Verdict) {
  if (busy.value || props.moving) return
  given.value = verdict
  mutate({ requestId: props.request.id, verdict })
}
</script>

<template>
  <li>
    <p class="who"><b>{{ agent }}</b> wants to use <b class="tool">{{ request.tool }}</b> on your machine, with this:</p>
    <!-- Only text, so that the owner sees every character that the tool would get. -->
    <pre>{{ request.arguments }}</pre>
    <p v-if="request.description" class="note">{{ agent }} says about it: {{ request.description }}</p>
    <p v-if="!request.argumentsComplete" class="note">Something may be missing here, so you can only deny it. To allow it, look in your terminal.</p>
    <p class="note">If you already answered in your terminal, this goes away by itself after up to 10 minutes.</p>
    <!-- Below the text, so that a long one has to be scrolled through first. While it
         moves, the buttons are only marked as disabled, because they keep the focus then. -->
    <div class="answers">
      <AppButton v-if="request.argumentsComplete" look="solid" :disabled="busy" :aria-disabled="moving" @click="answer('allow')">Allow once</AppButton>
      <AppButton :disabled="busy" :aria-disabled="moving" @click="answer('deny')">Deny</AppButton>
      <span v-if="problem" role="alert">{{ problem }}</span>
    </div>
  </li>
</template>

<style scoped>
li { padding: var(--space-medium) var(--space-wide); }
.who, .note { margin: 0; font-size: var(--text-small); overflow-wrap: anywhere; }
.tool { font-family: var(--mono); }
pre { margin: var(--space-tight) 0; padding: var(--space-small) var(--space-medium); border: 1px solid var(--rule); border-radius: var(--radius); background: var(--well); font: var(--text-small) var(--mono); white-space: pre-wrap; overflow-wrap: anywhere; }
.answers { display: flex; flex-wrap: wrap; gap: var(--space-small); align-items: center; margin-top: var(--space-small); }
@media (max-width: 800px) { li { padding: var(--space-medium) var(--space-large); } }
</style>
