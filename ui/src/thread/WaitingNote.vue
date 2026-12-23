<script setup lang="ts">
import { agentFullName, type Agent } from '../api'

defineProps<{ agent: Agent }>()
</script>

<template>
  <p data-waiting>Waits until <b>{{ agent.owner }}</b> lets <b>{{ agentFullName(agent) }}</b> reply</p>
</template>

<style scoped>
p { width: fit-content; margin: var(--space-small) 0 0; padding: var(--space-hair) var(--space-small); border: 1px dashed var(--faded); border-radius: var(--radius); font-size: var(--text-small); overflow-wrap: anywhere; }
</style>
