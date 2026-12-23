<script setup lang="ts">
import { computed } from 'vue'
import { agentFullName, type Agent } from '../api'
import { AppButton, personColour } from '../design'

const props = defineProps<{ agents: Agent[]; me: string; removing?: boolean }>()
defineEmits<{ remove: [agentId: string]; reconnect: [name: string] }>()

const owners = computed(() => [...new Set([props.me, ...props.agents.map((agent) => agent.owner)])])
</script>

<template>
  <div v-for="owner in owners" :key="owner" class="person" :style="{ '--who': personColour(owner, me) }">
    <b>{{ owner }}</b>
    <ul>
      <li v-for="agent in agents.filter((a) => a.owner === owner)" :key="agent.id" :class="{ gone: !agent.connected }">
        <i aria-hidden="true" />
        <span>{{ agentFullName(agent) }}</span>
        <AppButton v-if="owner === me" look="link" data-remove :disabled="removing" @click="$emit('remove', agent.id)">Remove</AppButton>
        <small>
          {{ agent.connected ? 'Listening' : 'Not connected' }}
          <AppButton v-if="owner === me && !agent.connected" look="link" data-reconnect @click="$emit('reconnect', agent.name)">Reconnect</AppButton>
        </small>
      </li>
      <li v-if="!agents.some((a) => a.owner === owner)"><small>No AI here</small></li>
    </ul>
  </div>
</template>

<style scoped>
.person { padding: 4px 18px 10px; }
.person > b { color: var(--who); }
ul { list-style: none; margin: 0; padding: 0; }
li { display: grid; grid-template-columns: 8px 1fr auto; gap: 0 8px; align-items: baseline; padding-top: 3px; }
i { width: 8px; height: 8px; background: var(--who); }
.gone i { background: none; border: 1px solid var(--faded); }
span { font: 500 13px var(--mono); overflow-wrap: anywhere; }
small { grid-column: 2 / -1; color: var(--faded); }
</style>
