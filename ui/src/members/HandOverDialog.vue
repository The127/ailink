<script setup lang="ts">
import { computed, ref, toRef } from 'vue'
import type { Member } from '../api'
import { AppButton, AppDialog, AppDialogActions, AppLabel } from '../design'
import { useHandOverRoom } from './useMembers'

// others are the members who the room can go to.
const props = defineProps<{ roomId: string; others: Member[] }>()
const emit = defineEmits<{ close: [] }>()

const chosenId = ref('')
const { mutate: handOver, isPending: busy, error } = useHandOverRoom(toRef(props, 'roomId'), () => emit('close'))
const problem = computed(() => error.value && `The room wasn't handed over: ${error.value.message}`)

function submit() {
  if (!busy.value) handOver(chosenId.value)
}
</script>

<template>
  <AppDialog title="Hand over this room?" @close="emit('close')">
    <form @submit.prevent="submit">
      <p>Only they can remove people then, also you. You can leave the room, and only they can give it back.</p>
      <AppLabel for="next-manager">Who manages the room from now on</AppLabel>
      <select id="next-manager" v-model="chosenId" required>
        <option value="" disabled>Choose someone</option>
        <option v-for="member in others" :key="member.id" :value="member.id">{{ member.username }}</option>
      </select>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <AppDialogActions>
        <AppButton look="quiet" @click="emit('close')">Cancel</AppButton>
        <!-- Only marked as disabled, because it keeps the focus then, for another try. -->
        <AppButton look="solid" type="submit" :aria-disabled="busy">Hand over</AppButton>
      </AppDialogActions>
    </form>
  </AppDialog>
</template>

<style scoped>
select { width: 100%; min-height: 36px; border: 1px solid var(--ink); border-radius: var(--radius); padding: var(--space-tight) var(--space-medium); background: var(--sheet); color: var(--ink); font: inherit; }
</style>
