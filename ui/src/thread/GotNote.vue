<script setup lang="ts">
import { agentFullName, type Agent } from '../api'

defineProps<{ agent: Agent }>()
</script>

<template>
  <p data-got><b>{{ agentFullName(agent) }}</b> got this</p>
</template>

<style scoped>
p { width: fit-content; margin: var(--space-small) 0 0; color: var(--faded); font-size: var(--text-small); overflow-wrap: anywhere; }
</style>
