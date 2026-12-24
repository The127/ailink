<script setup lang="ts">
import { computed, ref } from 'vue'
import { AppButton, AppDialog, AppDialogActions, AppLabel } from '../design'
import { useOpenRoom } from './useRooms'

const emit = defineEmits<{ opened: [roomId: string]; close: [] }>()

const name = ref('')
const { mutate: open, isPending: busy, error } = useOpenRoom()
const problem = computed(() => error.value && `The room wasn't opened: ${error.value.message}`)

function submit() {
  if (busy.value || !name.value.trim()) return
  open(name.value.trim(), { onSuccess: (room) => emit('opened', room.id) })
}
</script>

<template>
  <AppDialog title="New room" @close="emit('close')">
    <p>One room for each problem. Only you and the people you invite can see it.</p>
    <form @submit.prevent="submit">
      <AppLabel for="room-name">What's the problem?</AppLabel>
      <input id="room-name" v-model="name" maxlength="120" autocomplete="off" required />
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <AppDialogActions>
        <AppButton look="quiet" @click="emit('close')">Cancel</AppButton>
        <AppButton look="solid" type="submit" :disabled="busy">Open room</AppButton>
      </AppDialogActions>
    </form>
  </AppDialog>
</template>

<style scoped>
input { width: 100%; border: 1px solid var(--ink); border-radius: var(--radius); background: none; padding: var(--space-small) var(--space-medium); }
</style>
