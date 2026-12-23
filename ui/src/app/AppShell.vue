<script setup lang="ts">
import { computed, toRef } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { RoomAgents, useAgents } from '../agents'
import { useLoadProblem } from '../api'
import { AppButton, AppCount, AppDrawer, useAddress, useNarrowScreen } from '../design'
import { FindRoomDialog, NewRoomDialog, useRooms, whenOpened } from '../rooms'
import { RoomThread, useQuestions } from '../thread'
import RoomsPanel from './RoomsPanel.vue'
import { useFindShortcut } from './useFindShortcut'
import { useTabTitle } from './useTabTitle'

const props = defineProps<{ me: string; logout: () => Promise<void> }>()

const roomsQuery = useRooms()
const rooms = roomsQuery.data
const roomsProblem = useLoadProblem(roomsQuery)
const route = useRoute()
const router = useRouter()
const narrow = useNarrowScreen()
const { shown: dialog, close: closeDialog } = useAddress('dialog')
// On a narrow screen the side columns open over the conversation.
const { shown: drawer, open: openDrawer, close: closeDrawer } = useAddress('drawer')

const currentId = computed(() => (route.params.roomId as string | undefined) || undefined)
const current = computed(() => rooms.value?.find((room) => room.id === currentId.value))
useTabTitle(() => current.value?.name)
// The panel lists the room's AIs, and the message box suggests their names.
const agentsQuery = useAgents(toRef(() => current.value?.id))
const agents = agentsQuery.data
const agentsProblem = useLoadProblem(agentsQuery)

const questions = useQuestions().data
// How many questions wait in each room.
const waiting = computed(() => {
  const counts = new Map<string, number>()
  for (const { roomId } of questions.value ?? []) counts.set(roomId, (counts.get(roomId) ?? 0) + 1)
  return counts
})
const waitingElsewhere = computed(() => (questions.value ?? []).filter(({ roomId }) => roomId !== currentId.value).length)

const roomsPanel = computed(() => ({
  ...props,
  rooms: rooms.value,
  problem: roomsProblem.value,
  waiting: waiting.value,
  currentId: currentId.value,
  replace: drawer.value !== undefined,
}))

// The room's own dialogs belong to the list of AIs, so a link to one opens that too.
const showsAgents = computed(() => drawer.value === 'agents' || /^(invite$|reconnect:)/.test(dialog.value ?? ''))
function closeAgents() {
  if (drawer.value) closeDrawer()
  else closeDialog()
}

// These dialogs take the place of a drawer, so that going back leads to the conversation.
function openDialog(value: 'find' | 'new-room') {
  void router.push({ query: { dialog: value }, replace: drawer.value !== undefined })
}

useFindShortcut(() => openDialog('find'))

function show(roomId: string) {
  void router.replace(`/rooms/${roomId}`)
}
</script>

<template>
  <div class="app" :class="{ narrow }">
    <!-- Without a room there is no conversation, so on a narrow screen the rooms take its place. -->
    <div v-if="!narrow || !current" class="column">
      <RoomsPanel v-bind="roomsPanel" @find="openDialog('find')" @name="openDialog('new-room')" />
    </div>
    <main>
      <template v-if="current">
        <header>
          <div class="title">
            <h1>{{ current.name }}</h1>
            <p>{{ whenOpened(current) }}</p>
          </div>
          <template v-if="narrow">
            <AppButton look="quiet" @click="openDrawer('rooms')">
              Rooms <AppCount :count="waitingElsewhere" label="waiting for you in other rooms" />
            </AppButton>
            <AppButton look="quiet" @click="openDrawer('agents')">AIs</AppButton>
          </template>
        </header>
        <RoomThread :room-id="current.id" :me="me" :agents="agents ?? []" :questions="questions ?? []" />
      </template>
      <p v-else-if="rooms" class="nothing">
        {{ currentId ? "There's no such room." : rooms.length ? 'Pick a room.' : 'No rooms yet. Open one for the problem at hand.' }}
      </p>
      <p v-else-if="!roomsProblem" class="nothing" role="status">Loading the rooms.</p>
    </main>
    <!-- The key starts over in every room. -->
    <aside v-if="current && !narrow" aria-label="In this room">
      <RoomAgents :key="current.id" :room-id="current.id" :me="me" :agents="agents" :load-problem="agentsProblem" />
    </aside>
    <AppDrawer v-if="narrow && current && drawer === 'rooms'" label="Rooms" side="left" @close="closeDrawer">
      <RoomsPanel v-bind="roomsPanel" @find="openDialog('find')" @name="openDialog('new-room')" />
    </AppDrawer>
    <AppDrawer v-if="narrow && current && showsAgents" label="In this room" side="right" @close="closeAgents">
      <RoomAgents :key="current.id" :room-id="current.id" :me="me" :agents="agents" :load-problem="agentsProblem" />
    </AppDrawer>
    <FindRoomDialog v-if="dialog === 'find'" :rooms="rooms ?? []" @picked="show" @close="closeDialog" />
    <NewRoomDialog v-if="dialog === 'new-room'" @opened="show" @close="closeDialog" />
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
