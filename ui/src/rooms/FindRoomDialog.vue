<script setup lang="ts">
import type { Room } from '../api'
import { AppDialog, AppSearchList } from '../design'

defineProps<{ rooms: Room[] }>()
const emit = defineEmits<{ picked: [roomId: string]; close: [] }>()
</script>

<template>
  <AppDialog title="Find a room" @close="emit('close')">
    <AppSearchList label="Room name" :options="rooms" nothing="No room has that in its name." @pick="(roomId) => emit('picked', roomId)" />
  </AppDialog>
</template>
