<script setup lang="ts">
import { computed, ref } from 'vue'
import { ApiError, type Room } from '../api'
import { AppButton, AppDialog, AppDialogActions, AppLabel } from '../design'
import { useRenameRoom } from './useRooms'

const props = defineProps<{ room: Room }>()
const emit = defineEmits<{ close: [] }>()

const name = ref(props.room.name)
// The room can get another name while the dialog is open. Whoever types here
// hasn't noticed that, until the server refuses their name and the dialog says so.
const seenName = ref(props.room.name)
const { mutate: rename, isPending: busy, error } = useRenameRoom()
const problem = computed(() => error.value && `The room wasn't renamed: ${error.value.message}`)
const nameByNow = computed(() =>
  error.value instanceof ApiError && error.value.status === 409 && props.room.name !== seenName.value ? props.room.name : undefined,
)

function submit() {
  if (busy.value || !name.value.trim()) return
  seenName.value = nameByNow.value ?? seenName.value
  rename({ roomId: props.room.id, name: name.value.trim(), seenName: seenName.value }, { onSuccess: () => emit('close') })
}
</script>

<template>
  <AppDialog title="Rename this room" @close="emit('close')">
    <p>Everyone in the room sees the new name. The thread says that you renamed it, but not what it was called before.</p>
    <form @submit.prevent="submit">
      <AppLabel for="new-room-name">What's the problem?</AppLabel>
      <input id="new-room-name" v-model="name" maxlength="120" autocomplete="off" required />
      <div v-if="problem" class="problem" role="alert">
        <p>{{ problem }}</p>
        <p v-if="nameByNow">It's called “{{ nameByNow }}” now. To replace that name, click "Rename" again.</p>
      </div>
      <AppDialogActions>
        <AppButton look="quiet" @click="emit('close')">Cancel</AppButton>
        <!-- Only marked as disabled, because it keeps the focus then, for another try. -->
        <AppButton look="solid" type="submit" :aria-disabled="busy">Rename</AppButton>
      </AppDialogActions>
    </form>
  </AppDialog>
</template>

<style scoped>
input { width: 100%; border: 1px solid var(--ink); border-radius: var(--radius); background: none; padding: var(--space-small) var(--space-medium); }
.problem { overflow-wrap: anywhere; }
</style>
