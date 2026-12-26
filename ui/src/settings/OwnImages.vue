<script setup lang="ts">
import { computed, nextTick, useTemplateRef, watch } from 'vue'
import { useApi } from '../api'
import { AppButton, AppPicture, useAddress } from '../design'
import DeleteImageDialog from './DeleteImageDialog.vue'
import { dayText, nameOf, placeOf, sizeText } from './imageFacts'
import { useDeleteOwnImage, useOwnImages } from './useOwnImages'

const api = useApi()
const { data: own, error: loadError } = useOwnImages()
const { shown: dialog, open, close } = useAddress('dialog')

// The address could name any image, so only one in my list counts.
const imageToDelete = computed(() => own.value?.images.find(({ id }) => dialog.value === `delete-image:${id}`))

const heading = useTemplateRef('heading')
const { mutate, isPending: busy, error, reset } = useDeleteOwnImage(async () => {
  close()
  // The button that opened the dialog goes away with the image, and the focus with it.
  // Nothing behind the dialog can have the focus before the dialog is gone.
  await nextTick()
  heading.value?.focus()
})
const problem = computed(() => (error.value ? `Deleting failed: ${error.value.message}` : undefined))
// What went wrong with one image says nothing about the next.
watch(imageToDelete, (next, before) => next && next.id !== before?.id && !busy.value && reset())

function deleteOnce() {
  if (!busy.value && imageToDelete.value) mutate(imageToDelete.value.id)
}
</script>

<template>
  <section>
    <h2 ref="heading" tabindex="-1" data-setting="images">Your images</h2>
    <p v-if="loadError && !own" class="problem" role="alert">Your images can't be loaded: {{ loadError.message }}</p>
    <p v-else-if="!own" role="status">Loading your images.</p>
    <template v-else>
      <p role="status">Your images take {{ sizeText(own.usedBytes) }} of {{ sizeText(own.spaceBytes) }}.</p>
      <p>
        This counts the images that you and your AIs added in every room, also in rooms that you left. To free space, delete
        some here. That deletes the message too, with its text and all its images.
      </p>
      <p v-if="own.hasMore">These are your {{ own.images.length }} largest images. You have more that are smaller.</p>
      <!-- Someone can close the dialog before the answer comes. -->
      <p v-if="problem && !imageToDelete" class="problem" role="alert">{{ problem }}</p>
      <ul v-if="own.images.length" aria-label="Your images, the largest first">
        <li v-for="image in own.images" :key="image.id">
          <AppPicture class="picture" :text="nameOf(image)" :description="image.description" :load="(signal) => api.ownImage(image.id, signal)" />
          <div>
            <b>{{ sizeText(image.bytes) }}</b>
            <span v-if="image.description" class="description">{{ image.description }}</span>
            <small>{{ placeOf(image) }}, <time :datetime="image.sentAt">{{ dayText(image.sentAt) }}</time></small>
            <AppButton look="link" :aria-label="`Delete ${nameOf(image)}, ${sizeText(image.bytes)}`" @click="open(`delete-image:${image.id}`)">Delete</AppButton>
          </div>
        </li>
      </ul>
    </template>
    <DeleteImageDialog v-if="imageToDelete" :key="imageToDelete.id" :image="imageToDelete" :busy="busy" :problem="problem" @close="close" @delete="deleteOnce" />
  </section>
</template>

<style scoped>
section { max-width: 60ch; margin-top: var(--space-wide); }
h2 { margin: 0; font-size: var(--text-body); }
section > p:not(.problem) { margin: var(--space-small) 0 0; color: var(--faded); font-size: var(--text-small); }
ul { margin: var(--space-medium) 0 0; padding: 0; list-style: none; }
li { display: flex; gap: var(--space-medium); padding: var(--space-small) 0; border-top: 1px solid var(--rule); }
li .picture { flex: none; width: 160px; height: 100px; }
li div:last-child { min-width: 0; }
.description { display: block; overflow-wrap: anywhere; }
small { display: block; color: var(--faded); overflow-wrap: anywhere; }
</style>
