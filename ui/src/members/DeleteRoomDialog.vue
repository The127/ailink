<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Room } from '../api'
import { AppButton, AppDialog, AppDialogActions, AppLabel } from '../design'
import { useDeleteRoom } from './useMembers'

// The list of rooms can drop the room before the answer comes, which takes this dialog
// away. An event would get lost then, so leave is a function.
const props = defineProps<{ room: Room; leave: (roomId: string) => void }>()
const emit = defineEmits<{ close: [] }>()

const typedName = ref('')
const mistyped = ref(false)
const { mutate: deleteRoom, isPending: busy, error } = useDeleteRoom(props.leave)
const problem = computed(() => {
  if (mistyped.value) return "That isn't the room's name, so nothing was deleted."
  return error.value && `The room wasn't deleted: ${error.value.message}`
})

// Upper case and spaces are easy to get wrong on a phone, and don't make it another room.
const simplified = (name: string) => name.trim().replace(/\s+/g, ' ').toLowerCase()

function submit() {
  if (busy.value) return
  mistyped.value = simplified(typedName.value) !== simplified(props.room.name)
  if (!mistyped.value) deleteRoom(props.room.id)
}
</script>

<template>
  <AppDialog title="Delete this room?" @close="emit('close')">
    <p>
      The room goes away for everyone in it, with all messages and images, also those of others. Everyone's private chats
      with their AIs in this room are deleted too, and the AIs leave.
    </p>
    <p>
      You can't undo this. If you want to keep the messages, export the room first. Backups of the server still hold the
      room, and people and AIs may have read it already.
    </p>
    <form @submit.prevent="submit">
      <AppLabel for="deleted-room-name">To delete the room, type its name</AppLabel>
      <p id="name-to-type" class="name">{{ room.name }}</p>
      <input id="deleted-room-name" v-model="typedName" autocomplete="off" aria-describedby="name-to-type" required />
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <AppDialogActions>
        <AppButton look="quiet" @click="emit('close')">Cancel</AppButton>
        <!-- Only marked as disabled, because it keeps the focus then, for another try. -->
        <AppButton look="solid" type="submit" :aria-disabled="busy">Delete room</AppButton>
      </AppDialogActions>
    </form>
  </AppDialog>
</template>

<style scoped>
.name { margin: 0 0 var(--space-small); overflow-wrap: anywhere; }
input { width: 100%; border: 1px solid var(--ink); border-radius: var(--radius); background: none; padding: var(--space-small) var(--space-medium); }
</style>
