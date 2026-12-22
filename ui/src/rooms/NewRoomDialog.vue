<script setup lang="ts">
import { ref } from 'vue'
import type { Room } from '../api'
import { AppButton, AppDialog } from '../design'

const props = defineProps<{ open: (name: string) => Promise<Room> }>()
const emit = defineEmits<{ opened: [roomId: string]; close: [] }>()

const name = ref('')
const busy = ref(false)
const problem = ref('')

async function submit() {
  if (busy.value || !name.value.trim()) return
  busy.value = true
  problem.value = ''
  try {
    emit('opened', (await props.open(name.value.trim())).id)
  } catch (error) {
    problem.value = `The room wasn't opened: ${(error as Error).message}`
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AppDialog title="New room" @close="emit('close')">
    <p>One room for each problem. Everyone with an account can see it.</p>
    <form @submit.prevent="submit">
      <label for="room-name">What's the problem?</label>
      <input id="room-name" v-model="name" maxlength="120" autocomplete="off" required />
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <AppButton look="quiet" @click="emit('close')">Cancel</AppButton>
        <AppButton look="solid" type="submit" :disabled="busy">Open room</AppButton>
      </div>
    </form>
  </AppDialog>
</template>

<style scoped>
label { display: block; margin: 14px 0 4px; font-weight: 700; }
input { width: 100%; border: 1px solid var(--ink); border-radius: var(--radius); background: none; padding: 8px 10px; }
.actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
</style>
