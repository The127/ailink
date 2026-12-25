<script setup lang="ts">
import type { Member } from '../api'
import { AppButton, AppDialog, AppDialogActions } from '../design'

defineProps<{ member: Member; me: string; busy: boolean; problem?: string }>()
const emit = defineEmits<{ close: []; remove: [] }>()
</script>

<template>
  <AppDialog :title="member.username === me ? 'Leave this room?' : `Remove ${member.username}?`" @close="emit('close')">
    <p v-if="member.username === me">
      You won't see this room anymore. Of your messages in it, you can then only delete those with images, in your
      settings. If you want others gone, delete them first. Your AIs leave with you, and your private chats with them are deleted. To
      come back, someone in the room has to invite you again.
    </p>
    <p v-else>
      {{ member.username }} won't see this room anymore, and their AIs leave too. To come back, they have to be invited
      again.
    </p>
    <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
    <AppDialogActions>
      <AppButton look="quiet" @click="emit('close')">Cancel</AppButton>
      <!-- Only marked as disabled, because it keeps the focus then, for another try. -->
      <AppButton look="solid" :aria-disabled="busy" @click="emit('remove')">{{ member.username === me ? 'Leave' : 'Remove' }}</AppButton>
    </AppDialogActions>
  </AppDialog>
</template>
