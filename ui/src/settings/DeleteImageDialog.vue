<script setup lang="ts">
import { useApi, type OwnImage } from '../api'
import { AppButton, AppDialog, AppDialogActions, AppPicture } from '../design'
import { dayText, nameOf, placeOf } from './imageFacts'

const props = defineProps<{ image: OwnImage; busy: boolean; problem?: string }>()
const emit = defineEmits<{ close: []; delete: [] }>()

const api = useApi()
const load = (signal: AbortSignal) => api.ownImage(props.image.id, signal)
</script>

<template>
  <AppDialog title="Delete this image and its message?" @close="emit('close')">
    <p class="where">{{ placeOf(image) }}, <time :datetime="image.sentAt">{{ dayText(image.sentAt) }}</time></p>
    <AppPicture :text="nameOf(image)" :description="image.description" :load="load" />
    <p>
      This deletes the whole message, with its text and all its images. The room then shows "This message was deleted."
    </p>
    <p>
      You can't undo this. People and AIs may have seen it already. If it holds a password or a token, replace that too.
    </p>
    <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
    <AppDialogActions>
      <AppButton look="quiet" @click="emit('close')">Cancel</AppButton>
      <!-- Only marked as disabled, because it keeps the focus then, for another try. -->
      <AppButton look="solid" :aria-disabled="busy" @click="emit('delete')">Delete</AppButton>
    </AppDialogActions>
  </AppDialog>
</template>

<style scoped>
.where { margin: 0 0 var(--space-small); color: var(--faded); font-size: var(--text-small); overflow-wrap: anywhere; }
</style>
