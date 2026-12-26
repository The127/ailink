<script setup lang="ts">
import { MessagesSquareIcon, UsersIcon } from '@lucide/vue'
import { computed, provide, toRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { RoomAgents, useAgents } from '../agents'
import { useLoadProblem } from '../api'
import { AppButton, AppCount, AppDrawer, AppIcon, AppUnreadMark, useAddress, useNarrowScreen } from '../design'
import { DeleteRoom, RoomMembers } from '../members'
import { ExportRoom, FindRoomDialog, NewRoomDialog, RoomHeader, SearchMessagesDialog, useReadPosition, useReadRoomsAgain, useRooms } from '../rooms'
import { RoomChoice, SettingsPage, useOwnAgentsTalkLink } from '../settings'
import { ownAgentsTalkLinkKey, PrivateChat, RoomThread, usePermissionRequests, useQuestions } from '../thread'
import RoomsPanel from './RoomsPanel.vue'
import { useFindShortcut } from './useFindShortcut'
import { useMentionNotifications } from './useMentionNotifications'
import { usePrivateNotifications } from './usePrivateNotifications'
import { useTabTitle } from './useTabTitle'

const props = defineProps<{ me: string; logout: () => Promise<void> }>()

const roomsQuery = useRooms()
const rooms = roomsQuery.data
const readUpTo = useReadPosition()
const readRoomsAgain = useReadRoomsAgain()
const roomsProblem = useLoadProblem(roomsQuery)
const route = useRoute()
const router = useRouter()
const narrow = useNarrowScreen()
const { shown: dialog, close: closeDialog } = useAddress('dialog')
// On a narrow screen the side columns open over the conversation.
const { shown: drawer, open: openDrawer, close: closeDrawer } = useAddress('drawer')

const currentId = computed(() => (route.params.roomId as string | undefined) || undefined)
const current = computed(() => rooms.value?.find((room) => room.id === currentId.value))
const showsSettings = computed(() => route.path === '/settings')
// Without either there is nothing next to the rooms.
const showsContent = computed(() => showsSettings.value || current.value !== undefined)
useTabTitle(() => (showsSettings.value ? 'Settings' : current.value?.name))
useMentionNotifications(currentId, (roomId) => void router.push(`/rooms/${roomId}`))
usePrivateNotifications(props.me, (roomId, agent) => void router.push({ path: `/rooms/${roomId}`, query: { dialog: `private:${agent}` } }))
// The panel lists the room's AIs, and the message box suggests their names.
const agentsQuery = useAgents(toRef(() => current.value?.id))
const agents = agentsQuery.data
const agentsProblem = useLoadProblem(agentsQuery)
provide(ownAgentsTalkLinkKey, useOwnAgentsTalkLink(toRef(() => current.value?.id)))

// The address could name any AI, so only one of mine counts.
const privateAgent = computed(() => agents.value?.find((agent) => agent.owner === props.me && dialog.value === `private:${agent.name}`))
// What says that there is something new goes away without waiting for the next round.
function readPrivateNewsAgain() {
  void agentsQuery.refetch()
  void readRoomsAgain()
}
const hasPrivateNews = computed(() => agents.value?.some((agent) => agent.privateNews) ?? false)
// The chat goes away with its AI. If the address still named it, it would open
// again when the AI comes back. While the AIs are read, the list can be an old one from
// the last visit, without an AI that joined since.
watch(
  () => agents.value && !agentsQuery.isFetching.value && dialog.value?.startsWith('private:') && !privateAgent.value,
  (gone) => gone && closeDialog(),
)

const questions = useQuestions().data
const permissionRequests = usePermissionRequests().data
const everythingWaiting = computed(() => [...(questions.value ?? []), ...(permissionRequests.value ?? [])])
// How much waits for me in each room.
const waiting = computed(() => {
  const counts = new Map<string, number>()
  for (const { roomId } of everythingWaiting.value) counts.set(roomId, (counts.get(roomId) ?? 0) + 1)
  return counts
})
const waitingElsewhere = computed(() => everythingWaiting.value.filter(({ roomId }) => roomId !== currentId.value).length)

const roomsPanel = computed(() => ({
  ...props,
  rooms: rooms.value,
  problem: roomsProblem.value,
  waiting: waiting.value,
  currentId: currentId.value,
  replace: drawer.value !== undefined,
}))

// The room's own dialogs belong to the lists of people and AIs, so a link to one opens those too.
const showsAgents = computed(() => drawer.value === 'agents' || /^(invite$|invite-person$|remove-person:|hand-over$|take-over$|delete-room$|reconnect:)/.test(dialog.value ?? ''))
function closeAgents() {
  if (drawer.value) closeDrawer()
  else closeDialog()
}

// These dialogs take the place of a drawer, so that going back leads to the conversation.
function openDialog(value: 'find' | 'search' | 'new-room') {
  void router.push({ query: { dialog: value }, replace: drawer.value !== undefined })
}

useFindShortcut(() => openDialog('find'))

// The list of rooms still has the room until it is read again.
function leave() {
  void readRoomsAgain()
  void router.replace('/')
}

// I may be in another room by the time the server answers.
function leaveDeleted(roomId: string) {
  if (roomId === currentId.value) leave()
  else void readRoomsAgain()
}

function show(roomId: string) {
  void router.replace(`/rooms/${roomId}`)
}
</script>

<template>
  <div class="app" :class="{ narrow }">
    <!-- Without a room or the settings, on a narrow screen the rooms take their place. -->
    <div v-if="!narrow || !showsContent" class="column">
      <RoomsPanel v-bind="roomsPanel" @find="openDialog('find')" @search="openDialog('search')" @name="openDialog('new-room')" />
    </div>
    <main>
      <SettingsPage v-if="showsSettings">
        <AppButton v-if="narrow" look="quiet" @click="openDrawer('rooms')">
          <AppIcon :icon="MessagesSquareIcon" />Rooms <AppCount :count="waitingElsewhere" label="waiting for you" />
        </AppButton>
      </SettingsPage>
      <template v-else-if="current">
        <RoomHeader :key="current.id" :room="current">
          <template v-if="narrow">
            <AppButton look="quiet" @click="openDrawer('rooms')">
              <AppIcon :icon="MessagesSquareIcon" />Rooms <AppCount :count="waitingElsewhere" label="waiting for you in other rooms" />
            </AppButton>
            <AppButton look="quiet" @click="openDrawer('agents')"><AppIcon :icon="UsersIcon" />People <AppUnreadMark v-if="hasPrivateNews" label="new private messages" /></AppButton>
          </template>
        </RoomHeader>
        <RoomThread :room-id="current.id" :me="me" :agents="agents ?? []" :questions="questions ?? []" :permission-requests="permissionRequests ?? []" @read="readUpTo(current.id, $event)" />
      </template>
      <p v-else-if="rooms" class="nothing">
        {{ currentId ? "There's no such room." : rooms.length ? 'Pick a room.' : 'No rooms yet. Open one for the problem at hand.' }}
      </p>
      <p v-else-if="!roomsProblem" class="nothing" role="status">Loading the rooms.</p>
    </main>
    <!-- The key starts over in every room. -->
    <aside v-if="current && !narrow" aria-label="In this room">
      <RoomMembers :key="current.id" :room-id="current.id" :me="me" @left="leave" />
      <RoomAgents :key="current.id" :room-id="current.id" :me="me" :agents="agents" :load-problem="agentsProblem" />
      <RoomChoice :key="current.id" :room-id="current.id" />
      <ExportRoom :key="current.id" :room="current" />
      <DeleteRoom :key="current.id" :room="current" :me="me" :leave="leaveDeleted" />
    </aside>
    <AppDrawer v-if="narrow && showsContent && drawer === 'rooms'" label="Rooms" side="left" @close="closeDrawer">
      <RoomsPanel v-bind="roomsPanel" @find="openDialog('find')" @search="openDialog('search')" @name="openDialog('new-room')" />
    </AppDrawer>
    <AppDrawer v-if="narrow && current && showsAgents" label="In this room" side="right" @close="closeAgents">
      <RoomMembers :key="current.id" :room-id="current.id" :me="me" @left="leave" />
      <RoomAgents :key="current.id" :room-id="current.id" :me="me" :agents="agents" :load-problem="agentsProblem" />
      <RoomChoice :key="current.id" :room-id="current.id" />
      <ExportRoom :key="current.id" :room="current" />
      <DeleteRoom :key="current.id" :room="current" :me="me" :leave="leaveDeleted" />
    </AppDrawer>
    <!-- It comes after the drawer, so that it opens on top of it. -->
    <PrivateChat v-if="current && privateAgent" :key="privateAgent.id" :room-id="current.id" :agent="privateAgent" :me="me" :permission-requests="permissionRequests ?? []" @read="readPrivateNewsAgain" @close="closeDialog" />
    <FindRoomDialog v-if="dialog === 'find'" :rooms="rooms ?? []" @picked="show" @close="closeDialog" />
    <SearchMessagesDialog v-if="dialog === 'search'" @close="closeDialog" />
    <NewRoomDialog v-if="dialog === 'new-room'" @opened="show" @close="closeDialog" />
  </div>
</template>

<style scoped>
.app { display: grid; grid-template-columns: 248px minmax(0, 1fr) 236px; height: 100%; }
.column { display: flex; min-height: 0; border-right: 1px solid var(--rule); }
aside { border-left: 1px solid var(--rule); overflow: auto; }
main { display: flex; flex-direction: column; min-height: 0; background: var(--sheet); }
.nothing { color: var(--faded); padding: var(--space-wide); }
.narrow { display: flex; flex-direction: column; }
.narrow main { flex: 1; }
.narrow .column { flex: 1; border: 0; }
/* Below the rooms there is only a hint. */
.narrow .column + main { flex: none; }
.narrow .nothing { margin: 0; padding: var(--space-medium) var(--space-large); }
</style>
