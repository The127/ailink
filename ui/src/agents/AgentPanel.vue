<script setup lang="ts">
import { computed } from 'vue'
import { agentFullName, type Agent } from '../api'
import { AppAgentIcon, AppButton, personColour } from '../design'

const props = defineProps<{ agents: Agent[]; me: string; removing?: boolean }>()
defineEmits<{ remove: [agentId: string]; reconnect: [name: string]; chat: [name: string] }>()

const owners = computed(() => [...new Set([props.me, ...props.agents.map((agent) => agent.owner)])])

function stateOf(agent: Agent) {
  if (!agent.connected) return 'Not connected'
  return agent.gotMessageIds?.length ? 'Listening, got a mention' : 'Listening'
}
</script>

<template>
  <div v-for="owner in owners" :key="owner" class="person" :style="{ '--who': personColour(owner, me) }">
    <b>{{ owner }}</b>
    <ul>
      <li v-for="agent in agents.filter((a) => a.owner === owner)" :key="agent.id" :class="{ gone: !agent.connected }">
        <AppAgentIcon />
        <span>{{ agentFullName(agent) }}</span>
        <AppButton v-if="owner === me" look="link" data-remove :disabled="removing" @click="$emit('remove', agent.id)">Remove</AppButton>
        <small>
          {{ stateOf(agent) }}
          <AppButton v-if="owner === me && !agent.connected" look="link" data-reconnect @click="$emit('reconnect', agent.name)">Reconnect</AppButton>
        </small>
        <div v-if="owner === me" class="chat">
          <AppButton look="link" data-chat :aria-label="`Private chat with ${agentFullName(agent)}`" @click="$emit('chat', agent.name)">Private chat</AppButton>
          <strong v-if="agent.privateNews">{{ agent.privateNews }} new</strong>
        </div>
      </li>
      <li v-if="!agents.some((a) => a.owner === owner)"><small>No AI here</small></li>
    </ul>
  </div>
</template>

<style scoped>
.person { padding: var(--space-tight) var(--space-large) var(--space-small); }
.person > b { color: var(--who); }
ul { list-style: none; margin: 0; padding: 0; }
li { display: grid; grid-template-columns: 14px 1fr auto; gap: 0 var(--space-small); align-items: baseline; padding-top: var(--space-tight); }
svg { position: relative; top: 2px; color: var(--who); }
.gone svg { color: var(--faded); }
span { font: 500 var(--text-small) var(--mono); overflow-wrap: anywhere; }
small { grid-column: 2 / -1; color: var(--faded); }
strong { color: var(--mine); font-size: var(--text-small); }
.chat { display: flex; align-items: center; gap: var(--space-small); grid-column: 2 / -1; }
</style>
