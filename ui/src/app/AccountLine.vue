<script setup lang="ts">
import { AppButton } from '../design'
import { switchTheme } from './theme'

defineProps<{ me: string; logout: () => Promise<void> }>()
</script>

<template>
  <div class="me">
    <span>Signed in as <b>{{ me }}</b></span>
    <AppButton look="link" @click="switchTheme">Switch theme</AppButton>
    <AppButton look="link" @click="logout">Sign out</AppButton>
  </div>
</template>

<style scoped>
.me { display: flex; flex-wrap: wrap; gap: 4px 12px; border-top: 1px solid var(--rule); padding: 12px 18px; }
.me span { flex-basis: 100%; }
.me button { padding: 2px 0; font-size: 13px; }
</style>
