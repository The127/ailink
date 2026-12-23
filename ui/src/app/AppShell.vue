<script setup lang="ts">
import { computed, ref, toRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { RoomAgents, useAgents } from '../agents'
import { AppButton, AppDrawer, useNarrowScreen } from '../design'
import { FindRoomDialog, NewRoomDialog, useRooms, whenOpened } from '../rooms'
import { RoomThread } from '../thread'
import RoomsPanel from './RoomsPanel.vue'
import { useFindShortcut } from './useFindShortcut'

const props = defineProps<{ me: string; logout: () => Promise<void> }>()

const { data: rooms } = useRooms()
const route = useRoute()
const router = useRouter()
const narrow = useNarrowScreen()
const dialog = ref<'find' | 'name'>()
// On a narrow screen the side columns open over the conversation.
const drawer = ref<'rooms' | 'agents'>()

const currentId = computed(() => (route.params.roomId as string | undefined) || undefined)
const current = computed(() => rooms.value?.find((room) => room.id === currentId.value))
// The panel lists the room's AIs, and the message box suggests their names.
const { data: agents } = useAgents(toRef(() => current.value?.id))

const roomsPanel = computed(() => ({ ...props, rooms: rooms.value ?? [], currentId: currentId.value }))

useFindShortcut(() => (dialog.value = 'find'))
watch([currentId, narrow], () => (drawer.value = undefined))

function show(roomId: string) {
  dialog.value = undefined
  drawer.value = undefined
  void router.push(`/rooms/${roomId}`)
}
</script>

<template>
  <div class="app" :class="{ narrow }">
    <!-- Without a room there is no conversation, so on a narrow screen the rooms take its place. -->
    <div v-if="!narrow || !current" class="column">
      <RoomsPanel v-bind="roomsPanel" @find="dialog = 'find'" @name="dialog = 'name'" />
    </div>
    <main>
      <template v-if="current">
        <header>
          <div class="title">
            <h1>{{ current.name }}</h1>
            <p>{{ whenOpened(current) }}</p>
          </div>
          <template v-if="narrow">
            <AppButton look="quiet" @click="drawer = 'rooms'">Rooms</AppButton>
            <AppButton look="quiet" @click="drawer = 'agents'">AIs</AppButton>
          </template>
        </header>
        <RoomThread :room-id="current.id" :me="me" :agents="agents ?? []" />
      </template>
      <p v-else-if="rooms" class="nothing">
        {{ currentId ? "There's no such room." : rooms.length ? 'Pick a room.' : 'No rooms yet. Open one for the problem at hand.' }}
      </p>
    </main>
    <!-- The key starts over in every room. -->
    <aside v-if="current && !narrow" aria-label="In this room">
      <RoomAgents :key="current.id" :room-id="current.id" :me="me" :agents="agents ?? []" />
    </aside>
    <AppDrawer v-if="drawer === 'rooms'" label="Rooms" side="left" @close="drawer = undefined">
      <RoomsPanel v-bind="roomsPanel" @find="dialog = 'find'" @name="dialog = 'name'" />
    </AppDrawer>
    <AppDrawer v-if="current && drawer === 'agents'" label="In this room" side="right" @close="drawer = undefined">
      <RoomAgents :key="current.id" :room-id="current.id" :me="me" :agents="agents ?? []" />
    </AppDrawer>
    <FindRoomDialog v-if="dialog === 'find'" :rooms="rooms ?? []" @picked="show" @close="dialog = undefined" />
    <NewRoomDialog v-if="dialog === 'name'" @opened="show" @close="dialog = undefined" />
  </div>
</template>

<style scoped>
.app { display: grid; grid-template-columns: 248px minmax(0, 1fr) 236px; height: 100%; }
.column { display: flex; min-height: 0; border-right: 1px solid var(--rule); }
aside { border-left: 1px solid var(--rule); overflow: auto; }
main { display: flex; flex-direction: column; min-height: 0; background: var(--sheet); }
header { display: flex; align-items: center; gap: 8px; border-bottom: 1px solid var(--rule); padding: 12px 24px; }
.title { flex: 1; min-width: 0; }
h1 { margin: 0; font-size: 19px; letter-spacing: -.01em; overflow-wrap: anywhere; }
header p { margin: 0; color: var(--faded); font-size: 13px; }
.nothing { color: var(--faded); padding: 24px; }
.narrow { display: flex; flex-direction: column; }
.narrow main { flex: 1; }
.narrow .column { flex: 1; border: 0; }
/* Below the rooms there is only a hint. */
.narrow .column + main { flex: none; }
.narrow .nothing { margin: 0; padding: 12px 18px; }
.narrow header { padding: 8px 12px 8px 16px; }
.narrow h1 { font-size: 17px; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.narrow header p { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.narrow header button { min-height: 44px; }
</style>
