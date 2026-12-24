<script setup lang="ts">
import { BotPlusIcon } from '@lucide/vue'
import { computed, ref, toRef } from 'vue'
import type { Agent } from '../api'
import { AppButton, AppIcon, AppPanelHeading, useAddress } from '../design'
import AgentPanel from './AgentPanel.vue'
import InviteDialog from './InviteDialog.vue'
import { useRemoveAgent } from './useAgents'

// Without agents, they aren't loaded yet, and loadProblem says why if that failed.
const props = defineProps<{ roomId: string; me: string; agents?: Agent[]; loadProblem?: string }>()

const { mutate: remove, isPending: removing, error } = useRemoveAgent(toRef(props, 'roomId'))
const problem = computed(() => error.value && `Removing the AI failed: ${error.value.message}`)

const { shown: dialog, open, close } = useAddress('dialog')
// The AI to reconnect. The address could name any, so only one of mine counts.
const reconnected = computed(
  () => props.agents?.find((agent) => agent.owner === props.me && dialog.value === `reconnect:${agent.name}`)?.name,
)
// Only a click asks for a code at once. A link or a reload must not.
const clicked = ref('')

function reconnect(name: string) {
  clicked.value = name
  open(`reconnect:${name}`)
}

function removeOnce(agentId: string) {
  if (!removing.value) remove(agentId)
}
</script>

<template>
  <AppPanelHeading>AIs</AppPanelHeading>
  <p v-if="loadProblem" class="problem pad" role="status">The AIs can't be loaded: {{ loadProblem }}. Trying again.</p>
  <AgentPanel v-if="agents" :agents="agents" :me="me" :removing="removing" @remove="removeOnce" @reconnect="reconnect" @chat="open(`private:${$event}`)" />
  <p v-if="problem" class="problem pad" role="alert">{{ problem }}</p>
  <div class="pad"><AppButton @click="open('invite')"><AppIcon :icon="BotPlusIcon" />Invite your AI</AppButton></div>
  <InviteDialog
    v-if="dialog === 'invite' || reconnected"
    :room-id="roomId"
    :me="me"
    :agents="agents ?? []"
    :reconnect="reconnected"
    :at-once="reconnected !== undefined && reconnected === clicked"
    @close="close"
  />
</template>

<style scoped>
.pad { display: grid; margin: 0; padding: var(--space-small) var(--space-large); overflow-wrap: anywhere; }
</style>
