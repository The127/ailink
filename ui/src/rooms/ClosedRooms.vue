<script setup lang="ts">
import { computed } from 'vue'
import type { Room } from '../api'
import { AppCount, AppUnreadMark } from '../design'
import RoomList from './RoomList.vue'

const props = defineProps<{ rooms: Room[]; waiting: Map<string, number>; currentId?: string; replace?: boolean }>()

const waitingInAll = computed(() => props.rooms.reduce((sum, room) => sum + (props.waiting.get(room.id) ?? 0), 0))
const unreadInAny = computed(() => props.rooms.some((room) => room.unread))
</script>

<template>
  <details>
    <summary>
      Closed rooms
      <AppUnreadMark v-if="unreadInAny" label="new messages in closed rooms" />
      <AppCount :count="waitingInAll" label="waiting for you in closed rooms" />
    </summary>
    <RoomList :rooms="rooms" :waiting="waiting" :current-id="currentId" :replace="replace" />
  </details>
</template>

<style scoped>
/* It looks like the heading above the open rooms. */
summary { margin: var(--space-small) var(--space-large) var(--space-tight); padding: var(--space-tight) 0; font-size: var(--text-small); font-weight: 700; color: var(--faded); cursor: pointer; }
</style>
