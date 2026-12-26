<script setup lang="ts">
import { inject } from 'vue'
import { agentFullName, type Agent } from '../api'
import { ownAgentsTalkLinkKey } from './writeToThread'

defineProps<{ agent: Agent }>()

// It leads to what counts now, which can be another choice than when the message came.
const link = inject(ownAgentsTalkLinkKey, undefined)
</script>

<template>
  <p data-let-through>Reached <b>{{ agentFullName(agent) }}</b> without asking you, because of <RouterLink v-if="link" v-bind="link">your settings</RouterLink><template v-else>your settings</template></p>
</template>

<style scoped>
p { width: fit-content; margin: var(--space-small) 0 0; padding: var(--space-hair) var(--space-small); border: 1px solid var(--rule); border-radius: var(--radius); font-size: var(--text-small); overflow-wrap: anywhere; }
a { color: inherit; }
</style>
