<script setup lang="ts">
import { computed, provide, toRef, useTemplateRef, watch } from 'vue'
import { useApi, type Agent, type OpenQuestion, type PermissionRequest } from '../api'
import { useAddress } from '../design'
import DeleteMessage from './DeleteMessage.vue'
import MessageComposer from './MessageComposer.vue'
import MessageList from './MessageList.vue'
import { useReadQuestionsAgain } from './useQuestions'
import { useThread } from './useThread'
import WaitingQuestions from './WaitingQuestions.vue'
import { roomIdKey } from './writeToThread'

const props = defineProps<{ roomId: string; me: string; agents: Agent[]; questions: OpenQuestion[]; permissionRequests: PermissionRequest[] }>()
const emit = defineEmits<{ read: [messageId: string] }>()
const api = useApi()
provide(roomIdKey, toRef(props, 'roomId'))
const { history, news, newestId, older, lost, firstUnreadId, loadOlder } = useThread(api, toRef(props, 'roomId'))
const waiting = computed(() => props.questions.filter((question) => question.roomId === props.roomId))
const waitingPermissions = computed(() => props.permissionRequests.filter((request) => request.roomId === props.roomId))

const { open } = useAddress('dialog')
const askToDelete = (messageId: string) => open(`delete:${messageId}`)

const composer = useTemplateRef('composer')

const readQuestionsAgain = useReadQuestionsAgain()
watch(newestId, readQuestionsAgain)
</script>

<template>
  <p v-if="lost" class="lost" role="status">Can't reach the server. Trying again.</p>
  <!-- The key keeps one room's place in the thread out of the next. -->
  <MessageList
    :key="roomId"
    :history="history"
    :news="news"
    :older="older"
    :first-unread-id="firstUnreadId"
    :me="me"
    :agents="agents"
    @load-older="loadOlder"
    @read="emit('read', $event)"
    @reply="composer?.startReply($event)"
    @delete="askToDelete"
  />
  <DeleteMessage :key="roomId" :room-id="roomId" :messages="[...history, ...news]" :me="me" />
  <WaitingQuestions :questions="waiting" :permission-requests="waitingPermissions" :me="me" />
  <!-- The key gives every room its own draft. -->
  <MessageComposer :key="roomId" ref="composer" :room-id="roomId" :agents="agents" :messages="[...history, ...news]" />
</template>

<style scoped>
.lost { margin: 0; padding: var(--space-small) var(--space-wide); background: var(--wait); color: var(--wait-ink); font-weight: 700; }
</style>
