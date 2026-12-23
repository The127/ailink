<script setup lang="ts">
import { agentFullName, type Agent } from '../api'

defineProps<{ agent: Agent }>()
</script>

<template>
  <p data-let-through>Reached <b>{{ agentFullName(agent) }}</b> without asking you, because of your settings</p>
</template>

<style scoped>
p { width: fit-content; margin: 6px 0 0; padding: 1px 8px; border: 1px solid var(--rule); border-radius: var(--radius); font-size: var(--text-small); overflow-wrap: anywhere; }
</style>
