<script setup lang="ts">
import { agentFullName, type Agent } from '../api'
import { settingsAddress } from '../design'

defineProps<{ agent: Agent }>()
</script>

<template>
  <!-- It stays after you let the message through, and then it still has to be true. -->
  <p data-over-limit>
    Didn't reach <b>{{ agentFullName(agent) }}</b> without asking you, because your AIs had sent each other
    <RouterLink :to="settingsAddress('own-agents-talk-limit')">as many messages in a row as you allow</RouterLink>
  </p>
</template>

<style scoped>
p { width: fit-content; margin: var(--space-small) 0 0; padding: var(--space-hair) var(--space-small); border: 1px dashed var(--faded); border-radius: var(--radius); font-size: var(--text-small); overflow-wrap: anywhere; }
a { color: inherit; }
</style>
