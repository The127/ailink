<script setup lang="ts">
import { MicIcon, MicOffIcon } from '@lucide/vue'
import { AppButton, AppIcon } from '../design'
import type { Dictation } from './useDictation'

defineProps<{ dictation: Dictation }>()
</script>

<template>
  <AppButton v-if="dictation.supported" class="dictate" look="quiet" :aria-pressed="dictation.listening" :title="dictation.listening ? 'Stop dictating' : 'Dictate'" @click="dictation.toggle">
    <AppIcon :icon="dictation.listening ? MicOffIcon : MicIcon" /><span class="name">{{ dictation.listening ? 'Stop dictating' : 'Dictate' }}</span>
  </AppButton>
</template>

<style scoped>
/* Where the row has no room for the name next to the other buttons, only the icon
   shows. The row has to be a container. */
@container (max-width: 420px) {
  .dictate { min-width: 36px; padding-inline: var(--space-small); }
  .dictate .icon { margin: 0; }
  .name { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
}
</style>
