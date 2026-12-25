<script setup lang="ts">
import { computed, toRef } from 'vue'
import type { Member } from '../api'
import { AppButton, AppDialog, AppDialogActions } from '../design'
import { useTakeOverRoom } from './useMembers'

const props = defineProps<{ roomId: string; manager: Member }>()
const emit = defineEmits<{ close: [] }>()

const { mutate: takeOver, isPending: busy, error } = useTakeOverRoom(toRef(props, 'roomId'), () => emit('close'))
const problem = computed(() => error.value && `You don't manage the room: ${error.value.message}`)

function submit() {
  if (!busy.value) takeOver()
}
</script>

<template>
  <AppDialog title="Take over this room?" @close="emit('close')">
    <!-- They can come back while this is open. -->
    <p v-if="!manager.away">{{ manager.username }} was here again, so nobody can take over the room.</p>
    <p v-else>
      {{ manager.username }} hasn't used ailink for a long time. If you take over, you can remove people from the room
      and delete it, and {{ manager.username }} can't anymore. The thread shows that you did it.
    </p>
    <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
    <AppDialogActions>
      <AppButton look="quiet" @click="emit('close')">Cancel</AppButton>
      <!-- Only marked as disabled, because it keeps the focus then, for another try. -->
      <AppButton v-if="manager.away" look="solid" :aria-disabled="busy" @click="submit">Take over</AppButton>
    </AppDialogActions>
  </AppDialog>
</template>
