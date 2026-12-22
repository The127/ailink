<script setup lang="ts">
import { ref } from 'vue'
import { useApi } from '../api'
import { AppButton } from '../design'
import AgentPanel from './AgentPanel.vue'
import InviteDialog from './InviteDialog.vue'
import { useAgents } from './useAgents'

const props = defineProps<{ roomId: number; me: string }>()
const { agents, problem, remove, invite } = useAgents(useApi(), props.roomId)
const inviting = ref(false)
</script>

<template>
  <h2>In this room</h2>
  <AgentPanel :agents="agents" :me="me" @remove="remove" />
  <p v-if="problem" class="problem pad" role="alert">{{ problem }}</p>
  <div class="pad"><AppButton @click="inviting = true">Invite your AI</AppButton></div>
  <InviteDialog v-if="inviting" :me="me" :agents="agents" :invite="invite" @close="inviting = false" />
</template>

<style scoped>
h2 { margin: 14px 18px 6px; font-size: 13px; color: var(--faded); }
.pad { display: grid; padding: 8px 18px; }
</style>
