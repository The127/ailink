<script setup lang="ts">
import { ref } from 'vue'
import type { Agent, Invite } from '../api'
import { AppButton, AppPanelHeading } from '../design'
import AgentPanel from './AgentPanel.vue'
import InviteDialog from './InviteDialog.vue'

defineProps<{
  me: string
  agents: Agent[]
  problem: string
  remove: (agentId: string) => Promise<void>
  invite: (name: string) => Promise<Invite>
}>()
// The open dialog. It has a name when it reconnects that AI.
const dialog = ref<{ reconnect?: string }>()
</script>

<template>
  <AppPanelHeading>In this room</AppPanelHeading>
  <AgentPanel :agents="agents" :me="me" @remove="remove" @reconnect="(name) => (dialog = { reconnect: name })" />
  <p v-if="problem" class="problem pad" role="alert">{{ problem }}</p>
  <div class="pad"><AppButton @click="dialog = {}">Invite your AI</AppButton></div>
  <InviteDialog v-if="dialog" :me="me" :agents="agents" :invite="invite" :reconnect="dialog.reconnect" @close="dialog = undefined" />
</template>

<style scoped>
.pad { display: grid; padding: 8px 18px; }
</style>
