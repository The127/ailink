<script setup lang="ts">
import { computed } from 'vue'
import type { Room } from '../api'
import { AppDialog, AppSearchList } from '../design'

const props = defineProps<{ rooms: Room[] }>()
const emit = defineEmits<{ picked: [roomId: string]; close: [] }>()

const options = computed(() => props.rooms.map(({ id, name, closedAt }) => ({ id, name, note: closedAt ? 'Closed' : undefined })))
</script>

<template>
  <AppDialog title="Find a room" @close="emit('close')">
    <AppSearchList label="Room name" :options="options" nothing="No room has that in its name." @pick="(roomId) => emit('picked', roomId)" />
  </AppDialog>
</template>
