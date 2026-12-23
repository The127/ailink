<script setup lang="ts">
import type { Room } from '../api'
import { whenOpened } from './whenOpened'

// With replace, the back button skips the address the list was opened from.
defineProps<{ rooms: Room[]; currentId?: string; replace?: boolean }>()
</script>

<template>
  <ul>
    <li v-for="room in rooms" :key="room.id">
      <RouterLink :to="`/rooms/${room.id}`" :replace="replace" :aria-current="room.id === currentId ? 'page' : undefined">
        <b>{{ room.name }}</b>
        <small>{{ whenOpened(room) }}</small>
      </RouterLink>
    </li>
  </ul>
</template>

<style scoped>
ul { list-style: none; margin: 0; padding: 0; }
a { display: block; padding: 8px 18px; color: inherit; text-decoration: none; }
a:hover { background: var(--well); }
a[aria-current="page"] { background: var(--sheet); box-shadow: inset 3px 0 var(--ink); }
b { display: block; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
small { color: var(--faded); font-size: 13px; }
</style>
