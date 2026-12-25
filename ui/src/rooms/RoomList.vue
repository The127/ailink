<script setup lang="ts">
import type { Room } from '../api'
import { AppCount, AppUnreadMark } from '../design'
import { whenOpened } from './roomHistory'

// With replace, the back button skips the address the list was opened from.
defineProps<{ rooms: Room[]; waiting: Map<string, number>; currentId?: string; replace?: boolean }>()

// The dot looks the same for both, so its name tells them apart.
const whatIsNew = (room: Room) => [room.unread && 'new messages', room.hasPrivateNews && 'new private messages'].filter(Boolean).join(', ')
</script>

<template>
  <ul>
    <li v-for="room in rooms" :key="room.id">
      <RouterLink :to="`/rooms/${room.id}`" :replace="replace" :aria-current="room.id === currentId ? 'page' : undefined">
        <span class="name">
          <b>{{ room.name }}</b>
          <AppUnreadMark v-if="whatIsNew(room)" :label="whatIsNew(room)" />
          <AppCount :count="waiting.get(room.id) ?? 0" label="waiting for you" />
        </span>
        <small v-if="room.invitedBy" class="invited">{{ room.invitedBy }} invited you</small>
        <small>{{ whenOpened(room) }}</small>
      </RouterLink>
    </li>
  </ul>
</template>

<style scoped>
ul { list-style: none; margin: 0; padding: 0; }
a { display: block; padding: var(--space-small) var(--space-large); color: inherit; text-decoration: none; }
a:hover { background: var(--well); }
a[aria-current="page"] { background: var(--sheet); box-shadow: inset 3px 0 var(--ink); }
.name { display: flex; align-items: center; gap: var(--space-small); }
b { flex: 1; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
small { display: block; color: var(--faded); font-size: var(--text-small); }
.invited { color: var(--mine); font-weight: 700; overflow-wrap: anywhere; }
</style>
