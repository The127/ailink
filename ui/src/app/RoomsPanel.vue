<script setup lang="ts">
import { MessageSquarePlusIcon, MessageSquareTextIcon, SearchIcon, SettingsIcon } from '@lucide/vue'
import { computed } from 'vue'
import type { Room } from '../api'
import { AppButton, AppIcon, AppPanelHeading } from '../design'
import { ClosedRooms, RoomList } from '../rooms'
import AccountLine from './AccountLine.vue'
import { findShortcut } from './useFindShortcut'

const props = defineProps<{ me: string; logout: () => Promise<void>; rooms?: Room[]; problem: string; waiting: Map<string, number>; currentId?: string; replace?: boolean }>()
const emit = defineEmits<{ find: []; search: []; name: [] }>()

const openRooms = computed(() => (props.rooms ?? []).filter((room) => !room.closedAt))
const closedRooms = computed(() => (props.rooms ?? []).filter((room) => room.closedAt))
</script>

<template>
  <nav aria-label="Rooms">
    <div class="brand">ai<span>link</span></div>
    <AppPanelHeading>Open rooms</AppPanelHeading>
    <p v-if="problem" class="problem" role="status">The rooms can't be loaded: {{ problem }}. Trying again.</p>
    <div class="rooms">
      <RoomList :rooms="openRooms" :waiting="waiting" :current-id="currentId" :replace="replace" />
      <ClosedRooms v-if="closedRooms.length" :rooms="closedRooms" :waiting="waiting" :current-id="currentId" :replace="replace" />
    </div>
    <div class="actions">
      <AppButton look="quiet" @click="emit('find')"><AppIcon :icon="SearchIcon" />Find a room <kbd>{{ findShortcut }}</kbd></AppButton>
      <AppButton look="quiet" @click="emit('search')"><AppIcon :icon="MessageSquareTextIcon" />Search messages</AppButton>
      <AppButton look="quiet" @click="emit('name')"><AppIcon :icon="MessageSquarePlusIcon" />New room</AppButton>
      <RouterLink to="/settings" :replace="replace"><AppIcon :icon="SettingsIcon" />Settings</RouterLink>
    </div>
    <AccountLine :me="me" :logout="logout" />
  </nav>
</template>

<style scoped>
nav { display: flex; flex: 1; flex-direction: column; min-width: 0; min-height: 0; }
.brand { padding: var(--space-large) var(--space-large) var(--space-medium); font-weight: 800; font-size: var(--text-title); letter-spacing: -.02em; }
.brand span { color: var(--mine); }
.problem { margin: 0; padding: var(--space-tight) var(--space-large) var(--space-small); font-size: var(--text-small); overflow-wrap: anywhere; }
.rooms { flex: 1; overflow: auto; }
.actions { display: grid; gap: var(--space-small); padding: var(--space-small) var(--space-large); }
.actions a { border: 1px solid var(--rule); border-radius: var(--radius); padding: var(--space-tight) var(--space-large); min-height: 36px; color: inherit; font-weight: 500; text-align: center; text-decoration: none; }
.actions a[aria-current] { border-color: var(--ink); }
kbd { margin-left: var(--space-small); color: var(--faded); font: var(--text-small) var(--mono); }
/* A device without a mouse mostly has no keyboard either. */
@media (hover: none) { kbd { display: none; } }
</style>
