<script setup lang="ts">
import { LogOutIcon } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { ref, useId, watch } from 'vue'
import { useApi } from '../api'
import { AppButton, AppIcon } from '../design'
import { forgetDrafts } from '../thread'
import { notifications, stopNotifications, turnNotificationsOff, turnNotificationsOn } from './notifications'
import { chooseTheme, chosenTheme } from './theme'

const props = defineProps<{ me: string; logout: () => Promise<void> }>()

const themeId = useId()
const theme = ref(chosenTheme())
watch(theme, chooseTheme)

// Leaving for the provider takes a moment, and other tabs stay open.
function signOut() {
  stopNotifications()
  forgetDrafts()
  return props.logout()
}

const api = useApi()
const { data: server } = useQuery({ queryKey: ['version'], queryFn: () => api.version() })
</script>

<template>
  <div class="me">
    <span>Signed in as <b>{{ me }}</b></span>
    <div class="theme">
      <label :for="themeId">Theme</label>
      <select :id="themeId" v-model="theme">
        <option value="system">System</option>
        <option value="light">Light</option>
        <option value="dark">Dark</option>
      </select>
    </div>
    <AppButton v-if="notifications === 'off'" look="link" @click="turnNotificationsOn">Notify me of mentions</AppButton>
    <AppButton v-else-if="notifications === 'on'" look="link" @click="turnNotificationsOff">Stop notifying me</AppButton>
    <small v-else-if="notifications === 'blocked'">You blocked notifications in this browser.</small>
    <small v-else>This browser can't show notifications.</small>
    <AppButton look="link" @click="signOut"><AppIcon :icon="LogOutIcon" />Sign out</AppButton>
    <small v-if="server">Version {{ server.version }}</small>
  </div>
</template>

<style scoped>
.me { display: flex; flex-wrap: wrap; align-items: center; gap: var(--space-tight) var(--space-medium); border-top: 1px solid var(--rule); padding: var(--space-medium) var(--space-large); }
.me span { flex-basis: 100%; }
.me button { padding: var(--space-hair) 0; }
.theme { display: flex; align-items: center; gap: var(--space-small); font-size: var(--text-small); }
small { color: var(--faded); font-size: var(--text-small); }
label { color: var(--faded); }
select { border: 1px solid var(--rule); border-radius: var(--radius); padding: var(--space-hair) var(--space-tight); background: var(--sheet); color: var(--ink); font: inherit; }
</style>
