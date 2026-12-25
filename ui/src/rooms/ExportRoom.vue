<script setup lang="ts">
import { DownloadIcon } from '@lucide/vue'
import type { Room } from '../api'
import { AppButton, AppIcon } from '../design'
import { useExportRoom } from './useExportRoom'

const props = defineProps<{ room: Room }>()

const { mutate, isPending, error } = useExportRoom()

function exportOnce() {
  if (!isPending.value) mutate(props.room)
}
</script>

<template>
  <div class="export">
    <AppButton look="quiet" @click="exportOnce"><AppIcon :icon="DownloadIcon" />Export as Markdown</AppButton>
    <p v-if="isPending" class="note" role="status">Exporting the room.</p>
    <p v-if="error" class="problem note" role="alert">The room wasn't exported: {{ error.message }}</p>
  </div>
</template>

<style scoped>
.export { display: grid; gap: var(--space-small); padding: var(--space-small) var(--space-large) var(--space-large); overflow-wrap: anywhere; }
.note { margin: 0; font-size: var(--text-small); }
</style>
