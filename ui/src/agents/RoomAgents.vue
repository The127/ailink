<script setup lang="ts">
import { computed, ref, toRef } from 'vue'
import type { Agent } from '../api'
import { AppButton, AppPanelHeading } from '../design'
import AgentPanel from './AgentPanel.vue'
import InviteDialog from './InviteDialog.vue'
import { useRemoveAgent } from './useAgents'

const props = defineProps<{ roomId: string; me: string; agents: Agent[] }>()

const { mutate: remove, isPending: removing, error } = useRemoveAgent(toRef(props, 'roomId'))
const problem = computed(() => error.value && `The AI wasn't removed: ${error.value.message}`)
// The open dialog. It has a name when it reconnects that AI.
const dialog = ref<{ reconnect?: string }>()

function removeOnce(agentId: string) {
  if (!removing.value) remove(agentId)
}
</script>

<template>
  <AppPanelHeading>In this room</AppPanelHeading>
  <AgentPanel :agents="agents" :me="me" :removing="removing" @remove="removeOnce" @reconnect="(name) => (dialog = { reconnect: name })" />
  <p v-if="problem" class="problem pad" role="alert">{{ problem }}</p>
  <div class="pad"><AppButton @click="dialog = {}">Invite your AI</AppButton></div>
  <InviteDialog v-if="dialog" :room-id="roomId" :me="me" :agents="agents" :reconnect="dialog.reconnect" @close="dialog = undefined" />
</template>

<style scoped>
.pad { display: grid; padding: 8px 18px; }
</style>
