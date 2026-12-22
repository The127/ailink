<script setup lang="ts">
import { toRef } from 'vue'
import { useApi, type Agent } from '../api'
import { draftKey } from './drafts'
import MessageComposer from './MessageComposer.vue'
import MessageList from './MessageList.vue'
import { useThread } from './useThread'

const props = defineProps<{ roomId: string; me: string; agents: Agent[] }>()
const api = useApi()
const { messages, lost } = useThread(api, toRef(props, 'roomId'))
</script>

<template>
  <p v-if="lost" class="lost" role="status">Can't reach the server. Trying again.</p>
  <MessageList :messages="messages" :me="me" :approve="(messageId, agent) => api.approve(roomId, messageId, agent)" />
  <!-- The key gives every room its own draft. -->
  <MessageComposer :key="roomId" :agents="agents" :send="(text) => api.post(roomId, text)" :draft-key="draftKey(me, roomId)" />
</template>

<style scoped>
.lost { margin: 0; padding: 6px 24px; background: var(--wait); color: var(--wait-ink); font-weight: 700; }
</style>
