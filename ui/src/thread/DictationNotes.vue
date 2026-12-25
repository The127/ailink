<!-- What dictation says above a message box's buttons: that it listens and where the
     speech goes, what went wrong, and the question before the first use. -->
<script setup lang="ts">
import { AppButton, AppDialog, AppDialogActions } from '../design'
import type { Dictation } from './useDictation'

defineProps<{ dictation: Dictation }>()
</script>

<template>
  <!-- It is here also while nothing listens, because a screen reader only announces what is added to it. -->
  <p class="listening" role="status">{{ !dictation.listening ? '' : dictation.way === 'device' ? 'Listening. Your speech stays on this device.' : "Listening. Your browser may send your speech to its maker's server." }}</p>
  <p v-if="dictation.problem" class="problem" role="alert">{{ dictation.problem }}</p>
  <AppDialog v-if="dictation.asking" title="Dictate a message" @close="dictation.cancel">
    <p>Your browser turns your speech into words. {{ dictation.way === 'device' ? 'What you say stays on this device.' : "Your browser may send what you say to its maker's server." }}</p>
    <p>The words go into the message box. You send them yourself.</p>
    <AppDialogActions>
      <AppButton look="quiet" @click="dictation.cancel">Cancel</AppButton>
      <AppButton look="solid" @click="dictation.agree">Start dictating</AppButton>
    </AppDialogActions>
  </AppDialog>
</template>

<style scoped>
.listening, .problem { padding: 0 var(--space-medium); }
.listening { margin: 0; color: var(--faded); font-size: var(--text-small); }
.problem { margin: var(--space-tight) 0 0; }
</style>
