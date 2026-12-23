<script setup lang="ts">
import { ArchiveIcon, ArchiveRestoreIcon } from '@lucide/vue'
import { computed } from 'vue'
import type { Room } from '../api'
import { AppButton, AppIcon, useNarrowScreen } from '../design'
import { whenClosed, whenOpened } from './roomHistory'
import { useCloseRoom } from './useRooms'

const props = defineProps<{ room: Room }>()

const narrow = useNarrowScreen()
const closed = computed(() => Boolean(props.room.closedAt))
const { mutate: change, isPending: busy, error, variables } = useCloseRoom()
const problem = computed(() => error.value && `The room wasn't ${variables.value?.closed ? 'closed' : 'reopened'}: ${error.value.message}`)

// The button isn't disabled meanwhile, because it would lose the keyboard focus.
function toggle() {
  if (!busy.value) change({ roomId: props.room.id, closed: !closed.value })
}
</script>

<template>
  <header :class="{ stacked: narrow }">
    <div class="title">
      <h1>{{ room.name }}</h1>
      <p>{{ whenOpened(room) }}</p>
      <p v-if="closed">{{ whenClosed(room) }}</p>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
    </div>
    <slot />
    <AppButton look="quiet" @click="toggle"><AppIcon :icon="closed ? ArchiveRestoreIcon : ArchiveIcon" />{{ closed ? 'Reopen room' : 'Close room' }}</AppButton>
  </header>
</template>

<style scoped>
header { display: flex; align-items: center; gap: var(--space-small); border-bottom: 1px solid var(--rule); padding: var(--space-medium) var(--space-wide); }
.title { flex: 1; min-width: 0; }
h1 { margin: 0; font-size: var(--text-title); letter-spacing: -.01em; overflow-wrap: anywhere; }
p:not(.problem) { margin: 0; color: var(--faded); font-size: var(--text-small); }
.problem { margin: 0; font-size: var(--text-small); overflow-wrap: anywhere; }
/* The buttons get a line of their own, so that the name keeps the width. */
.stacked { flex-wrap: wrap; padding: var(--space-small) var(--space-medium) var(--space-small) var(--space-large); }
.stacked .title { flex-basis: 100%; }
.stacked h1 { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.stacked p:not(.problem) { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
/* Tighter, so that all three with their icons fit on one line of a 360px wide phone. */
.stacked :deep(button) { min-height: 44px; padding-inline: var(--space-small); }
</style>
