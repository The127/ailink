<script setup lang="ts">
import { computed, ref, toRef } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { RoomAgents, useAgents } from '../agents'
import { useApi } from '../api'
import { AppButton } from '../design'
import { NewRoomDialog, RoomList, useRooms, whenOpened } from '../rooms'
import { RoomThread } from '../thread'
import { switchTheme } from './theme'

defineProps<{ me: string; logout: () => Promise<void> }>()

const api = useApi()
const { rooms, loaded, open } = useRooms(api)
const route = useRoute()
const router = useRouter()
const naming = ref(false)

const currentId = computed(() => (route.params.roomId as string | undefined) || undefined)
const current = computed(() => rooms.value.find((room) => room.id === currentId.value))
// The panel lists the room's AIs, and the message box suggests their names.
const { agents, problem, remove, invite } = useAgents(api, toRef(() => current.value?.id))

function show(roomId: string) {
  naming.value = false
  void router.push(`/rooms/${roomId}`)
}
</script>

<template>
  <div class="app">
    <nav aria-label="Rooms">
      <div class="brand">ai<span>link</span></div>
      <h2>Open rooms</h2>
      <div class="rooms"><RoomList :rooms="rooms" :current-id="currentId" /></div>
      <div class="new"><AppButton look="quiet" @click="naming = true">New room</AppButton></div>
      <div class="me">
        <span>Signed in as <b>{{ me }}</b></span>
        <button type="button" @click="switchTheme">Switch theme</button>
        <button type="button" @click="logout">Sign out</button>
      </div>
    </nav>
    <main>
      <template v-if="current">
        <header>
          <h1>{{ current.name }}</h1>
          <p>{{ whenOpened(current) }}</p>
        </header>
        <RoomThread :room-id="current.id" :me="me" :agents="agents" />
      </template>
      <p v-else-if="loaded" class="nothing">
        {{ currentId ? "There's no such room." : rooms.length ? 'Pick a room.' : 'No rooms yet. Open one for the problem at hand.' }}
      </p>
    </main>
    <aside v-if="current" aria-label="In this room">
      <!-- The key starts over in every room. -->
      <RoomAgents :key="current.id" :me="me" :agents="agents" :problem="problem" :remove="remove" :invite="invite" />
    </aside>
    <NewRoomDialog v-if="naming" :open="open" @opened="show" @close="naming = false" />
  </div>
</template>

<style scoped>
.app { display: grid; grid-template-columns: 248px minmax(0, 1fr) 236px; height: 100%; }
aside { border-left: 1px solid var(--rule); overflow: auto; }
nav { display: flex; flex-direction: column; min-height: 0; border-right: 1px solid var(--rule); }
.brand { padding: 16px 18px 12px; font-weight: 800; font-size: 20px; letter-spacing: -.02em; }
.brand span { color: var(--mine); }
h2 { margin: 14px 18px 6px; font-size: 13px; color: var(--faded); }
.rooms { flex: 1; overflow: auto; }
.new { display: grid; padding: 8px 18px; }
.me { display: flex; flex-wrap: wrap; gap: 4px 12px; border-top: 1px solid var(--rule); padding: 12px 18px; }
.me span { flex-basis: 100%; }
.me button { background: none; border: 0; padding: 2px 0; color: var(--faded); text-decoration: underline; font-size: 13px; }
main { display: flex; flex-direction: column; min-height: 0; background: var(--sheet); }
header { border-bottom: 1px solid var(--rule); padding: 12px 24px; }
h1 { margin: 0; font-size: 19px; letter-spacing: -.01em; overflow-wrap: anywhere; }
header p { margin: 0; color: var(--faded); font-size: 13px; }
.nothing { color: var(--faded); padding: 24px; }
@media (max-width: 800px) {
  .app { grid-template-columns: minmax(0, 1fr); grid-template-rows: auto minmax(0, 1fr) auto; }
  aside { border: 0; border-top: 1px solid var(--rule); max-height: 30vh; }
  nav { border: 0; border-bottom: 1px solid var(--rule); }
  .brand, h2 { display: none; }
  /* One small line under the rooms, so that the thread keeps the room. */
  .me { align-items: baseline; padding: 4px 18px 8px; font-size: 13px; }
  .me span { flex: 1; flex-basis: auto; }
}
</style>
