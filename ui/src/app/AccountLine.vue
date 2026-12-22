<script setup lang="ts">
import { switchTheme } from './theme'

defineProps<{ me: string; logout: () => Promise<void> }>()
</script>

<template>
  <div class="me">
    <span>Signed in as <b>{{ me }}</b></span>
    <button type="button" @click="switchTheme">Switch theme</button>
    <button type="button" @click="logout">Sign out</button>
  </div>
</template>

<style scoped>
.me { display: flex; flex-wrap: wrap; gap: 4px 12px; border-top: 1px solid var(--rule); padding: 12px 18px; }
.me span { flex-basis: 100%; }
.me button { background: none; border: 0; padding: 2px 0; color: var(--faded); text-decoration: underline; font-size: 13px; }
@media (max-width: 800px) {
  /* One small line under the rooms, so that the thread keeps the room. */
  .me { align-items: baseline; padding: 4px 18px 8px; font-size: 13px; }
  .me span { flex: 1; flex-basis: auto; }
}
</style>
